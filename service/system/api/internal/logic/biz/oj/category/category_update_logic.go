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
	"github.com/jiangbyte/acoj/common/operlog"
	"github.com/jiangbyte/acoj/common/perm"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
	"github.com/jiangbyte/acoj/service/system/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type CategoryUpdateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCategoryUpdateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CategoryUpdateLogic {
	return &CategoryUpdateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

/**
 * 更新题目分类。
 */
func (l *CategoryUpdateLogic) CategoryUpdate(req *types.CategoryUpdateReq) error {
	// 1. 权限与定位
	if err := l.svcCtx.RbacGuard.Require(l.ctx, authctx.UserId(l.ctx), perm.OjCategoryUpdate); err != nil {
		return err
	}
	id, err := idconvert.ParseID(req.Id)
	if err != nil || id == 0 {
		return errorx.New(400, "分类 ID 无效")
	}
	row, err := l.svcCtx.OjRepo.FindCategoryById(l.ctx, id)
	if err != nil {
		return err
	}
	if row == nil {
		return errorx.New(404, "分类不存在")
	}

	// 2. 按可选字段更新；改名时检查重名
	if v := strings.TrimSpace(req.Name); v != "" && v != row.Name {
		if exist, err := l.svcCtx.OjRepo.FindCategoryByName(l.ctx, v); err != nil {
			return err
		} else if exist != nil && exist.Id != id {
			return errorx.New(400, "分类名称已存在")
		}
		row.Name = v
	}
	if strings.TrimSpace(req.Sort) != "" {
		if v, err := convert.Int64FromStringDef(req.Sort, row.Sort); err == nil {
			row.Sort = v
		}
	}
	if err := l.svcCtx.OjRepo.SaveCategory(l.ctx, row); err != nil {
		return err
	}
	operlog.SetSummary(l.ctx, "更新分类「"+row.Name+"」")
	return nil
}
