package sysfile

import "github.com/jiangbyte/acoj/common/model"

// SysFile 系统文件元数据（存 object_key，不存 URL）。
type SysFile = model.SysFile

const (
	UploadStatusUploading  = model.UploadStatusUploading
	UploadStatusCompleting = model.UploadStatusCompleting
	UploadStatusCompleted  = model.UploadStatusCompleted
	UploadStatusAborted    = model.UploadStatusAborted
)

// SysFileUpload 系统文件上传会话（绑定所有者）。
type SysFileUpload = model.SysFileUpload
