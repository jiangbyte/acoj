// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package category

import (
	"context"
	"github.com/jiangbyte/acoj/common/convert"
	"strings"

	"github.com/jiangbyte/acoj/common/authctx"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/idconvert"
	ojmodel "github.com/jiangbyte/acoj/common/oj"
	"github.com/jiangbyte/acoj/common/operlog"
	"github.com/jiangbyte/acoj/common/perm"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
	"github.com/jiangbyte/acoj/service/system/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type CategoryCreateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCategoryCreateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CategoryCreateLogic {
	return &CategoryCreateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

/**
 * 创建题目分类。
 */
func (l *CategoryCreateLogic) CategoryCreate(req *types.CategoryCreateReq) (resp *types.IdResp, err error) {
	// 1. 权限与名称校验
	if err := l.svcCtx.RbacGuard.Require(l.ctx, authctx.UserId(l.ctx), perm.OjCategoryCreate); err != nil {
		return nil, err
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, errorx.New(400, "分类名称不能为空")
	}
	if exist, err := l.svcCtx.OjRepo.FindCategoryByName(l.ctx, name); err != nil {
		return nil, err
	} else if exist != nil {
		return nil, errorx.New(400, "分类名称已存在")
	}
	sort, _ := convert.Int64FromStringDef(req.Sort, 0)

	// 2. 落库
	row := &ojmodel.Category{Name: name, Sort: sort}
	if err := l.svcCtx.OjRepo.CreateCategory(l.ctx, row); err != nil {
		return nil, err
	}
	operlog.SetSummary(l.ctx, "创建分类「"+name+"」")
	return &types.IdResp{Id: idconvert.FormatID(row.Id)}, nil
}
