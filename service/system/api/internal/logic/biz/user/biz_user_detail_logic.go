package user

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jiangbyte/light-gozero/common/authctx"
	"github.com/jiangbyte/light-gozero/common/convert"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/idconvert"
	"github.com/jiangbyte/light-gozero/common/perm"
	bizusermodel "github.com/jiangbyte/light-gozero/service/system/api/internal/model/biz_user"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"
)

type BizUserDetailLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewBizUserDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *BizUserDetailLogic {
	return &BizUserDetailLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *BizUserDetailLogic) BizUserDetail(req *types.BizUserDetailReq) (resp *types.BizUserItem, err error) {
	// 门户用户无租户字段：按权限码全局运维（非组织 data_scope）。
	uid := authctx.UserId(l.ctx)
	if err := l.svcCtx.RbacGuard.Require(l.ctx, uid, perm.BizUserDetail); err != nil {
		return nil, err
	}
	id, _ := idconvert.ParseID(req.Id)
	if id == 0 {
		return nil, errorx.New(400, "缺少 id")
	}
	user, err := l.svcCtx.Repo.BizUser.FindById(l.ctx, id)
	if err != nil {
		return nil, errorx.New(404, "门户用户不存在")
	}
	return toBizUserItem(user), nil
}

func toBizUserItem(u *bizusermodel.BizUser) *types.BizUserItem {
	lockedUntil := ""
	if u.LockedUntil != nil {
		lockedUntil = convert.TimeToString(*u.LockedUntil)
	}
	return &types.BizUserItem{
		Id: idconvert.FormatID(u.Id), Username: u.Username, Nickname: u.Nickname,
		Status: convert.Int64ToString(u.Status), FailCount: convert.Int64ToString(u.FailCount),
		LockedUntil: lockedUntil,
		CreatedBy:   idconvert.FormatID(u.CreatedBy), UpdatedBy: idconvert.FormatID(u.UpdatedBy),
		CreatedAt: convert.TimeToString(u.CreatedAt), UpdatedAt: convert.TimeToString(u.UpdatedAt),
	}
}
