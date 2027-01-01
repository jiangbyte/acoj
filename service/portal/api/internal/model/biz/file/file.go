package file

import "github.com/jiangbyte/acoj/common/model"

// BizFile 门户文件元数据（存 object_key，不存 URL）。
type BizFile = model.BizFile

const (
	UploadStatusUploading  = model.UploadStatusUploading
	UploadStatusCompleting = model.UploadStatusCompleting
	UploadStatusCompleted  = model.UploadStatusCompleted
	UploadStatusAborted    = model.UploadStatusAborted
)

// BizFileUpload 门户文件上传会话。
type BizFileUpload = model.BizFileUpload
