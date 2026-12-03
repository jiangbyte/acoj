package storage

import (
	"errors"

	"github.com/jiangbyte/light-gozero/common/errorx"
)

var (
	ErrInvalidKey         = errors.New("storage: invalid key")
	ErrInvalidPart        = errors.New("storage: invalid part")
	ErrChecksumMismatch   = errors.New("storage: checksum mismatch")
	ErrUploadNotFound     = errors.New("storage: upload not found")
	ErrUploadExpired      = errors.New("storage: upload expired")
	ErrUploadState        = errors.New("storage: invalid upload state")
	ErrTooLarge           = errors.New("storage: object or part too large")
	ErrPartExistsConflict = errors.New("storage: part exists with different checksum")
	ErrDirectUploadOnly   = errors.New("storage: direct upload only")
	ErrNotSupported       = errors.New("storage: not supported")
	ErrObjectNotFound     = errors.New("storage: object not found")
	ErrInsufficientSpace  = errors.New("storage: insufficient disk space")
	ErrInvalidConfig      = errors.New("storage: invalid config")
	ErrMerkleMismatch     = errors.New("storage: merkle mismatch")
)

// MapError 将存储哨兵错误映射为对外业务错误，避免暴露盘符路径。
func MapError(err error) error {
	if err == nil {
		return nil
	}
	switch {
	case errors.Is(err, ErrInvalidKey):
		return errorx.New(400, "对象键无效")
	case errors.Is(err, ErrInvalidPart):
		return errorx.New(400, "分片参数无效")
	case errors.Is(err, ErrChecksumMismatch), errors.Is(err, ErrMerkleMismatch):
		return errorx.New(400, "校验失败")
	case errors.Is(err, ErrPartExistsConflict):
		return errorx.New(409, "分片已存在且校验不一致")
	case errors.Is(err, ErrUploadNotFound), errors.Is(err, ErrObjectNotFound):
		return errorx.New(404, "资源不存在")
	case errors.Is(err, ErrUploadExpired):
		return errorx.New(410, "上传会话已过期")
	case errors.Is(err, ErrUploadState):
		return errorx.New(409, "上传会话状态不允许此操作")
	case errors.Is(err, ErrTooLarge), errors.Is(err, ErrInsufficientSpace):
		return errorx.New(413, "对象过大或磁盘空间不足")
	case errors.Is(err, ErrDirectUploadOnly):
		return errorx.New(400, "当前存储仅支持直传")
	case errors.Is(err, ErrNotSupported):
		return errorx.New(400, "当前模式不支持该操作")
	default:
		return err
	}
}
