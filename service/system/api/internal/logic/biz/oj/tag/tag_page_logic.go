// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package tag

import (
	"context"
	"github.com/jiangbyte/acoj/common/convert"
	"strconv"

	"github.com/jiangbyte/acoj/common/paging"
	"github.com/jiangbyte/acoj/common/reqctx"
	"github.com/jiangbyte/acoj/service/system/api/internal/perm"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
	"github.com/jiangbyte/acoj/service/system/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type TagPageLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewTagPageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *TagPageLogic {
	return &TagPageLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

/**
 * 标签分页（含引用题目数）。
 */
func (l *TagPageLogic) TagPage(req *types.OjTagPageReq) (resp *types.OjTagPageResp, err error) {
	if err := l.svcCtx.RbacGuard.Require(l.ctx, reqctx.UserId(l.ctx), perm.OjTagPage); err != nil {
		return nil, err
	}
	page, pageSize, err := paging.Resolve(req.Current, req.Size)
	if err != nil {
		return nil, err
	}
	rows, refCounts, total, err := l.svcCtx.OjRepo.PageTags(l.ctx, page, pageSize, req.Name)
	if err != nil {
		return nil, err
	}
	items := make([]types.OjTagInfo, 0, len(rows))
	for _, r := range rows {
		items = append(items, types.OjTagInfo{
			Id:        convert.FormatID(r.Id),
			Name:      r.Name,
			RefCount:  strconv.FormatInt(refCounts[r.Id], 10),
			CreatedAt: convert.TimeToString(r.CreatedAt),
		})
	}
	return &types.OjTagPageResp{
		Records: items, Current: int64(page), Size: int64(pageSize), Total: total, Pages: paging.Pages(total, pageSize),
	}, nil
}
