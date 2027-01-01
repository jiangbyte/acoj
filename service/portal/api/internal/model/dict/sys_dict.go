package dict

import "github.com/jiangbyte/acoj/common/model"

// SysDict 系统字典：parent_id 空为类型，否则为字典项（portal 只读复用 sys_dict）。
type SysDict = model.SysDict
