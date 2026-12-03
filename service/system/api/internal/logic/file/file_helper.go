package file

import (
	"strings"

	"github.com/jiangbyte/light-gozero/common/convert"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/idconvert"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/model/bizfile"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/model/sysfile"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"
)

const (
	sourceSys = "sys"
	sourceBiz = "biz"

	gatewayAPIPrefix = "/api/system/v1"
)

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
