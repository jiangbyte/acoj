package role

import "github.com/jiangbyte/acoj/common/model"

const (
	DataScopeSelf         = model.DataScopeSelf
	DataScopeDept         = model.DataScopeDept
	DataScopeDeptAndBelow = model.DataScopeDeptAndBelow
	DataScopeCustom       = model.DataScopeCustom
	DataScopeAll          = model.DataScopeAll
)

// SysRole 系统角色。
type SysRole = model.SysRole
