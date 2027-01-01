package storageutil

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/jiangbyte/acoj/common/storage"
)

// DownloadFile verifies content while streaming and publishes the destination
// only after the complete object is written.
func DownloadFile(ctx context.Context, store storage.Store, key, destination, sha256 string) error {
	src, object, err := store.Open(ctx, key)
	if err != nil {
		return err
	}
	defer src.Close()
	if object.Size < 0 || object.Size > store.MaxObjectBytes() {
		return storage.ErrTooLarge
	}
	tmp, err := os.CreateTemp(filepath.Dir(destination), ".download-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()
	hash := storage.NewSHA256()
	n, err := io.Copy(io.MultiWriter(tmp, hash), io.LimitReader(src, object.Size+1))
	if err != nil {
		return err
	}
	if n != object.Size {
		return fmt.Errorf("读取对象 %q 的大小不符，预期 %d，实际 %d", key, object.Size, n)
	}
	if sha256 == "" {
		sha256 = object.Integrity.ContentSHA256
	}
	if sha256 != "" && !storage.EqualSHA256Hex(sha256, storage.HexSHA256(hash.Sum(nil))) {
		return storage.ErrChecksumMismatch
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := tmp.Chmod(0o644); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), destination)
}
