package storage

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"path"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jiangbyte/light-gozero/common/errorx"
)

const maxOriginalRunes = 200

var unsafeNameChars = regexp.MustCompile(`[^a-zA-Z0-9._-]+`)

// SanitizeOriginalName 清洗原始文件名，仅保留 key 白名单字符。
func SanitizeOriginalName(name string) (string, error) {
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

// BuildObjectKey 生成服务端 object_key：{prefix}/{userId}/{yyyy}/{rand}_{safeName}。
func BuildObjectKey(prefix string, userID uint64, originalName string) (string, error) {
	safe, err := SanitizeOriginalName(originalName)
	if err != nil {
		return "", err
	}
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", errorx.New(500, "生成对象键失败")
	}
	key := fmt.Sprintf("%s/%d/%s/%s_%s", prefix, userID, time.Now().UTC().Format("2006"), hex.EncodeToString(b[:]), safe)
	return NormalizeKey(key)
}

// AssemblePublicURL AccessMode=public 时取稳定公开 URL；否则返回空串。
func AssemblePublicURL(store Store, objectKey string) string {
	if store == nil || store.AccessMode() != AccessPublic {
		return ""
	}
	u, err := store.PublicURL(objectKey)
	if err != nil {
		return ""
	}
	return u
}

// ExpireAtUTC 按秒数计算 UTC 过期时间；sec≤0 时用 fallbackSec。
func ExpireAtUTC(sec, fallbackSec int) time.Time {
	if sec <= 0 {
		sec = fallbackSec
	}
	if sec <= 0 {
		sec = 86400
	}
	return time.Now().UTC().Add(time.Duration(sec) * time.Second)
}
