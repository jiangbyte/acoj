package storage

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"time"
)

// UploadReader streams a known-size object through the internal multipart API.
// Memory usage is bounded by one configured part per upload.
func UploadReader(ctx context.Context, store Store, key string, src io.Reader, size int64, contentType string) (ObjectInfo, error) {
	if size < 0 {
		return ObjectInfo{}, ErrInvalidPart
	}
	chunkSize := store.ChunkSize()
	if chunkSize <= 0 || size > store.MaxObjectBytes() || (size-1)/chunkSize+1 > int64(store.MaxParts()) {
		return ObjectInfo{}, ErrTooLarge
	}
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	uploadID, err := store.Initiate(ctx, key, InitiateOpts{ContentType: contentType, MaxSize: size})
	if err != nil {
		return ObjectInfo{}, err
	}
	completed := false
	defer func() {
		if !completed {
			abortCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
			defer cancel()
			_ = store.Abort(abortCtx, key, uploadID)
		}
	}()

	buf := make([]byte, min(chunkSize, size))
	parts := make([]PartResult, 0, (size-1)/chunkSize+1)
	for remaining := size; remaining > 0 || len(parts) == 0; {
		if err := ctx.Err(); err != nil {
			return ObjectInfo{}, err
		}
		part := buf[:min(remaining, chunkSize)]
		if _, err := io.ReadFull(src, part); err != nil {
			return ObjectInfo{}, fmt.Errorf("read upload part %d: %w", len(parts)+1, err)
		}
		hash := NewSHA256()
		_, _ = hash.Write(part)
		checksum := HexSHA256(hash.Sum(nil))
		body := bytes.NewReader(part)
		var result PartResult
		if s3, ok := store.(*s3Store); ok {
			result, err = s3.putServerPart(ctx, key, uploadID, len(parts)+1, body, int64(len(part)), checksum)
		} else {
			result, err = store.PutPart(ctx, key, uploadID, len(parts)+1, body, int64(len(part)), checksum)
		}
		if err != nil {
			return ObjectInfo{}, err
		}
		parts = append(parts, result)
		remaining -= int64(len(part))
	}
	var extra [1]byte
	if n, err := io.ReadFull(src, extra[:]); n != 0 || !errors.Is(err, io.EOF) {
		if err != nil {
			return ObjectInfo{}, err
		}
		return ObjectInfo{}, fmt.Errorf("upload stream exceeds declared size %d", size)
	}
	info, err := store.Complete(ctx, key, uploadID, parts, "")
	completed = err == nil
	return info, err
}
