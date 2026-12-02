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
	"github.com/jiangbyte/light-gozero/common/convert"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/idconvert"
	"github.com/jiangbyte/light-gozero/common/storage"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/model/bizfile"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/model/sysfile"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"
)

const (
	sourceSys = "sys"
	sourceBiz = "biz"

	gatewayAPIPrefix = "/api/system/v1"
	maxOriginalRunes = 200
)

var unsafeNameChars = regexp.MustCompile(`[^a-zA-Z0-9._-]+`)

func parseSource(s string) (string, error) {
	s = strings.TrimSpace(strings.ToLower(s))
	if s == "" {
		return sourceSys, nil
	}
	if s != sourceSys && s != sourceBiz {
		return "", errorx.New(400, "source 须为 sys 或 biz")
	}
	return s, nil
}

// sanitizeOriginalName 清洗原始文件名，仅保留 key 白名单字符。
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

// buildObjectKey 生成服务端 object_key：{prefix}/{userId}/{yyyy}/{rand}_{safeName}。
func buildObjectKey(prefix string, userID uint64, originalName string) (string, error) {
	safe, err := sanitizeOriginalName(originalName)
	if err != nil {
		return "", err
	}
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", errorx.New(500, "生成对象键失败")
	}
	key := fmt.Sprintf("%s/%d/%s/%s_%s", prefix, userID, time.Now().UTC().Format("2006"), hex.EncodeToString(b[:]), safe)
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

func toSysFileInfo(row *sysfile.SysFile, url string) types.FileInfo {
	return types.FileInfo{
		Id:           idconvert.FormatID(row.Id),
		Source:       sourceSys,
		ObjectKey:    row.ObjectKey,
		OriginalName: row.OriginalName,
		ContentType:  row.ContentType,
		SizeBytes:    convert.Int64ToString(int64(row.SizeBytes)),
		MerkleSha256: row.MerkleSha256,
		ChunkCount:   convert.Int64ToString(int64(row.ChunkCount)),
		Provider:     row.Provider,
		AccessMode:   row.AccessMode,
		BizType:      row.BizType,
		BizId:        idconvert.FormatID(row.BizId),
		Url:          url,
		CreatedBy:    idconvert.FormatID(row.CreatedBy),
		UpdatedBy:    idconvert.FormatID(row.UpdatedBy),
		CreatedAt:    convert.TimeToString(row.CreatedAt),
		UpdatedAt:    convert.TimeToString(row.UpdatedAt),
	}
}

func toBizFileInfo(row *bizfile.BizFile, url string) types.FileInfo {
	return types.FileInfo{
		Id:           idconvert.FormatID(row.Id),
		Source:       sourceBiz,
		ObjectKey:    row.ObjectKey,
		OriginalName: row.OriginalName,
		ContentType:  row.ContentType,
		SizeBytes:    convert.Int64ToString(int64(row.SizeBytes)),
		MerkleSha256: row.MerkleSha256,
		ChunkCount:   convert.Int64ToString(int64(row.ChunkCount)),
		Provider:     row.Provider,
		AccessMode:   row.AccessMode,
		BizType:      row.BizType,
		BizId:        idconvert.FormatID(row.BizId),
		Url:          url,
		CreatedBy:    idconvert.FormatID(row.CreatedBy),
		UpdatedBy:    idconvert.FormatID(row.UpdatedBy),
		CreatedAt:    convert.TimeToString(row.CreatedAt),
		UpdatedAt:    convert.TimeToString(row.UpdatedAt),
	}
}

func uploadExpireAt(ctx context.Context, appCfg *appcfg.Service) time.Time {
	sec := appCfg.GetInt(ctx, appcfg.KeyStorageUploadExpireSeconds, appcfg.DefaultStorageUploadExpireSeconds)
	if sec <= 0 {
		sec = appcfg.DefaultStorageUploadExpireSeconds
	}
	return time.Now().UTC().Add(time.Duration(sec) * time.Second)
}
