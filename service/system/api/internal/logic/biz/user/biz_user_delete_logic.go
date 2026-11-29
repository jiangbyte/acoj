package user

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jiangbyte/light-gozero/common/authctx"
	"github.com/jiangbyte/light-gozero/common/batchutil"
	"github.com/jiangbyte/light-gozero/common/convert"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/operlog"
	"github.com/jiangbyte/light-gozero/common/perm"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/model"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"
)

type BizUserDeleteLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewBizUserDeleteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *BizUserDeleteLogic {
	return &BizUserDeleteLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *BizUserDeleteLogic) BizUserDelete(req *types.IdsReq) error {
	// 1. 权限与批量校验存在
	uid := authctx.UserId(l.ctx)
	if err := l.svcCtx.RbacGuard.Require(l.ctx, uid, perm.BizUserDelete); err != nil {
		return err
	}
	ids, err := batchutil.CapRequestIDs(req.Ids)
	if err != nil {
		return err
	}
	if len(ids) == 0 {
		return errorx.New(400, "缺少 ids")
	}
	users, err := l.svcCtx.Repo.BizUser.ListByIds(l.ctx, ids)
	if err != nil {
		return err
	}
	if len(users) != len(ids) {
		return errorx.New(404, "门户用户不存在")
	}
	// 2. 短事务：清密码历史后删用户
	if err := l.svcCtx.Repo.Transaction(l.ctx, func(tx *model.Repo) error {
		if err := tx.BizUser.DeletePasswordHistoryByUserIds(l.ctx, ids); err != nil {
			return err
		}
		return tx.BizUser.Delete(l.ctx, ids)
	}); err != nil {
		return err
	}
	operlog.SetSummary(l.ctx, "删除门户用户 "+convert.Int64ToString(int64(len(ids)))+" 个")
	return nil
}
