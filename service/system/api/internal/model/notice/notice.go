package notice

import "github.com/jiangbyte/acoj/common/model"

// SysNotice 通知公告。
type SysNotice = model.SysNotice

const (
	StatusDraft     = model.StatusDraft
	StatusPublished = model.StatusPublished
	TypeNotice      = model.TypeNotice
	TypeAnnounce    = model.TypeAnnounce
	SideAdmin       = model.SideAdmin
	SidePortal      = model.SidePortal
)
