// Code scaffolded by goctl. Safe to edit.
package tag

import (
	"context"
	"fmt"
	"strings"

	"github.com/jiangbyte/acoj/common/authctx"
	"github.com/jiangbyte/acoj/common/batchutil"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/idconvert"
	"github.com/jiangbyte/acoj/common/operlog"
	"github.com/jiangbyte/acoj/common/perm"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
	"github.com/jiangbyte/acoj/service/system/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type TagDeleteLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewTagDeleteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *TagDeleteLogic {
	return &TagDeleteLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

/**
 * 批量删除标签：仍被题目引用的不可删（不解绑强删）。
 */
func (l *TagDeleteLogic) TagDelete(req *types.IdsReq) error {
	// 1. 权限与入参
	if err := l.svcCtx.RbacGuard.Require(l.ctx, authctx.UserId(l.ctx), perm.OjTagDelete); err != nil {
		return err
	}
	rawIDs, err := batchutil.CapRequestIDs(req.Ids)
	if err != nil {
		return err
	}
	if len(rawIDs) == 0 {
		return errorx.New(400, "请选择标签")
	}
	ids := make([]uint64, 0, len(rawIDs))
	for _, sid := range rawIDs {
		id, e := idconvert.ParseID(sid)
		if e != nil || id == 0 {
			continue
		}
		ids = append(ids, id)
	}
	ids = batchutil.UniqueUint64s(ids)
	if len(ids) == 0 {
		return errorx.New(400, "标签 ID 无效")
	}

	// 2. 批量查引用与名称
	refs, err := l.svcCtx.OjRepo.CountProblemTagsByTagIds(l.ctx, ids)
	if err != nil {
		return err
	}
	names, err := l.svcCtx.OjRepo.MapTagNamesByIds(l.ctx, ids)
	if err != nil {
		return err
	}
	deletable := make([]uint64, 0, len(ids))
	blocked := make([]string, 0)
	for _, id := range ids {
		if refs[id] > 0 {
			name := names[id]
			if name == "" {
				name = idconvert.FormatID(id)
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
			return errorx.New(400, "所选标签均有题目引用，无法删除："+strings.Join(blocked, "、"))
		}
		return errorx.New(404, "标签不存在")
	}

	// 3. 删除无引用标签
	if err := l.svcCtx.OjRepo.DeleteTags(l.ctx, deletable); err != nil {
		return err
	}
	summary := fmt.Sprintf("删除标签 %d 个", len(deletable))
	if len(blocked) > 0 {
		summary += "；跳过有引用：" + strings.Join(blocked, "、")
	}
	operlog.SetSummary(l.ctx, summary)
	return nil
}
