package storage

import (
	"bytes"
	"context"
	"io"
	"testing"
)

func TestUploadReaderPreservesObjectOnIncompleteTransfer(t *testing.T) {
	ctx := context.Background()
	store, err := New(testLocalCfg(t, AccessPrivate))
	if err != nil {
		t.Fatal(err)
	}
	key := "testcases/output"
	original := bytes.Repeat([]byte("test"), 40)
	if _, err := UploadReader(ctx, store, key, bytes.NewReader(original), int64(len(original)), ""); err != nil {
		t.Fatal(err)
	}
	for _, size := range []int64{1, 10} {
		if _, err := UploadReader(ctx, store, key, bytes.NewBufferString("bad"), size, ""); err == nil {
			t.Fatalf("accepted incorrect declared size %d", size)
		}
	}
	reader, _, err := store.Open(ctx, key)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	got, err := io.ReadAll(reader)
	if err != nil || !bytes.Equal(got, original) {
		t.Fatalf("object changed after failed upload: got %d bytes, err %v", len(got), err)
	}
	if _, err := UploadReader(ctx, store, "testcases/empty", bytes.NewReader(nil), 0, ""); err != nil {
		t.Fatalf("cannot store empty expected output: %v", err)
	}
}
