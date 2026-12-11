package contest

import (
	"context"

	"github.com/jiangbyte/acoj/common/audit"
	ojmodel "github.com/jiangbyte/acoj/common/biz/oj"
	"github.com/jiangbyte/acoj/common/convert"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/reqctx"
	"github.com/jiangbyte/acoj/service/system/api/internal/perm"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
	"github.com/jiangbyte/acoj/service/system/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ContestEndLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewContestEndLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ContestEndLogic {
	return &ContestEndLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

/**
 * 提前结束竞赛并解封榜。
 */
func (l *ContestEndLogic) ContestEnd(req *types.OjContestIdReq) error {
	// 1. 权限与加载
	if err := l.svcCtx.RbacGuard.Require(l.ctx, reqctx.UserId(l.ctx), perm.OjContestEnd); err != nil {
		return err
	}
	id, err := convert.ParseID(req.Id)
	if err != nil || id == 0 {
		return errorx.New(400, "竞赛 ID 无效")
	}
	row, err := l.svcCtx.OjRepo.FindContestById(l.ctx, id)
	if err != nil || row == nil {
		return errorx.New(404, "竞赛不存在")
	}
	if row.Status != ojmodel.ContestStatusPublished {
		return errorx.New(400, "仅已发布竞赛可结束")
	}

	// 2. 标记结束
	uid, _ := convert.ParseID(reqctx.UserId(l.ctx))
	row.Status = ojmodel.ContestStatusEnded
	row.UpdatedBy = uid
	if err := l.svcCtx.OjRepo.SaveContest(l.ctx, row); err != nil {
		return err
	}
	audit.SetSummary(l.ctx, "结束竞赛「"+row.Title+"」")
	return nil
}
