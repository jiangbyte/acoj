package storage

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

const (
	uploadStatusUploading  = "uploading"
	uploadStatusCompleting = "completing"
	uploadStatusCompleted  = "completed"
	uploadStatusAborted    = "aborted"
)

type localStore struct {
	cfg       Config
	root      string
	chunkSize int64
	maxObject int64
	maxParts  int
	expire    time.Duration
	fullHash  bool
	uploadMu  [256]sync.Mutex
}

type uploadMeta struct {
	UploadID    string                `json:"upload_id"`
	Key         string                `json:"key"`
	Status      string                `json:"status"`
	ChunkSize   int64                 `json:"chunk_size"`
	CreatedAt   time.Time             `json:"created_at"`
	ExpireAt    time.Time             `json:"expire_at"`
	Parts       map[string]PartResult `json:"parts"` // partNumber string -> result
	ContentType string                `json:"content_type,omitempty"`
}

type objectSidecar struct {
	Key       string    `json:"key"`
	Size      int64     `json:"size"`
	Integrity Integrity `json:"integrity"`
}

func newLocalStore(cfg Config) (Store, error) {
	// 1. 解析 Root 为绝对路径并拒绝危险宽路径
	root, err := filepath.Abs(strings.TrimSpace(cfg.Local.Root))
	if err != nil {
		return nil, fmt.Errorf("%w: resolve root: %v", ErrInvalidConfig, err)
	}
	if err := assertSafeRoot(root); err != nil {
		return nil, err
	}
	// 2. 创建 Root 并收紧权限
	if err := os.MkdirAll(root, 0o700); err != nil {
		return nil, fmt.Errorf("%w: mkdir root: %v", ErrInvalidConfig, err)
	}
	if err := os.Chmod(root, 0o700); err != nil {
		return nil, fmt.Errorf("%w: chmod root: %v", ErrInvalidConfig, err)
	}
	if err := ensureUnderRoot(root, root); err != nil {
		return nil, err
	}
	return &localStore{
		cfg:       cfg,
		root:      root,
		chunkSize: cfg.ChunkSizeBytes,
		maxObject: cfg.MaxObjectBytes,
		maxParts:  cfg.MaxParts(),
		expire:    time.Duration(cfg.UploadExpireSeconds) * time.Second,
		fullHash:  cfg.Integrity.FullContentHash,
	}, nil
}

func assertSafeRoot(root string) error {
	clean := filepath.Clean(root)
	if clean == "/" || clean == "." || clean == "" {
		return fmt.Errorf("%w: dangerous Local.Root", ErrInvalidConfig)
	}
	// 拒绝过短路径（如 /tmp 仍可用，但拒绝单段系统根下直接用家目录名过于宽的由运维约束）
	return nil
}

func (s *localStore) Provider() string      { return ProviderLocal }
func (s *localStore) AccessMode() string    { return s.cfg.AccessMode }
func (s *localStore) ChunkSize() int64      { return s.chunkSize }
func (s *localStore) MaxObjectBytes() int64 { return s.maxObject }
func (s *localStore) MaxParts() int         { return s.maxParts }

func (s *localStore) Capabilities() Caps {
	return Caps{
		DirectUpload:  true,
		ServerPutPart: true,
		PresignGet:    s.cfg.AccessMode == AccessPrivate,
		PublicURL:     s.cfg.AccessMode == AccessPublic,
	}
}

func (s *localStore) lockUpload(id string) (func(), error) {
	h := ObjectHash(id)
	n, _ := strconv.ParseUint(h[:2], 16, 8)
	m := &s.uploadMu[int(n)%len(s.uploadMu)]
	m.Lock()
	lockPath := filepath.Join(s.root, ".locks", "uploads", h[:2]+".lock")
	if err := os.MkdirAll(filepath.Dir(lockPath), 0o700); err != nil {
		m.Unlock()
		return nil, err
	}
	f, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		m.Unlock()
		return nil, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		_ = f.Close()
		m.Unlock()
		return nil, err
	}
	return func() {
		_ = syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
		_ = f.Close()
		m.Unlock()
	}, nil
}

func (s *localStore) uploadsDir() string { return filepath.Join(s.root, "uploads") }
func (s *localStore) objectsDir() string { return filepath.Join(s.root, "objects") }

func (s *localStore) uploadDir(id string) string {
	return filepath.Join(s.uploadsDir(), id)
}

func (s *localStore) objectPaths(key string) (dir, data, side string) {
	h := ObjectHash(key)
	dir = filepath.Join(s.objectsDir(), h[:2])
	data = filepath.Join(dir, h+".bin")
	side = filepath.Join(dir, h+".integrity.json")
	return dir, data, side
}

func (s *localStore) objectRoot(key string) string {
	h := ObjectHash(key)
	return filepath.Join(s.objectsDir(), h[:2], h)
}

func (s *localStore) currentPath(key string) string {
	return filepath.Join(s.objectRoot(key), "CURRENT")
}

func (s *localStore) versionsDir(key string) string {
	return filepath.Join(s.objectRoot(key), "versions")
}

func (s *localStore) versionPaths(key, version string) (data, side string) {
	dir := filepath.Join(s.versionsDir(key), version)
	return filepath.Join(dir, "data.bin"), filepath.Join(dir, "integrity.json")
}

func (s *localStore) withObjectLock(key string, fn func() error) error {
	return s.withObjectHashLock(ObjectHash(key), fn)
}

func (s *localStore) withObjectHashLock(h string, fn func() error) error {
	lockPath := filepath.Join(s.root, ".locks", "objects", h[:2]+".lock")
	if err := os.MkdirAll(filepath.Dir(lockPath), 0o700); err != nil {
		return err
	}
	f, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		return err
	}
	defer func() { _ = syscall.Flock(int(f.Fd()), syscall.LOCK_UN) }()
	return fn()
}

func (s *localStore) readCurrentVersion(key string) (string, error) {
	b, err := os.ReadFile(s.currentPath(key))
	if err != nil {
		return "", err
	}
	v := strings.TrimSpace(string(b))
	if len(v) != 32 {
		return "", ErrObjectNotFound
	}
	if _, err := hex.DecodeString(v); err != nil {
		return "", ErrObjectNotFound
	}
	return v, nil
}

// Initiate 创建分片上传会话。
func (s *localStore) Initiate(ctx context.Context, key string, opts InitiateOpts) (string, error) {
	// 1. 规范化 key 与空间预检
	key, err := NormalizeKey(key)
	if err != nil {
		return "", err
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	maxSize := opts.MaxSize
	if maxSize <= 0 {
		maxSize = s.maxObject
	}
	if maxSize > s.maxObject {
		return "", ErrTooLarge
	}
	if err := s.ensureDiskSpace(s.chunkSize); err != nil {
		return "", err
	}
	// 2. 生成高熵 uploadID 并写 meta
	id, err := newUploadID()
	if err != nil {
		return "", err
	}
	now := time.Now().UTC()
	meta := uploadMeta{
		UploadID:    id,
		Key:         key,
		Status:      uploadStatusUploading,
		ChunkSize:   s.chunkSize,
		CreatedAt:   now,
		ExpireAt:    now.Add(s.expire),
		Parts:       map[string]PartResult{},
		ContentType: opts.ContentType,
	}
	dir := s.uploadDir(id)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	if err := s.writeMeta(dir, &meta); err != nil {
		_ = os.RemoveAll(dir)
		return "", err
	}
	return id, nil
}

func (s *localStore) PreparePart(ctx context.Context, key, uploadID string, partNumber int, opts PartOpts) (PartPrep, error) {
	key, err := NormalizeKey(key)
	if err != nil {
		return PartPrep{}, err
	}
	_, meta, err := s.loadUpload(key, uploadID)
	if err != nil {
		return PartPrep{}, err
	}
	if err := ValidatePartNumber(partNumber, s.maxParts); err != nil {
		return PartPrep{}, err
	}
	expireAt := s.partURLExpireAt(meta.ExpireAt)
	q := url.Values{}
	q.Set("key", key)
	q.Set("upload_id", uploadID)
	q.Set("part_number", strconv.Itoa(partNumber))
	if opts.Size > 0 {
		q.Set("size", strconv.FormatInt(opts.Size, 10))
	}
	if opts.ChunkSHA256 != "" {
		q.Set("chunk_sha256", opts.ChunkSHA256)
	}
	path := JoinAPIPrefix(s.cfg.Local.APIPrefix, "/file/upload/part")
	u, err := SignLocalURL(s.cfg.Local.SignSecret, http.MethodPut, path, q, expireAt)
	if err != nil {
		return PartPrep{}, err
	}
	headers := map[string]string{"Content-Type": "application/octet-stream"}
	if opts.ChunkSHA256 != "" {
		headers["X-Chunk-SHA256"] = opts.ChunkSHA256
	}
	return PartPrep{UploadURL: u, Headers: headers, ExpiresAt: expireAt}, nil
}

// PutPart 流式写入分片并边写边校验 SHA-256。
func (s *localStore) PutPart(ctx context.Context, key, uploadID string, partNumber int, r io.Reader, size int64, chunkSHA256 string) (PartResult, error) {
	key, err := NormalizeKey(key)
	if err != nil {
		return PartResult{}, err
	}
	if err := ValidatePartNumber(partNumber, s.maxParts); err != nil {
		return PartResult{}, err
	}
	if _, err := DecodeSHA256Hex(chunkSHA256); err != nil {
		return PartResult{}, ErrChecksumMismatch
	}

	unlock, err := s.lockUpload(uploadID)
	if err != nil {
		return PartResult{}, err
	}
	defer unlock()

	dir, meta, err := s.loadUpload(key, uploadID)
	if err != nil {
		return PartResult{}, err
	}
	if meta.Status != uploadStatusUploading {
		return PartResult{}, ErrUploadState
	}
	if time.Now().UTC().After(meta.ExpireAt) {
		return PartResult{}, ErrUploadExpired
	}
	// 用会话建立时的分片大小校验，管理员热改 chunk_size 不影响进行中的上传
	chunkSize := meta.ChunkSize
	if chunkSize <= 0 {
		chunkSize = s.chunkSize
	}
	if err := ValidatePartSize(size, chunkSize, s.maxObject); err != nil {
		return PartResult{}, err
	}

	// 1. 幂等：同分片同哈希同大小直接成功
	if old, ok := meta.Parts[strconv.Itoa(partNumber)]; ok {
		if old.Size == size && EqualSHA256Hex(old.SHA256, chunkSHA256) {
			return old, nil
		}
		return PartResult{}, ErrPartExistsConflict
	}

	releaseReservation, err := s.reserveDisk(ctx, uploadID, size)
	if err != nil {
		return PartResult{}, err
	}
	defer releaseReservation()

	// 2. 原子写 tmp → 边写边哈希 → rename
	partName := fmt.Sprintf("part_%d.bin", partNumber)
	finalPath := filepath.Join(dir, partName)
	tmpPath := finalPath + ".tmp"
	_ = os.Remove(tmpPath)

	f, err := os.OpenFile(tmpPath, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0o600)
	if err != nil {
		return PartResult{}, err
	}
	h := NewSHA256()
	buf := make([]byte, DefaultCopyBuffer)
	lr := io.LimitReader(r, size+1)
	mw := io.MultiWriter(f, h)

	written, copyErr := copyWithContext(ctx, mw, lr, buf)
	closeErr := f.Close()
	if copyErr != nil || closeErr != nil || written != size {
		_ = os.Remove(tmpPath)
		if copyErr != nil {
			return PartResult{}, copyErr
		}
		if closeErr != nil {
			return PartResult{}, closeErr
		}
		return PartResult{}, fmt.Errorf("%w: size mismatch", ErrChecksumMismatch)
	}
	got := HexSHA256(h.Sum(nil))
	if !EqualSHA256Hex(got, chunkSHA256) {
		_ = os.Remove(tmpPath)
		return PartResult{}, ErrChecksumMismatch
	}
	if err := os.Rename(tmpPath, finalPath); err != nil {
		_ = os.Remove(tmpPath)
		return PartResult{}, err
	}
	_ = os.Chmod(finalPath, 0o600)

	res := PartResult{PartNumber: partNumber, Size: size, SHA256: got}
	meta.Parts[strconv.Itoa(partNumber)] = res
	if err := s.writeMeta(dir, meta); err != nil {
		return PartResult{}, err
	}
	return res, nil
}

func (s *localStore) ListParts(ctx context.Context, key, uploadID string) ([]PartResult, error) {
	_, meta, err := s.loadUpload(key, uploadID)
	if err != nil {
		return nil, err
	}
	out := make([]PartResult, 0, len(meta.Parts))
	for _, p := range meta.Parts {
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].PartNumber < out[j].PartNumber })
	return out, nil
}

// Complete 校验分片齐全、聚合 Merkle、流式合并为最终对象。
func (s *localStore) Complete(ctx context.Context, key, uploadID string, parts []PartResult, expectMerkle string) (ObjectInfo, error) {
	key, err := NormalizeKey(key)
	if err != nil {
		return ObjectInfo{}, err
	}
	unlock, err := s.lockUpload(uploadID)
	if err != nil {
		return ObjectInfo{}, err
	}
	defer unlock()

	dir, meta, err := s.loadUpload(key, uploadID)
	if err != nil {
		return ObjectInfo{}, err
	}
	if meta.Status != uploadStatusUploading && meta.Status != uploadStatusCompleting {
		return ObjectInfo{}, ErrUploadState
	}
	if time.Now().UTC().After(meta.ExpireAt) {
		return ObjectInfo{}, ErrUploadExpired
	}
	// 分片大小以会话建立时为准，避免热改 chunk_size 卡死已在上传的对象
	chunkSize := meta.ChunkSize
	if chunkSize <= 0 {
		chunkSize = s.chunkSize
	}

	// 1. 以服务端已存分片为准组装有序摘要（忽略客户端伪造哈希）
	if len(meta.Parts) == 0 {
		return ObjectInfo{}, ErrInvalidPart
	}
	ordered := make([]PartResult, 0, len(meta.Parts))
	for _, p := range meta.Parts {
		ordered = append(ordered, p)
	}
	sort.Slice(ordered, func(i, j int) bool { return ordered[i].PartNumber < ordered[j].PartNumber })
	for i, p := range ordered {
		wantNo := i + 1
		if p.PartNumber != wantNo {
			return ObjectInfo{}, fmt.Errorf("%w: missing part %d", ErrInvalidPart, wantNo)
		}
		if i < len(ordered)-1 && p.Size != chunkSize {
			return ObjectInfo{}, fmt.Errorf("%w: non-final part size", ErrInvalidPart)
		}
	}
	var total int64
	digests := make([]string, 0, len(ordered))
	for _, p := range ordered {
		total += p.Size
		digests = append(digests, p.SHA256)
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

	// 2. 进入 completing，合并到对象 tmp
	meta.Status = uploadStatusCompleting
	if err := s.writeMeta(dir, meta); err != nil {
		return ObjectInfo{}, err
	}
	versionsDir := s.versionsDir(key)
	if err := os.MkdirAll(versionsDir, 0o700); err != nil {
		return ObjectInfo{}, err
	}
	if err := ensureUnderRoot(s.root, versionsDir); err != nil {
		return ObjectInfo{}, err
	}
	version, err := newUploadID()
	if err != nil {
		return ObjectInfo{}, err
	}
	stagingDir := filepath.Join(versionsDir, ".tmp-"+version)
	if err := os.MkdirAll(stagingDir, 0o700); err != nil {
		return ObjectInfo{}, err
	}
	tmpData := filepath.Join(stagingDir, "data.bin")
	tmpSide := filepath.Join(stagingDir, "integrity.json")

	out, err := os.OpenFile(tmpData, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0o600)
	if err != nil {
		_ = os.RemoveAll(stagingDir)
		return ObjectInfo{}, err
	}
	var contentH = NewSHA256()
	var writer io.Writer = out
	if s.fullHash {
		writer = io.MultiWriter(out, contentH)
	}
	buf := make([]byte, DefaultCopyBuffer)
	for _, p := range ordered {
		if err := ctx.Err(); err != nil {
			_ = out.Close()
			_ = os.RemoveAll(stagingDir)
			return ObjectInfo{}, err
		}
		partPath := filepath.Join(dir, fmt.Sprintf("part_%d.bin", p.PartNumber))
		if err := assertRegularFileUnderRoot(s.root, partPath); err != nil {
			_ = out.Close()
			_ = os.RemoveAll(stagingDir)
			return ObjectInfo{}, err
		}
		in, err := os.Open(partPath)
		if err != nil {
			_ = out.Close()
			_ = os.RemoveAll(stagingDir)
			return ObjectInfo{}, err
		}
		_, copyErr := io.CopyBuffer(writer, io.LimitReader(in, p.Size), buf)
		_ = in.Close()
		if copyErr != nil {
			_ = out.Close()
			_ = os.RemoveAll(stagingDir)
			return ObjectInfo{}, copyErr
		}
	}
	if err := out.Sync(); err != nil {
		_ = out.Close()
		_ = os.RemoveAll(stagingDir)
		return ObjectInfo{}, err
	}
	if err := out.Close(); err != nil {
		_ = os.RemoveAll(stagingDir)
		return ObjectInfo{}, err
	}
	if s.fullHash {
		integ.ContentSHA256 = HexSHA256(contentH.Sum(nil))
	}
	side := objectSidecar{Key: key, Size: total, Integrity: integ}
	sideBytes, err := json.MarshalIndent(side, "", "  ")
	if err != nil {
		_ = os.RemoveAll(stagingDir)
		return ObjectInfo{}, err
	}
	if err := writeFileSync(tmpSide, sideBytes, 0o600); err != nil {
		_ = os.RemoveAll(stagingDir)
		return ObjectInfo{}, err
	}

	// 3. 版本目录写完后再原子切换 CURRENT；数据与 sidecar 始终成对可见。
	if err := s.withObjectLock(key, func() error {
		finalDir := filepath.Join(versionsDir, version)
		if err := os.Rename(stagingDir, finalDir); err != nil {
			return err
		}
		currentTmp := s.currentPath(key) + ".tmp-" + version
		if err := writeFileSync(currentTmp, []byte(version), 0o600); err != nil {
			return err
		}
		if err := os.Rename(currentTmp, s.currentPath(key)); err != nil {
			_ = os.Remove(currentTmp)
			return err
		}
		s.cleanupObjectVersions(key, version)
		return nil
	}); err != nil {
		_ = os.RemoveAll(stagingDir)
		return ObjectInfo{}, err
	}
	meta.Status = uploadStatusCompleted
	_ = s.writeMeta(dir, meta)
	_ = os.RemoveAll(dir)

	return ObjectInfo{Key: key, Size: total, Integrity: integ}, nil
}

func (s *localStore) Abort(ctx context.Context, key, uploadID string) error {
	key, err := NormalizeKey(key)
	if err != nil {
		return err
	}
	if err := validateUploadID(uploadID); err != nil {
		return err
	}
	unlock, err := s.lockUpload(uploadID)
	if err != nil {
		return err
	}
	defer unlock()
	dir := s.uploadDir(uploadID)
	meta, err := s.readMeta(dir)
	if err != nil {
		if errors.Is(err, ErrUploadNotFound) {
			return nil
		}
		return err
	}
	if meta.Key != key {
		return ErrUploadNotFound
	}
	_ = os.RemoveAll(dir)
	_ = os.Remove(filepath.Join(s.root, ".reservations", ObjectHash(uploadID)))
	return nil
}

func (s *localStore) Head(ctx context.Context, key string) (ObjectInfo, error) {
	key, err := NormalizeKey(key)
	if err != nil {
		return ObjectInfo{}, err
	}
	var info ObjectInfo
	err = s.withObjectLock(key, func() error {
		if version, verr := s.readCurrentVersion(key); verr == nil {
			dataPath, sidePath := s.versionPaths(key, version)
			if err := assertRegularFileUnderRoot(s.root, dataPath); err != nil {
				return ErrObjectNotFound
			}
			st, err := os.Lstat(dataPath)
			if err != nil || !st.Mode().IsRegular() {
				return ErrObjectNotFound
			}
			side, err := readSidecar(sidePath)
			if err != nil {
				return err
			}
			info = ObjectInfo{Key: key, Size: st.Size(), Integrity: side.Integrity}
			return nil
		}
		_, dataPath, sidePath := s.objectPaths(key)
		if err := assertRegularFileUnderRoot(s.root, dataPath); err != nil {
			return ErrObjectNotFound
		}
		st, err := os.Lstat(dataPath)
		if err != nil || !st.Mode().IsRegular() {
			return ErrObjectNotFound
		}
		side, err := readSidecar(sidePath)
		if err != nil {
			return err
		}
		info = ObjectInfo{Key: key, Size: st.Size(), Integrity: side.Integrity}
		return nil
	})
	return info, err
}

func (s *localStore) Open(ctx context.Context, key string) (io.ReadCloser, ObjectInfo, error) {
	key, err := NormalizeKey(key)
	if err != nil {
		return nil, ObjectInfo{}, err
	}
	var (
		f    *os.File
		info ObjectInfo
	)
	err = s.withObjectLock(key, func() error {
		if version, verr := s.readCurrentVersion(key); verr == nil {
			dataPath, sidePath := s.versionPaths(key, version)
			if err := assertRegularFileUnderRoot(s.root, dataPath); err != nil {
				return ErrObjectNotFound
			}
			side, err := readSidecar(sidePath)
			if err != nil {
				return err
			}
			f, err = os.Open(dataPath)
			if err != nil {
				return ErrObjectNotFound
			}
			st, err := f.Stat()
			if err != nil || !st.Mode().IsRegular() {
				_ = f.Close()
				f = nil
				return ErrObjectNotFound
			}
			info = ObjectInfo{Key: key, Size: st.Size(), Integrity: side.Integrity}
			return nil
		}
		_, dataPath, sidePath := s.objectPaths(key)
		if err := assertRegularFileUnderRoot(s.root, dataPath); err != nil {
			return ErrObjectNotFound
		}
		side, err := readSidecar(sidePath)
		if err != nil {
			return err
		}
		f, err = os.Open(dataPath)
		if err != nil {
			return ErrObjectNotFound
		}
		st, err := f.Stat()
		if err != nil || !st.Mode().IsRegular() {
			_ = f.Close()
			f = nil
			return ErrObjectNotFound
		}
		info = ObjectInfo{Key: key, Size: st.Size(), Integrity: side.Integrity}
		return nil
	})
	if err != nil {
		return nil, ObjectInfo{}, err
	}
	return f, info, nil
}

func (s *localStore) PresignGet(ctx context.Context, key string, expire time.Duration) (string, error) {
	if s.cfg.AccessMode != AccessPrivate {
		return "", ErrNotSupported
	}
	key, err := NormalizeKey(key)
	if err != nil {
		return "", err
	}
	if expire <= 0 {
		expire = s.presignTTL()
	}
	expireAt := time.Now().UTC().Add(expire)
	q := url.Values{}
	q.Set("key", key)
	path := JoinAPIPrefix(s.cfg.Local.APIPrefix, "/file/download")
	return SignLocalURL(s.cfg.Local.SignSecret, http.MethodGet, path, q, expireAt)
}

func (s *localStore) presignTTL() time.Duration {
	sec := s.cfg.S3.PresignExpireSeconds
	if sec <= 0 {
		sec = DefaultPresignExpireSec
	}
	return time.Duration(sec) * time.Second
}

func (s *localStore) partURLExpireAt(uploadExpire time.Time) time.Time {
	at := time.Now().UTC().Add(s.presignTTL())
	if !uploadExpire.IsZero() && uploadExpire.Before(at) {
		return uploadExpire.UTC()
	}
	return at
}

// VerifySignedRequest 供 HTTP 层校验本地签名 URL（PUT part / GET download）。
func (s *localStore) VerifySignedRequest(method, path string, query url.Values, now time.Time) error {
	return VerifyLocalURL(s.cfg.Local.SignSecret, method, path, query, now)
}

func (s *localStore) PublicURL(key string) (string, error) {
	if s.cfg.AccessMode != AccessPublic {
		return "", ErrNotSupported
	}
	return BuildLocalPublicURL(s.cfg.PublicBaseURL, s.cfg.LocalPublicPathPrefix, key)
}

func (s *localStore) Delete(ctx context.Context, key string) error {
	key, err := NormalizeKey(key)
	if err != nil {
		return err
	}
	return s.withObjectLock(key, func() error {
		_ = os.Remove(s.currentPath(key))
		if err := os.RemoveAll(s.objectRoot(key)); err != nil {
			return err
		}
		_, dataPath, sidePath := s.objectPaths(key)
		_ = os.Remove(dataPath)
		_ = os.Remove(sidePath)
		return nil
	})
}

func (s *localStore) cleanupObjectVersions(key, current string) {
	entries, err := os.ReadDir(s.versionsDir(key))
	if err != nil {
		return
	}
	cutoff := time.Now().Add(-24 * time.Hour)
	for _, e := range entries {
		if !e.IsDir() || e.Name() == current {
			continue
		}
		info, err := e.Info()
		if err != nil || info.ModTime().After(cutoff) {
			continue
		}
		_ = os.RemoveAll(filepath.Join(s.versionsDir(key), e.Name()))
	}
}

func (s *localStore) GCExpired(ctx context.Context, now time.Time) (int, error) {
	uploads := s.uploadsDir()
	entries, err := os.ReadDir(uploads)
	if err != nil && !os.IsNotExist(err) {
		return 0, err
	}
	removed := 0
	liveHashes := make(map[string]struct{}, len(entries))
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		liveHashes[ObjectHash(e.Name())] = struct{}{}
		if err := ctx.Err(); err != nil {
			return removed, err
		}
		dir := filepath.Join(uploads, e.Name())
		unlock, lockErr := s.lockUpload(e.Name())
		if lockErr != nil {
			continue
		}
		func() {
			defer unlock()
			meta, err := s.readMeta(dir)
			if err != nil {
				return
			}
			if now.UTC().After(meta.ExpireAt) && meta.Status != uploadStatusCompleted {
				if err := os.RemoveAll(dir); err == nil {
					_ = os.Remove(filepath.Join(s.root, ".reservations", ObjectHash(e.Name())))
					removed++
				}
			}
		}()
	}
	// 清理无对应上传目录的遗留磁盘预留（崩溃残留），避免 reserveDisk 长期少算可用空间
	if rEntries, rErr := os.ReadDir(filepath.Join(s.root, ".reservations")); rErr == nil {
		for _, re := range rEntries {
			if re.IsDir() {
				continue
			}
			if _, ok := liveHashes[re.Name()]; !ok {
				_ = os.Remove(filepath.Join(s.root, ".reservations", re.Name()))
			}
		}
	}
	s.cleanupOldObjectVersions(ctx, now)
	return removed, nil
}

func (s *localStore) cleanupOldObjectVersions(ctx context.Context, now time.Time) {
	rootEntries, err := os.ReadDir(s.objectsDir())
	if err != nil {
		return
	}
	cutoff := now.Add(-24 * time.Hour)
	for _, rootEntry := range rootEntries {
		if ctx.Err() != nil || !rootEntry.IsDir() {
			return
		}
		prefixDir := filepath.Join(s.objectsDir(), rootEntry.Name())
		objectEntries, err := os.ReadDir(prefixDir)
		if err != nil {
			continue
		}
		for _, objectEntry := range objectEntries {
			if !objectEntry.IsDir() {
				continue
			}
			h := objectEntry.Name()
			if len(h) != 64 {
				continue
			}
			_ = s.withObjectHashLock(h, func() error {
				root := filepath.Join(prefixDir, h)
				current, _ := s.readCurrentVersionByHash(root)
				versions := filepath.Join(root, "versions")
				items, err := os.ReadDir(versions)
				if err != nil {
					return nil
				}
				for _, item := range items {
					if !item.IsDir() || item.Name() == current {
						continue
					}
					info, err := item.Info()
					if err == nil && info.ModTime().Before(cutoff) {
						_ = os.RemoveAll(filepath.Join(versions, item.Name()))
					}
				}
				return nil
			})
		}
	}
}

func (s *localStore) readCurrentVersionByHash(root string) (string, error) {
	b, err := os.ReadFile(filepath.Join(root, "CURRENT"))
	if err != nil {
		return "", err
	}
	v := strings.TrimSpace(string(b))
	if len(v) != 32 {
		return "", ErrObjectNotFound
	}
	if _, err := hex.DecodeString(v); err != nil {
		return "", ErrObjectNotFound
	}
	return v, nil
}

func (s *localStore) loadUpload(key, uploadID string) (string, *uploadMeta, error) {
	key, err := NormalizeKey(key)
	if err != nil {
		return "", nil, err
	}
	if err := validateUploadID(uploadID); err != nil {
		return "", nil, err
	}
	dir := s.uploadDir(uploadID)
	meta, err := s.readMeta(dir)
	if err != nil {
		return "", nil, err
	}
	if meta.Key != key {
		return "", nil, ErrUploadNotFound
	}
	return dir, meta, nil
}

func (s *localStore) readMeta(dir string) (*uploadMeta, error) {
	path := filepath.Join(dir, "meta.json")
	if err := assertRegularFileUnderRoot(s.root, path); err != nil {
		return nil, ErrUploadNotFound
	}
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, ErrUploadNotFound
		}
		return nil, err
	}
	var meta uploadMeta
	if err := json.Unmarshal(b, &meta); err != nil {
		return nil, err
	}
	if meta.Parts == nil {
		meta.Parts = map[string]PartResult{}
	}
	return &meta, nil
}

func (s *localStore) writeMeta(dir string, meta *uploadMeta) error {
	path := filepath.Join(dir, "meta.json")
	tmp := path + ".tmp"
	b, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		return err
	}
	if err := writeFileSync(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func writeFileSync(path string, data []byte, perm os.FileMode) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, perm)
	if err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}

func (s *localStore) ensureDiskSpace(need int64) error {
	var st syscall.Statfs_t
	if err := syscall.Statfs(s.root, &st); err != nil {
		return nil // 无法探测时不阻断
	}
	free := int64(st.Bavail) * int64(st.Bsize)
	if free < need*2 {
		return ErrInsufficientSpace
	}
	return nil
}

func (s *localStore) reserveDisk(ctx context.Context, uploadID string, need int64) (func(), error) {
	reservationDir := filepath.Join(s.root, ".reservations")
	if err := os.MkdirAll(reservationDir, 0o700); err != nil {
		return func() {}, err
	}
	lockPath := filepath.Join(s.root, ".locks", "budget.lock")
	if err := os.MkdirAll(filepath.Dir(lockPath), 0o700); err != nil {
		return func() {}, err
	}
	lockFile, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return func() {}, err
	}
	if err := syscall.Flock(int(lockFile.Fd()), syscall.LOCK_EX); err != nil {
		_ = lockFile.Close()
		return func() {}, err
	}
	unlock := func() {
		_ = syscall.Flock(int(lockFile.Fd()), syscall.LOCK_UN)
		_ = lockFile.Close()
	}
	if err := ctx.Err(); err != nil {
		unlock()
		return func() {}, err
	}
	entries, _ := os.ReadDir(reservationDir)
	var reserved int64
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(reservationDir, entry.Name()))
		if err != nil {
			continue
		}
		n, _ := strconv.ParseInt(strings.TrimSpace(string(raw)), 10, 64)
		if n > 0 {
			reserved += n
		}
	}
	var st syscall.Statfs_t
	if err := syscall.Statfs(s.root, &st); err == nil {
		free := int64(st.Bavail) * int64(st.Bsize)
		if free-reserved < need*2 {
			unlock()
			return func() {}, ErrInsufficientSpace
		}
	}
	reservationPath := filepath.Join(reservationDir, ObjectHash(uploadID))
	if err := os.WriteFile(reservationPath, []byte(strconv.FormatInt(need, 10)), 0o600); err != nil {
		unlock()
		return func() {}, err
	}
	unlock()
	return func() {
		lockFile, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0o600)
		if err != nil {
			return
		}
		if syscall.Flock(int(lockFile.Fd()), syscall.LOCK_EX) == nil {
			_ = os.Remove(reservationPath)
			_ = syscall.Flock(int(lockFile.Fd()), syscall.LOCK_UN)
		}
		_ = lockFile.Close()
	}, nil
}

func readSidecar(path string) (objectSidecar, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return objectSidecar{}, ErrObjectNotFound
	}
	var side objectSidecar
	if err := json.Unmarshal(b, &side); err != nil {
		return objectSidecar{}, err
	}
	return side, nil
}

func newUploadID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}

func validateUploadID(id string) error {
	id = strings.TrimSpace(id)
	if len(id) != 32 {
		return ErrUploadNotFound
	}
	if _, err := hex.DecodeString(id); err != nil {
		return ErrUploadNotFound
	}
	return nil
}

func ensureUnderRoot(root, path string) error {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return err
	}
	absPath, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	// 尽量解析 symlink 后再比前缀
	if evalRoot, err := filepath.EvalSymlinks(absRoot); err == nil {
		absRoot = evalRoot
	}
	if evalPath, err := filepath.EvalSymlinks(absPath); err == nil {
		absPath = evalPath
	}
	rel, err := filepath.Rel(absRoot, absPath)
	if err != nil || strings.HasPrefix(rel, "..") {
		return ErrInvalidKey
	}
	return nil
}

func assertRegularFileUnderRoot(root, path string) error {
	if err := ensureUnderRoot(root, filepath.Dir(path)); err != nil {
		return err
	}
	st, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if st.Mode()&os.ModeSymlink != 0 {
		return ErrInvalidKey
	}
	if !st.Mode().IsRegular() && !st.IsDir() {
		return ErrInvalidKey
	}
	return nil
}

func copyWithContext(ctx context.Context, dst io.Writer, src io.Reader, buf []byte) (int64, error) {
	if buf == nil {
		buf = make([]byte, DefaultCopyBuffer)
	}
	var written int64
	for {
		if err := ctx.Err(); err != nil {
			return written, err
		}
		nr, er := src.Read(buf)
		if nr > 0 {
			nw, ew := dst.Write(buf[0:nr])
			if nw > 0 {
				written += int64(nw)
			}
			if ew != nil {
				return written, ew
			}
			if nr != nw {
				return written, io.ErrShortWrite
			}
		}
		if er != nil {
			if er == io.EOF {
				return written, nil
			}
			return written, er
		}
	}
}
