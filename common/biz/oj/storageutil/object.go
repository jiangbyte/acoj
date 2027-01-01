package storageutil

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"

	"github.com/jiangbyte/acoj/common/storage"
)

// PutBytes uploads testcase data using the same multipart path as large files.
func PutBytes(ctx context.Context, store storage.Store, key string, data []byte, contentType string) error {
	_, err := storage.UploadReader(ctx, store, key, bytes.NewReader(data), int64(len(data)), contentType)
	return err
}

// ReadAll 读取对象全部字节。
func ReadAll(ctx context.Context, store storage.Store, key string) ([]byte, error) {
	rc, _, err := store.Open(ctx, key)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rc.Close() }()
	return io.ReadAll(rc)
}

// SHA256Hex 计算哈希。
func SHA256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
