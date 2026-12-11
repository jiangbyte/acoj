// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package tag

import (
	"context"

	"github.com/jiangbyte/acoj/common/convert"
	"github.com/jiangbyte/acoj/service/portal/api/internal/svc"
	"github.com/jiangbyte/acoj/service/portal/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type PortalTagListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPortalTagListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PortalTagListLogic {
	return &PortalTagListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

/**
 * 门户标签下拉：全量返回供筛选条使用。
 */
func (l *PortalTagListLogic) PortalTagList() (resp *types.OjTagListResp, err error) {
	rows, err := l.svcCtx.OjRepo.ListTags(l.ctx)
	if err != nil {
		return nil, err
	}
	items := make([]types.OjTagItem, 0, len(rows))
	for _, r := range rows {
		items = append(items, types.OjTagItem{
			Id:   convert.FormatID(r.Id),
			Name: r.Name,
		})
	}
	return &types.OjTagListResp{Items: items}, nil
}
