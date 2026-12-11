// Code scaffolded by goctl. Safe to edit.
package category

import (
	"context"
	"fmt"
	"strings"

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

type CategoryDeleteLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCategoryDeleteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CategoryDeleteLogic {
	return &CategoryDeleteLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

/**
 * 批量删除分类：有题目引用的一律不可删；全部被拒时返回错误。
 */
func (l *CategoryDeleteLogic) CategoryDelete(req *types.IdsReq) error {
	// 1. 权限与入参
	if err := l.svcCtx.RbacGuard.Require(l.ctx, reqctx.UserId(l.ctx), perm.OjCategoryDelete); err != nil {
		return err
	}
	rawIDs, err := paging.CapRequestIDs(req.Ids)
	if err != nil {
		return err
	}
	if len(rawIDs) == 0 {
		return errorx.New(400, "请选择分类")
	}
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
		return errorx.New(400, "分类 ID 无效")
	}

	// 2. 批量查引用数与名称，筛出可删集合
	refs, err := l.svcCtx.OjRepo.CountProblemsByCategoryIds(l.ctx, ids)
	if err != nil {
		return err
	}
	names, err := l.svcCtx.OjRepo.MapCategoryNamesByIds(l.ctx, ids)
	if err != nil {
		return err
	}
	deletable := make([]uint64, 0, len(ids))
	blocked := make([]string, 0)
	for _, id := range ids {
		if refs[id] > 0 {
			name := names[id]
			if name == "" {
				name = convert.FormatID(id)
			}
			blocked = append(blocked, fmt.Sprintf("%s(%d题)", name, refs[id]))
			continue
		}
		if _, ok := names[id]; !ok {
			continue
		}
		deletable = append(deletable, id)
	}
	if len(deletable) == 0 {
		if len(blocked) > 0 {
			return errorx.New(400, "所选分类均有题目引用，无法删除："+strings.Join(blocked, "、"))
		}
		return errorx.New(404, "分类不存在")
	}

	// 3. 仅删无引用的；有引用的跳过并写入操作摘要
	if err := l.svcCtx.OjRepo.DeleteCategories(l.ctx, deletable); err != nil {
		return err
	}
	summary := fmt.Sprintf("删除分类 %d 个", len(deletable))
	if len(blocked) > 0 {
		summary += "；跳过有引用：" + strings.Join(blocked, "、")
	}
	audit.SetSummary(l.ctx, summary)
	return nil
}
