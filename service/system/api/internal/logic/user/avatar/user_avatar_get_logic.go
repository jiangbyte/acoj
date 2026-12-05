// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package avatar

import (
	"context"

	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UserAvatarGetLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUserAvatarGetLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UserAvatarGetLogic {
	return &UserAvatarGetLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UserAvatarGetLogic) UserAvatarGet(req *types.UserAvatarGetReq) error {
	// todo: add your logic here and delete this line

	return nil
}
