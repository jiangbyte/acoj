package file

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"path"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jiangbyte/light-gozero/common/appcfg"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/storage"
)

const (
	gatewayAPIPrefix = "/api/portal/v1"
	maxOriginalRunes = 200
)

var unsafeNameChars = regexp.MustCompile(`[^a-zA-Z0-9._-]+`)

func sanitizeOriginalName(name string) (string, error) {
	name = strings.TrimSpace(path.Base(name))
	if name == "" || name == "." || name == ".." {
		return "", errorx.New(400, "原始文件名无效")
	}
	if utf8.RuneCountInString(name) > maxOriginalRunes {
		return "", errorx.New(400, "原始文件名过长")
	}
	safe := unsafeNameChars.ReplaceAllString(name, "_")
	safe = strings.Trim(safe, "._-")
	if safe == "" {
		safe = "file"
	}
	return safe, nil
}

func buildObjectKey(userID uint64, originalName string) (string, error) {
	safe, err := sanitizeOriginalName(originalName)
	if err != nil {
		return "", err
	}
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", errorx.New(500, "生成对象键失败")
	}
	key := fmt.Sprintf("biz/%d/%s/%s_%s", userID, time.Now().UTC().Format("2006"), hex.EncodeToString(b[:]), safe)
	return storage.NormalizeKey(key)
}

func assemblePublicURL(store storage.Store, objectKey string) string {
	if store.AccessMode() != storage.AccessPublic {
		return ""
	}
	u, err := store.PublicURL(objectKey)
	if err != nil {
		return ""
	}
	return u
}

func uploadExpireAt(ctx context.Context, appCfg *appcfg.Service) time.Time {
	sec := appCfg.GetInt(ctx, appcfg.KeyStorageUploadExpireSeconds, appcfg.DefaultStorageUploadExpireSeconds)
	if sec <= 0 {
		sec = appcfg.DefaultStorageUploadExpireSeconds
	}
	return time.Now().UTC().Add(time.Duration(sec) * time.Second)
}
