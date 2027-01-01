// Package workobjects transfers bounded ZIP archives between judge processes.
package workobjects

import (
	"archive/zip"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	s3types "github.com/aws/aws-sdk-go-v2/service/s3/types"
)

const maxBytes int64 = 1 << 30

type Store struct {
	client *s3.Client
	bucket *string
}

func FromEnv() *Store {
	endpoint := os.Getenv("ACOJ_WORK_S3_ENDPOINT")
	if endpoint == "" {
		return nil
	}
	return &Store{client: s3.New(s3.Options{Region: "us-east-1", BaseEndpoint: aws.String(endpoint), UsePathStyle: true,
		Credentials: credentials.NewStaticCredentialsProvider(os.Getenv("ACOJ_WORK_S3_KEY"), os.Getenv("ACOJ_WORK_S3_SECRET"), "")}),
		bucket: aws.String(os.Getenv("ACOJ_WORK_S3_BUCKET"))}
}

func (s *Store) EnsureBucket(ctx context.Context) error {
	if _, err := s.client.HeadBucket(ctx, &s3.HeadBucketInput{Bucket: s.bucket}); err == nil {
		return nil
	}
	_, err := s.client.CreateBucket(ctx, &s3.CreateBucketInput{Bucket: s.bucket})
	var exists *s3types.BucketAlreadyOwnedByYou
	if errors.As(err, &exists) {
		return nil
	}
	return err
}

// Upload preserves paths relative to root, including the selected subtree name.
func (s *Store) Upload(ctx context.Context, key, root, subtree string) error {
	archive, err := tempArchive()
	if err != nil {
		return err
	}
	defer os.Remove(archive.Name())
	defer archive.Close()
	writer := zip.NewWriter(archive)
	remaining := maxBytes
	err = filepath.WalkDir(filepath.Join(root, subtree), func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if !entry.Type().IsRegular() {
			return fmt.Errorf("non-regular file %s", path)
		}
		rel, err := filepath.Rel(root, path)
		if err != nil || !filepath.IsLocal(rel) {
			return fmt.Errorf("invalid input path")
		}
		input, err := os.OpenInRoot(root, rel)
		if err != nil {
			return err
		}
		defer input.Close()
		target, err := writer.Create(filepath.ToSlash(rel))
		if err != nil {
			return err
		}
		n, err := io.Copy(target, io.LimitReader(input, remaining+1))
		remaining -= n
		if remaining < 0 {
			return fmt.Errorf("artifact exceeds archive limit")
		}
		return err
	})
	if err != nil {
		return err
	}
	if err := writer.Close(); err != nil {
		return err
	}
	if _, err := archive.Seek(0, io.SeekStart); err != nil {
		return err
	}
	_, err = s.client.PutObject(ctx, &s3.PutObjectInput{Bucket: s.bucket, Key: &key, Body: archive})
	return err
}

// Download extracts regular local paths only, under a private directory.
func (s *Store) Download(ctx context.Context, key, dir string) error {
	response, err := s.client.GetObject(ctx, &s3.GetObjectInput{Bucket: s.bucket, Key: &key})
	if err != nil {
		return err
	}
	defer response.Body.Close()
	file, err := tempArchive()
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	defer file.Close()
	size, err := io.Copy(file, io.LimitReader(response.Body, maxBytes+(2<<20)+1))
	if err != nil {
		return err
	}
	if size > maxBytes+(2<<20) {
		return fmt.Errorf("compressed artifact exceeds archive limit")
	}
	archive, err := zip.NewReader(file, size)
	if err != nil {
		return err
	}
	if len(archive.File) > 20000 {
		return fmt.Errorf("too many artifact entries")
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	remaining := maxBytes
	for _, entry := range archive.File {
		if err := ctx.Err(); err != nil {
			return err
		}
		name := filepath.FromSlash(entry.Name)
		if !filepath.IsLocal(name) || !entry.Mode().IsRegular() || entry.UncompressedSize64 > uint64(remaining) {
			return fmt.Errorf("invalid archive entry %q", name)
		}
		if err := root.MkdirAll(filepath.Dir(name), 0700); err != nil {
			return err
		}
		n, err := extract(root, name, entry, remaining)
		if err != nil {
			return err
		}
		remaining -= n
	}
	return nil
}

func extract(root *os.Root, name string, entry *zip.File, limit int64) (int64, error) {
	input, err := entry.Open()
	if err != nil {
		return 0, err
	}
	defer input.Close()
	output, err := root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return 0, err
	}
	n, err := io.Copy(output, io.LimitReader(input, limit+1))
	closeErr := output.Close()
	if n > limit {
		return n, fmt.Errorf("expanded artifact exceeds archive limit")
	}
	return n, errors.Join(err, closeErr)
}

func tempArchive() (*os.File, error) { return os.CreateTemp("", "acoj-work-*.zip") }
