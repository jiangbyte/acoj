package repo

import (
	"context"
	"errors"

	"github.com/jiangbyte/acoj/common/biz/oj/model"
	"github.com/jiangbyte/acoj/common/errorx"
	"gorm.io/gorm"
)

// FindSubmissionRequest looks up a retry within the authenticated user's scope.
func (r *Repo) FindSubmissionRequest(ctx context.Context, userID uint64, requestID, digest string) (*model.OjSubmission, error) {
	var previous model.OjSubmission
	err := r.db.WithContext(ctx).Select("id", "request_digest").
		Where("user_id = ? AND request_id = ?", userID, requestID).Take(&previous).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if previous.RequestDigest != digest {
		return nil, errorx.New(409, "请求 ID 已用于其他提交内容")
	}
	return &previous, nil
}
