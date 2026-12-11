package dict

import (
	"github.com/jiangbyte/light-gozero/common/convert"
	dictmodel "github.com/jiangbyte/light-gozero/service/system/api/internal/model/dict"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"
)

func ToDictInfo(row *dictmodel.SysDict) *types.DictInfo {
	return &types.DictInfo{
		Id: convert.FormatID(row.Id), ParentId: convert.FormatID(row.ParentId), DictCode: row.DictCode,
		Label: row.Label, Value: row.Value,
		Sort: convert.Int64ToString(row.Sort), Status: convert.Int64ToString(row.Status),
		Remark: row.Remark, CreatedBy: convert.FormatID(row.CreatedBy), UpdatedBy: convert.FormatID(row.UpdatedBy),
		CreatedAt: convert.TimeToString(row.CreatedAt), UpdatedAt: convert.TimeToString(row.UpdatedAt),
	}
}
