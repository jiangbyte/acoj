package dicttype

import (
	"context"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/logic/dict"

	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jiangbyte/light-gozero/common/convert"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/reqctx"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/perm"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"
)

type DictTypeDetailLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDictTypeDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DictTypeDetailLogic {
	return &DictTypeDetailLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *DictTypeDetailLogic) DictTypeDetail(req *types.DictTypeDetailReq) (resp *types.DictInfo, err error) {
	if err := l.svcCtx.RbacGuard.Require(l.ctx, reqctx.UserId(l.ctx), perm.SystemDictDetail); err != nil {
		return nil, err
	}
	id, _ := convert.ParseID(req.Id)
	if id == 0 {
		return nil, errorx.New(400, "缺少 id")
	}
	row, err := l.svcCtx.Repo.Dict.FindById(l.ctx, id)
	if err != nil {
		return nil, errorx.New(404, "字典类型不存在")
	}
	if row.ParentId != 0 {
		return nil, errorx.New(400, "目标不是字典类型")
	}
	return dict.ToDictInfo(row), nil
}
