// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package profile

import (
	"context"

	"github.com/jiangbyte/light-gozero/service/portal/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/portal/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ProfileAvatarGetLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewProfileAvatarGetLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ProfileAvatarGetLogic {
	return &ProfileAvatarGetLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ProfileAvatarGetLogic) ProfileAvatarGet(req *types.ProfileAvatarGetReq) error {
	// todo: add your logic here and delete this line

	return nil
}
