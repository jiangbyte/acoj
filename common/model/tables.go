package model

// Tables 返回由业务模型定义的全部后台/门户表。
func Tables() []any {
	return []any{
		&SysOrg{}, &SysUser{}, &SysRole{}, &SysResource{},
		&RelUserRole{}, &RelRoleResource{}, &RelRoleOrg{},
		&SysConfig{}, &SysDict{}, &SysNotice{},
		&SysFile{}, &BizFile{}, &SysFileUpload{}, &BizFileUpload{},
		&SysUserShortcut{}, &BizUser{}, &BizPasswordHistory{}, &SysPasswordHistory{},
		&LoginLog{}, &OperLog{},
	}
}
