package contest

import (
	"context"
	"fmt"

	"github.com/jiangbyte/acoj/common/audit"
	"github.com/jiangbyte/acoj/common/convert"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/paging"
	"github.com/jiangbyte/acoj/common/reqctx"
	"github.com/jiangbyte/acoj/service/system/api/internal/perm"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
	"github.com/jiangbyte/acoj/service/system/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ContestDeleteLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewContestDeleteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ContestDeleteLogic {
	return &ContestDeleteLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

/**
 * 批量删除竞赛：级联组题/报名，提交仅解开竞赛关联。
 */
func (l *ContestDeleteLogic) ContestDelete(req *types.IdsReq) error {
	// 1. 权限与批量 ID 上限
	if err := l.svcCtx.RbacGuard.Require(l.ctx, reqctx.UserId(l.ctx), perm.OjContestDelete); err != nil {
		return err
	}
	rawIDs, err := paging.CapRequestIDs(req.Ids)
	if err != nil {
		return err
	}
	if len(rawIDs) == 0 {
		return errorx.New(400, "请选择竞赛")
	}

	// 2. 解析并去重；非法 ID 跳过
	ids := make([]uint64, 0, len(rawIDs))
	for _, sid := range rawIDs {
		id, e := convert.ParseID(sid)
		if e != nil || id == 0 {
			continue
		}
		ids = append(ids, id)
	}
	ids = paging.UniqueUint64s(ids)
	if len(ids) == 0 {
		return errorx.New(400, "竞赛 ID 无效")
	}

	// 3. 确认存在项，避免空删误报成功
	rows, err := l.svcCtx.OjRepo.ListContestsByIds(l.ctx, ids)
	if err != nil {
		return err
	}
	if len(rows) == 0 {
		return errorx.New(404, "竞赛不存在")
	}
	existIDs := make([]uint64, 0, len(rows))
	for i := range rows {
		existIDs = append(existIDs, rows[i].Id)
	}

	// 4. 短事务级联删除
	if err := l.svcCtx.OjRepo.DeleteContests(l.ctx, existIDs); err != nil {
		return err
	}
	audit.SetSummary(l.ctx, fmt.Sprintf("删除竞赛 %d 个", len(existIDs)))
	return nil
}
