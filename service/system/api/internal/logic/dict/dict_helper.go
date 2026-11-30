package dict

import (
	"github.com/jiangbyte/light-gozero/common/convert"
	"github.com/jiangbyte/light-gozero/common/idconvert"
	dictmodel "github.com/jiangbyte/light-gozero/service/system/api/internal/model/dict"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"
)

func toDictInfo(row *dictmodel.SysDict) *types.DictInfo {
	return &types.DictInfo{
		Id: idconvert.FormatID(row.Id), ParentId: idconvert.FormatID(row.ParentId), DictCode: row.DictCode,
		Label: row.Label, Value: row.Value,
		Sort: convert.Int64ToString(row.Sort), Status: convert.Int64ToString(row.Status),
		Remark: row.Remark, CreatedBy: idconvert.FormatID(row.CreatedBy), UpdatedBy: idconvert.FormatID(row.UpdatedBy),
		CreatedAt: convert.TimeToString(row.CreatedAt), UpdatedAt: convert.TimeToString(row.UpdatedAt),
	}
}
