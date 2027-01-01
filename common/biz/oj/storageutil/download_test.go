package storageutil

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/jiangbyte/acoj/common/storage"
)

func TestDownloadFilePublishesOnlyVerifiedContent(t *testing.T) {
	ctx := context.Background()
	store, err := storage.New(storage.Config{
		Provider: storage.ProviderLocal, AccessMode: storage.AccessPrivate,
		ChunkSizeBytes: 64 << 10, MaxObjectBytes: 8 << 20,
		Local: storage.LocalConfig{Root: t.TempDir(), SignSecret: "test-secret"},
	})
	if err != nil {
		t.Fatal(err)
	}
	payload := bytes.Repeat([]byte("a testcase output line\n"), 100000)
	if err := PutBytes(ctx, store, "cases/large.out", payload, ""); err != nil {
		t.Fatal(err)
	}

	dst := filepath.Join(t.TempDir(), "result.out")
	if err := os.WriteFile(dst, []byte("previous"), 0o644); err != nil {
		t.Fatal(err)
	}
	err = DownloadFile(ctx, store, "cases/large.out", dst, SHA256Hex([]byte("incorrect")))
	if !errors.Is(err, storage.ErrChecksumMismatch) {
		t.Fatalf("checksum mismatch: %v", err)
	}
	got, err := os.ReadFile(dst)
	if err != nil || string(got) != "previous" {
		t.Fatalf("previous output was replaced: %q, %v", got, err)
	}
	if err := DownloadFile(ctx, store, "cases/large.out", dst, SHA256Hex(payload)); err != nil {
		t.Fatal(err)
	}
	got, err = os.ReadFile(dst)
	if err != nil || !bytes.Equal(got, payload) {
		t.Fatalf("published output differs: length=%d err=%v", len(got), err)
	}
}
