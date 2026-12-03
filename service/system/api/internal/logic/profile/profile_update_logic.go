package profile

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"

	"github.com/jiangbyte/light-gozero/common/authctx"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/idconvert"
	"github.com/jiangbyte/light-gozero/common/operlog"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"
)

type ProfileUpdateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewProfileUpdateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ProfileUpdateLogic {
	return &ProfileUpdateLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

// ProfileUpdate 仅更新当前登录用户昵称；仅 Auth，与用户管理 /user/update 分离。
func (l *ProfileUpdateLogic) ProfileUpdate(req *types.ProfileUpdateReq) error {
	// 1. uid 只来自登录上下文，禁止改他人
	uid, err := idconvert.ParseID(authctx.UserId(l.ctx))
	if err != nil || uid == 0 {
		return errorx.New(401, "未登录")
	}

	// 2. 校验昵称
	nickname := strings.TrimSpace(req.Nickname)
	if nickname == "" {
		return errorx.New(400, "昵称不能为空")
	}
	if utf8.RuneCountInString(nickname) > 64 {
		return errorx.New(400, "昵称长度不能超过 64")
	}

	// 3. 只落库 nickname，不动 avatar；无变化则直接返回
	user, err := l.svcCtx.Repo.User.FindById(l.ctx, uid)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errorx.New(404, "用户不存在")
		}
		return err
	}
	if user.Nickname == nickname {
		return nil
	}
	user.Nickname = nickname
	user.UpdatedBy = uid
	if err := l.svcCtx.Repo.User.Save(l.ctx, user); err != nil {
		return err
	}
	operlog.SetSummary(l.ctx, "更新昵称")
	return nil
}
