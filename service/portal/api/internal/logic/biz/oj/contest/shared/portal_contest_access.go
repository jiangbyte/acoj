package shared

import (
	"context"

	ojmodel "github.com/jiangbyte/acoj/common/biz/oj"
	"github.com/jiangbyte/acoj/common/convert"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/reqctx"
	"github.com/jiangbyte/acoj/service/portal/api/internal/svc"
)

/**
 * 是否已报名指定竞赛（业务态，与登录 token 中间件无关）。
 */
func ContestRegistered(ctx context.Context, svcCtx *svc.ServiceContext, contestId, userId uint64) (bool, error) {
	if contestId == 0 || userId == 0 {
		return false, nil
	}
	reg, err := svcCtx.OjRepo.FindContestRegistration(ctx, contestId, userId)
	if err != nil {
		return false, err
	}
	return reg != nil, nil
}

/**
 * 私有赛未报名视为不存在；公开赛放行。不改 token 中间件。
 */
func RequireContestVisible(ctx context.Context, svcCtx *svc.ServiceContext, c *ojmodel.OjContest) error {
	if c == nil {
		return errorx.New(404, "竞赛不存在")
	}
	if c.Visibility != ojmodel.ContestVisibilityPrivate {
		return nil
	}
	uid, _ := convert.ParseID(reqctx.UserId(ctx))
	ok, err := ContestRegistered(ctx, svcCtx, c.Id, uid)
	if err != nil {
		return err
	}
	if !ok {
		return errorx.New(404, "竞赛不存在")
	}
	return nil
}
