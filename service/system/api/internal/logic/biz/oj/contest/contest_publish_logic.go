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

type ContestPublishLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewContestPublishLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ContestPublishLogic {
	return &ContestPublishLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

/**
 * 发布竞赛：需已组题。
 */
func (l *ContestPublishLogic) ContestPublish(req *types.OjContestIdReq) error {
	// 1. 权限与加载
	if err := l.svcCtx.RbacGuard.Require(l.ctx, reqctx.UserId(l.ctx), perm.OjContestPublish); err != nil {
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
	if row.Status == ojmodel.ContestStatusEnded {
		return errorx.New(400, "已结束竞赛不可再发布")
	}

	// 2. 至少一题
	probs, err := l.svcCtx.OjRepo.ListContestProblems(l.ctx, id)
	if err != nil {
		return err
	}
	if len(probs) == 0 {
		return errorx.New(400, "请先组题再发布")
	}

	// 3. 标记已发布
	uid, _ := convert.ParseID(reqctx.UserId(l.ctx))
	row.Status = ojmodel.ContestStatusPublished
	row.UpdatedBy = uid
	if err := l.svcCtx.OjRepo.SaveContest(l.ctx, row); err != nil {
		return err
	}
	audit.SetSummary(l.ctx, "发布竞赛「"+row.Title+"」")
	return nil
}
