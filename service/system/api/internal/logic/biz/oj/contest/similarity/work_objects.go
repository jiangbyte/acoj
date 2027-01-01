package similarity

import (
	"archive/zip"
	"context"
	"encoding/json"
	"errors"
	oj "github.com/jiangbyte/acoj/common/biz/oj"
	"github.com/jiangbyte/acoj/common/biz/similarity/pb"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	s3types "github.com/aws/aws-sdk-go-v2/service/s3/types"
)

func objectClient() (*s3.Client, *string) {
	endpoint := os.Getenv("ACOJ_WORK_S3_ENDPOINT")
	if endpoint == "" {
		return nil, nil
	}
	return s3.New(s3.Options{Region: "us-east-1", BaseEndpoint: aws.String(endpoint), UsePathStyle: true,
			Credentials: credentials.NewStaticCredentialsProvider(os.Getenv("ACOJ_WORK_S3_KEY"), os.Getenv("ACOJ_WORK_S3_SECRET"), "")}),
		aws.String(os.Getenv("ACOJ_WORK_S3_BUCKET"))
}

func archiveInput(ctx context.Context, root, key string) error {
	client, bucket := objectClient()
	if _, err := client.HeadBucket(ctx, &s3.HeadBucketInput{Bucket: bucket}); err != nil {
		if _, err := client.CreateBucket(ctx, &s3.CreateBucketInput{Bucket: bucket}); err != nil {
			var exists *s3types.BucketAlreadyOwnedByYou
			if !errors.As(err, &exists) {
				return err
			}
		}
	}
	file, err := os.CreateTemp("", "similarity-input-")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	defer file.Close()
	archive := zip.NewWriter(file)
	err = filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		dst, err := archive.Create(filepath.ToSlash(rel))
		if err != nil {
			return err
		}
		src, err := os.Open(path)
		if err != nil {
			return err
		}
		defer src.Close()
		_, err = io.Copy(dst, src)
		return err
	})
	if err != nil {
		return err
	}
	if err := archive.Close(); err != nil {
		return err
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return err
	}
	_, err = client.PutObject(ctx, &s3.PutObjectInput{Bucket: bucket, Key: &key, Body: file})
	return err
}

// reportDirectory rehydrates reports on System replicas that did not consume
// the result message. Legacy reports without object keys retain local reads.
func reportDirectory(ctx context.Context, run oj.OjContestSimilarityRun) (string, func(), error) {
	if !strings.HasPrefix(run.SourceDir, "s3/") {
		return run.ResultDir, func() {}, nil
	}
	if _, err := os.Stat(filepath.Join(run.ResultDir, "pairs.jsonl")); err == nil {
		return run.ResultDir, func() {}, nil
	}
	var result pb.CompareResult
	if err := json.Unmarshal([]byte(run.SummaryJSON), &result); err != nil {
		return "", nil, err
	}
	base, err := os.MkdirTemp("", "acoj-report-")
	if err != nil {
		return "", nil, err
	}
	cleanup := func() { _ = os.RemoveAll(base) }
	if err := stageResult(ctx, "", base, &run, &result); err != nil {
		cleanup()
		return "", nil, err
	}
	return run.ResultDir, cleanup, nil
}
