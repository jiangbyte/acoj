package shortcut

import "github.com/jiangbyte/acoj/common/model"

// SysUserShortcut 用户个人快捷入口：只存资源 ID，展示字段始终跟资源走。
type SysUserShortcut = model.SysUserShortcut

// MaxPerUser 单用户快捷入口硬上限，list 与 create 共用。
const MaxPerUser = model.MaxPerUser
