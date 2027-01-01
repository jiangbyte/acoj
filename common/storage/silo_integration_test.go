//go:build integration

package storage

import (
	"bytes"
	"context"
	"crypto/sha256"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"io"
	"os"
	"testing"
	"time"
)

func TestSiloMultipart(t *testing.T) {
	endpoint := os.Getenv("SILO_TEST_ENDPOINT")
	if endpoint == "" {
		t.Skip("use make test-s3")
	}
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	st, err := newS3Store(Config{Provider: ProviderS3, AccessMode: AccessPrivate, ChunkSizeBytes: MinS3ChunkSizeBytes, MaxObjectBytes: 256 << 20, S3: S3Config{Endpoint: endpoint, Bucket: "acoj-test", AccessKey: "acojtest", SecretKey: os.Getenv("SILO_TEST_PASSWORD"), Region: "us-east-1", ForcePathStyle: true}})
	if err != nil {
		t.Fatal(err)
	}
	store := st.(*s3Store)
	if _, err := store.client.CreateBucket(ctx, &s3.CreateBucketInput{Bucket: &store.bucket}); err != nil {
		t.Fatal(err)
	}
	src := bytes.Repeat([]byte("acoj-silo"), (8<<20)+1)
	if _, err := UploadReader(ctx, st, "test/file", bytes.NewReader(src), int64(len(src)), ""); err != nil {
		t.Fatal(err)
	}
	body, _, err := st.Open(ctx, "test/file")
	if err != nil {
		t.Fatal(err)
	}
	defer body.Close()
	h := sha256.New()
	n, err := io.Copy(h, body)
	want := sha256.Sum256(src)
	if err != nil || n != int64(len(src)) || !bytes.Equal(h.Sum(nil), want[:]) {
		t.Fatal(n, err)
	}
	t.Logf("verified %d bytes SHA256 %x", n, want)
	if err := st.Delete(ctx, "test/file"); err != nil {
		t.Fatal(err)
	}
	if _, err := UploadReader(ctx, st, "test/short", bytes.NewReader(src[:MinS3ChunkSizeBytes]), MinS3ChunkSizeBytes+1, ""); err == nil {
		t.Fatal("accepted short body")
	}
	list, err := store.client.ListMultipartUploads(ctx, &s3.ListMultipartUploadsInput{Bucket: &store.bucket})
	if err != nil || len(list.Uploads) != 0 {
		t.Fatalf("abandoned upload: %v %v", list, err)
	}
}
