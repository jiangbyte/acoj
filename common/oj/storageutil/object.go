package storageutil

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"

	"github.com/jiangbyte/acoj/common/storage"
)

// PutBytes 以单分片完成上传小对象。
func PutBytes(ctx context.Context, store storage.Store, key string, data []byte, contentType string) error {
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	sum := sha256.Sum256(data)
	chunkHex := hex.EncodeToString(sum[:])
	uploadID, err := store.Initiate(ctx, key, storage.InitiateOpts{ContentType: contentType})
	if err != nil {
		return err
	}
	part, err := store.PutPart(ctx, key, uploadID, 1, bytes.NewReader(data), int64(len(data)), chunkHex)
	if err != nil {
		_ = store.Abort(ctx, key, uploadID)
		return err
	}
	_, err = store.Complete(ctx, key, uploadID, []storage.PartResult{part}, "")
	if err != nil {
		_ = store.Abort(ctx, key, uploadID)
		return err
	}
	return nil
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
