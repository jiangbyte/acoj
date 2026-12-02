package user

import (
	"context"
	"errors"
	"strconv"

	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"

	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/idconvert"
	"github.com/jiangbyte/acoj/service/portal/api/internal/svc"
	"github.com/jiangbyte/acoj/service/portal/api/internal/types"
)

type PortalUserPublicLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPortalUserPublicLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PortalUserPublicLogic {
	return &PortalUserPublicLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

/**
 * 公开用户主页：按用户 ID 查询；只返回昵称/头像/统计，不返回登录名等敏感字段。
 */
func (l *PortalUserPublicLogic) PortalUserPublic(req *types.PortalUserPublicReq) (resp *types.PortalUserPublicResp, err error) {
	// 1. 校验用户 ID
	uid, err := idconvert.ParseID(req.Id)
	if err != nil || uid == 0 {
		return nil, errorx.New(400, "用户 ID 无效")
	}

	// 2. 查启用账号；禁用/不存在统一 404，避免探测
	u, err := l.svcCtx.BizUser.FindPublicById(l.ctx, uid)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errorx.New(404, "用户不存在")
		}
		return nil, err
	}
	if u == nil || u.Status != 1 {
		return nil, errorx.New(404, "用户不存在")
	}

	// 3. 正式提交统计
	submitCount, acceptCount, err := l.svcCtx.OjRepo.CountUserFormalStats(l.ctx, u.Id)
	if err != nil {
		return nil, err
	}

	created := ""
	if !u.CreatedAt.IsZero() {
		created = u.CreatedAt.Format("2006-01-02 15:04:05")
	}
	nick := u.Nickname
	if nick == "" {
		nick = "用户"
	}
	return &types.PortalUserPublicResp{
		Id:          idconvert.FormatID(u.Id),
		Nickname:    nick,
		Avatar:      u.Avatar,
		CreatedAt:   created,
		SubmitCount: strconv.FormatInt(submitCount, 10),
		AcceptCount: strconv.FormatInt(acceptCount, 10),
	}, nil
}
