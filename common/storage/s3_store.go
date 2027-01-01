package storage

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/aws/smithy-go"
)

type s3Store struct {
	cfg        Config
	client     *s3.Client
	presign    *s3.PresignClient
	bucket     string
	chunkSize  int64
	maxObject  int64
	maxParts   int
	presignTTL time.Duration
}

func newS3Store(cfg Config) (Store, error) {
	// 1. 组装静态凭证与可选自定义 Endpoint（MinIO 等）
	creds := credentials.NewStaticCredentialsProvider(cfg.S3.AccessKey, cfg.S3.SecretKey, "")
	endpoint := strings.TrimSpace(cfg.S3.Endpoint)
	client := s3.New(s3.Options{
		Region:       cfg.S3.Region,
		Credentials:  creds,
		BaseEndpoint: awsStringOrNil(endpoint),
		UsePathStyle: cfg.S3.ForcePathStyle,
		HTTPClient:   http.DefaultClient,
	})
	return &s3Store{
		cfg:        cfg,
		client:     client,
		presign:    s3.NewPresignClient(client),
		bucket:     cfg.S3.Bucket,
		chunkSize:  cfg.ChunkSizeBytes,
		maxObject:  cfg.MaxObjectBytes,
		maxParts:   cfg.MaxParts(),
		presignTTL: time.Duration(cfg.S3.PresignExpireSeconds) * time.Second,
	}, nil
}

func awsStringOrNil(s string) *string {
	if s == "" {
		return nil
	}
	return aws.String(s)
}

func (s *s3Store) Provider() string      { return ProviderS3 }
func (s *s3Store) AccessMode() string    { return s.cfg.AccessMode }
func (s *s3Store) ChunkSize() int64      { return s.chunkSize }
func (s *s3Store) MaxObjectBytes() int64 { return s.maxObject }
func (s *s3Store) MaxParts() int         { return s.maxParts }

func (s *s3Store) Capabilities() Caps {
	return Caps{
		DirectUpload:  true,
		ServerPutPart: false,
		PresignGet:    s.cfg.AccessMode == AccessPrivate,
		PublicURL:     s.cfg.AccessMode == AccessPublic,
	}
}

func (s *s3Store) Initiate(ctx context.Context, key string, opts InitiateOpts) (string, error) {
	key, err := NormalizeKey(key)
	if err != nil {
		return "", err
	}
	maxSize := opts.MaxSize
	if maxSize <= 0 {
		maxSize = s.maxObject
	}
	if maxSize > s.maxObject {
		return "", ErrTooLarge
	}
	in := &s3.CreateMultipartUploadInput{
		Bucket:            aws.String(s.bucket),
		Key:               aws.String(key),
		ChecksumAlgorithm: types.ChecksumAlgorithmSha256,
	}
	if opts.ContentType != "" {
		in.ContentType = aws.String(opts.ContentType)
	}
	// public 直链模式：对象 ACL public-read，便于匿名 GET（BucketOwnerEnforced 时需改用桶策略）
	if s.cfg.AccessMode == AccessPublic {
		in.ACL = types.ObjectCannedACLPublicRead
	}
	out, err := s.client.CreateMultipartUpload(ctx, in)
	if err != nil {
		return "", fmt.Errorf("s3 create multipart: %w", err)
	}
	if out.UploadId == nil || *out.UploadId == "" {
		return "", ErrUploadNotFound
	}
	return *out.UploadId, nil
}

// PreparePart 下发单 part、短 TTL 的 UploadPart 预签名 URL。
func (s *s3Store) PreparePart(ctx context.Context, key, uploadID string, partNumber int, opts PartOpts) (PartPrep, error) {
	key, err := NormalizeKey(key)
	if err != nil {
		return PartPrep{}, err
	}
	if strings.TrimSpace(uploadID) == "" {
		return PartPrep{}, ErrUploadNotFound
	}
	if err := ValidatePartNumber(partNumber, s.maxParts); err != nil {
		return PartPrep{}, err
	}
	if strings.TrimSpace(opts.ChunkSHA256) == "" {
		return PartPrep{}, fmt.Errorf("%w: s3 requires chunk_sha256", ErrChecksumMismatch)
	}
	if opts.Size > 0 {
		if err := ValidatePartSize(opts.Size, s.chunkSize, s.maxObject); err != nil {
			return PartPrep{}, err
		}
	}

	in := &s3.UploadPartInput{
		Bucket:     aws.String(s.bucket),
		Key:        aws.String(key),
		UploadId:   aws.String(uploadID),
		PartNumber: aws.Int32(int32(partNumber)),
	}
	headers := map[string]string{}
	raw, err := DecodeSHA256Hex(opts.ChunkSHA256)
	if err != nil {
		return PartPrep{}, err
	}
	in.ChecksumSHA256 = aws.String(base64.StdEncoding.EncodeToString(raw))
	headers["x-amz-checksum-sha256"] = *in.ChecksumSHA256

	out, err := s.presign.PresignUploadPart(ctx, in, s3.WithPresignExpires(s.presignTTL))
	if err != nil {
		return PartPrep{}, fmt.Errorf("s3 presign upload part: %w", err)
	}
	return PartPrep{
		UploadURL: out.URL,
		Headers:   headers,
		ExpiresAt: time.Now().UTC().Add(s.presignTTL),
	}, nil
}

func (s *s3Store) PutPart(ctx context.Context, key, uploadID string, partNumber int, r io.Reader, size int64, chunkSHA256 string) (PartResult, error) {
	return PartResult{}, ErrDirectUploadOnly
}

// putServerPart uploads an internal part without enabling the public API's
// proxied uploads. A seekable buffer lets the SDK replay this part on retry.
func (s *s3Store) putServerPart(ctx context.Context, key, uploadID string, partNumber int, body io.ReadSeeker, size int64, checksum string) (PartResult, error) {
	key, err := NormalizeKey(key)
	if err != nil {
		return PartResult{}, err
	}
	if err := ValidatePartNumber(partNumber, s.maxParts); err != nil {
		return PartResult{}, err
	}
	if err := ValidatePartSize(size, s.chunkSize, s.maxObject); err != nil {
		return PartResult{}, err
	}
	digest, err := DecodeSHA256Hex(checksum)
	if err != nil {
		return PartResult{}, err
	}
	out, err := s.client.UploadPart(ctx, &s3.UploadPartInput{
		Bucket: aws.String(s.bucket), Key: aws.String(key), UploadId: aws.String(uploadID),
		PartNumber: aws.Int32(int32(partNumber)), Body: body, ContentLength: aws.Int64(size),
		ChecksumSHA256: aws.String(base64.StdEncoding.EncodeToString(digest)),
	})
	if err != nil {
		return PartResult{}, fmt.Errorf("s3 upload part %d: %w", partNumber, err)
	}
	etag := strings.Trim(aws.ToString(out.ETag), `"`)
	if etag == "" {
		return PartResult{}, ErrInvalidPart
	}
	return PartResult{PartNumber: partNumber, Size: size, ETag: etag, SHA256: checksum}, nil
}

func (s *s3Store) ListParts(ctx context.Context, key, uploadID string) ([]PartResult, error) {
	key, err := NormalizeKey(key)
	if err != nil {
		return nil, err
	}
	var (
		out   []PartResult
		token *string
	)
	for {
		resp, err := s.client.ListParts(ctx, &s3.ListPartsInput{
			Bucket:           aws.String(s.bucket),
			Key:              aws.String(key),
			UploadId:         aws.String(uploadID),
			PartNumberMarker: token,
		})
		if err != nil {
			return nil, fmt.Errorf("s3 list parts: %w", err)
		}
		for _, p := range resp.Parts {
			item := PartResult{
				PartNumber: int(aws.ToInt32(p.PartNumber)),
				Size:       aws.ToInt64(p.Size),
				ETag:       strings.Trim(aws.ToString(p.ETag), `"`),
			}
			if p.ChecksumSHA256 != nil {
				// S3 返回 base64，转 hex 便于与本地模型对齐
				if raw, err := base64.StdEncoding.DecodeString(*p.ChecksumSHA256); err == nil && len(raw) == 32 {
					item.SHA256 = HexSHA256(raw)
				}
			}
			out = append(out, item)
		}
		if !aws.ToBool(resp.IsTruncated) {
			break
		}
		token = resp.NextPartNumberMarker
	}
	return out, nil
}

// Complete 以 ListParts 服务端事实为准，并对客户端声明做严格交叉校验。
func (s *s3Store) Complete(ctx context.Context, key, uploadID string, parts []PartResult, expectMerkle string) (ObjectInfo, error) {
	key, err := NormalizeKey(key)
	if err != nil {
		return ObjectInfo{}, err
	}
	if len(parts) == 0 {
		return ObjectInfo{}, ErrInvalidPart
	}
	serverParts, err := s.ListParts(ctx, key, uploadID)
	if err != nil {
		return ObjectInfo{}, err
	}
	if len(serverParts) == 0 {
		return ObjectInfo{}, ErrInvalidPart
	}
	claimed := make(map[int]PartResult, len(parts))
	for _, p := range parts {
		if p.PartNumber <= 0 {
			return ObjectInfo{}, ErrInvalidPart
		}
		if _, exists := claimed[p.PartNumber]; exists {
			return ObjectInfo{}, ErrInvalidPart
		}
		claimed[p.PartNumber] = p
	}
	ordered := append([]PartResult(nil), serverParts...)
	sortPartResults(ordered)
	// 分片大小以实际上传的首片为准（多片时即原 chunk_size），避免热改配置卡死进行中的上传
	chunkSize := s.chunkSize
	if len(ordered) > 1 && ordered[0].Size > 0 {
		chunkSize = ordered[0].Size
	}
	if len(claimed) != len(ordered) {
		return ObjectInfo{}, fmt.Errorf("%w: client/server part count mismatch", ErrInvalidPart)
	}
	digests := make([]string, 0, len(ordered))
	var total int64
	completed := make([]types.CompletedPart, 0, len(ordered))
	for i, p := range ordered {
		if p.PartNumber != i+1 {
			return ObjectInfo{}, fmt.Errorf("%w: missing part %d", ErrInvalidPart, i+1)
		}
		if i < len(ordered)-1 && p.Size != chunkSize {
			return ObjectInfo{}, fmt.Errorf("%w: non-final part size", ErrInvalidPart)
		}
		if p.ETag == "" {
			return ObjectInfo{}, ErrInvalidPart
		}
		if p.SHA256 == "" {
			return ObjectInfo{}, fmt.Errorf("%w: missing server part sha256", ErrChecksumMismatch)
		}
		if claim, ok := claimed[i+1]; !ok {
			return ObjectInfo{}, fmt.Errorf("%w: missing client part %d", ErrInvalidPart, i+1)
		} else {
			if claim.Size > 0 && claim.Size != p.Size {
				return ObjectInfo{}, fmt.Errorf("%w: part %d size mismatch", ErrChecksumMismatch, i+1)
			}
			if claim.ETag != "" && !strings.EqualFold(strings.Trim(claim.ETag, `"`), p.ETag) {
				return ObjectInfo{}, fmt.Errorf("%w: part %d etag mismatch", ErrChecksumMismatch, i+1)
			}
			if !EqualSHA256Hex(claim.SHA256, p.SHA256) {
				return ObjectInfo{}, fmt.Errorf("%w: part %d sha256 mismatch", ErrChecksumMismatch, i+1)
			}
		}
		total += p.Size
		cp := types.CompletedPart{
			ETag:       aws.String(p.ETag),
			PartNumber: aws.Int32(int32(p.PartNumber)),
		}
		raw, err := DecodeSHA256Hex(p.SHA256)
		if err != nil {
			return ObjectInfo{}, err
		}
		digests = append(digests, p.SHA256)
		cp.ChecksumSHA256 = aws.String(base64.StdEncoding.EncodeToString(raw))
		completed = append(completed, cp)
	}
	if total > s.maxObject {
		return ObjectInfo{}, ErrTooLarge
	}

	integ, err := BuildIntegrity(chunkSize, digests, "")
	if err != nil {
		return ObjectInfo{}, err
	}
	if expectMerkle != "" && !EqualSHA256Hex(expectMerkle, integ.MerkleSHA256) {
		return ObjectInfo{}, ErrMerkleMismatch
	}

	// 2. CompleteMultipartUpload
	_, err = s.client.CompleteMultipartUpload(ctx, &s3.CompleteMultipartUploadInput{
		Bucket:   aws.String(s.bucket),
		Key:      aws.String(key),
		UploadId: aws.String(uploadID),
		MultipartUpload: &types.CompletedMultipartUpload{
			Parts: completed,
		},
	})
	if err != nil {
		return ObjectInfo{}, fmt.Errorf("s3 complete multipart: %w", err)
	}
	return ObjectInfo{Key: key, Size: total, Integrity: integ}, nil
}

func (s *s3Store) Abort(ctx context.Context, key, uploadID string) error {
	key, err := NormalizeKey(key)
	if err != nil {
		return err
	}
	_, err = s.client.AbortMultipartUpload(ctx, &s3.AbortMultipartUploadInput{
		Bucket:   aws.String(s.bucket),
		Key:      aws.String(key),
		UploadId: aws.String(uploadID),
	})
	return err
}

// isS3NotFound 仅把"对象不存在"映射为 404；凭证/网络/5xx 交给上层按内部错误处理。
func isS3NotFound(err error) bool {
	var ae smithy.APIError
	if errors.As(err, &ae) {
		switch ae.ErrorCode() {
		case "NoSuchKey", "NotFound", "404":
			return true
		}
	}
	return false
}

func (s *s3Store) Head(ctx context.Context, key string) (ObjectInfo, error) {
	key, err := NormalizeKey(key)
	if err != nil {
		return ObjectInfo{}, err
	}
	out, err := s.client.HeadObject(ctx, &s3.HeadObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		if isS3NotFound(err) {
			return ObjectInfo{}, ErrObjectNotFound
		}
		return ObjectInfo{}, fmt.Errorf("s3 head %s: %w", key, err)
	}
	return ObjectInfo{Key: key, Size: aws.ToInt64(out.ContentLength)}, nil
}

func (s *s3Store) Open(ctx context.Context, key string) (io.ReadCloser, ObjectInfo, error) {
	key, err := NormalizeKey(key)
	if err != nil {
		return nil, ObjectInfo{}, err
	}
	out, err := s.client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		if isS3NotFound(err) {
			return nil, ObjectInfo{}, ErrObjectNotFound
		}
		return nil, ObjectInfo{}, fmt.Errorf("s3 open %s: %w", key, err)
	}
	info := ObjectInfo{Key: key, Size: aws.ToInt64(out.ContentLength)}
	return out.Body, info, nil
}

func (s *s3Store) PresignGet(ctx context.Context, key string, expire time.Duration) (string, error) {
	if s.cfg.AccessMode != AccessPrivate {
		return "", ErrNotSupported
	}
	key, err := NormalizeKey(key)
	if err != nil {
		return "", err
	}
	if expire <= 0 {
		expire = s.presignTTL
	}
	out, err := s.presign.PresignGetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	}, s3.WithPresignExpires(expire))
	if err != nil {
		return "", fmt.Errorf("s3 presign get: %w", err)
	}
	return out.URL, nil
}

func (s *s3Store) PublicURL(key string) (string, error) {
	if s.cfg.AccessMode != AccessPublic {
		return "", ErrNotSupported
	}
	return BuildS3PublicURL(s.cfg.PublicBaseURL, key)
}

func (s *s3Store) Delete(ctx context.Context, key string) error {
	key, err := NormalizeKey(key)
	if err != nil {
		return err
	}
	_, err = s.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	})
	return err
}

func (s *s3Store) GCExpired(ctx context.Context, now time.Time) (int, error) {
	// 列出未完成 multipart 并按发起时间清理；失败不致命
	var (
		removed                 int
		keyMarker, uploadMarker *string
	)
	expireBefore := now.UTC().Add(-time.Duration(s.cfg.UploadExpireSeconds) * time.Second)
	for {
		out, err := s.client.ListMultipartUploads(ctx, &s3.ListMultipartUploadsInput{
			Bucket:         aws.String(s.bucket),
			KeyMarker:      keyMarker,
			UploadIdMarker: uploadMarker,
		})
		if err != nil {
			return removed, nil
		}
		for _, u := range out.Uploads {
			if u.Initiated != nil && u.Initiated.Before(expireBefore) {
				_, _ = s.client.AbortMultipartUpload(ctx, &s3.AbortMultipartUploadInput{
					Bucket:   aws.String(s.bucket),
					Key:      u.Key,
					UploadId: u.UploadId,
				})
				removed++
			}
		}
		if !aws.ToBool(out.IsTruncated) {
			break
		}
		keyMarker = out.NextKeyMarker
		uploadMarker = out.NextUploadIdMarker
	}
	return removed, nil
}

func sortPartResults(parts []PartResult) {
	for i := 0; i < len(parts); i++ {
		for j := i + 1; j < len(parts); j++ {
			if parts[j].PartNumber < parts[i].PartNumber {
				parts[i], parts[j] = parts[j], parts[i]
			}
		}
	}
}
