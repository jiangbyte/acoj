package profile

import (
	"context"
	"errors"

	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"

	"github.com/jiangbyte/light-gozero/common/authctx"
	"github.com/jiangbyte/light-gozero/common/convert"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/idconvert"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"
)

type ProfileMeLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewProfileMeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ProfileMeLogic {
	return &ProfileMeLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

// ProfileMe 返回当前登录用户个人资料；仅 Auth，不做 RBAC/datascope。
func (l *ProfileMeLogic) ProfileMe() (*types.ProfileMeResp, error) {
	// 1. 取登录 uid
	uid, err := idconvert.ParseID(authctx.UserId(l.ctx))
	if err != nil || uid == 0 {
		return nil, errorx.New(401, "未登录")
	}

	// 2. 查本人用户行
	user, err := l.svcCtx.Repo.User.FindById(l.ctx, uid)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errorx.New(404, "用户不存在")
		}
		return nil, err
	}

	// 3. 按 org_id 取组织名（避免依赖需权限的 /org/tree）；查不到不阻断资料返回
	orgName := ""
	if user.OrgId > 0 {
		org, oErr := l.svcCtx.Repo.Org.FindById(l.ctx, user.OrgId)
		if oErr != nil {
			if !errors.Is(oErr, gorm.ErrRecordNotFound) {
				l.Errorf("profile me load org id=%d: %v", user.OrgId, oErr)
			}
		} else if org != nil {
			orgName = org.Name
		}
	}

	return &types.ProfileMeResp{
		Id:        idconvert.FormatID(user.Id),
		OrgId:     idconvert.FormatID(user.OrgId),
		OrgName:   orgName,
		Username:  user.Username,
		Nickname:  user.Nickname,
		Avatar:    user.Avatar,
		Status:    convert.Int64ToString(user.Status),
		CreatedAt: convert.TimeToString(user.CreatedAt),
		UpdatedAt: convert.TimeToString(user.UpdatedAt),
	}, nil
}
