// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package tag

import (
	"context"
	"strings"

	"github.com/jiangbyte/acoj/common/audit"
	"github.com/jiangbyte/acoj/common/convert"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/reqctx"
	"github.com/jiangbyte/acoj/service/system/api/internal/perm"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
	"github.com/jiangbyte/acoj/service/system/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type TagUpdateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewTagUpdateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *TagUpdateLogic {
	return &TagUpdateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

/**
 * 更新标签名称。
 */
func (l *TagUpdateLogic) TagUpdate(req *types.OjTagUpdateReq) error {
	// 1. 权限与定位
	if err := l.svcCtx.RbacGuard.Require(l.ctx, reqctx.UserId(l.ctx), perm.OjTagUpdate); err != nil {
		return err
	}
	id, err := convert.ParseID(req.Id)
	if err != nil || id == 0 {
		return errorx.New(400, "标签 ID 无效")
	}
	row, err := l.svcCtx.OjRepo.FindTagById(l.ctx, id)
	if err != nil {
		return err
	}
	if row == nil {
		return errorx.New(404, "标签不存在")
	}

	// 2. 改名并检查重名
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return errorx.New(400, "标签名称不能为空")
	}
	if name != row.Name {
		if exist, err := l.svcCtx.OjRepo.FindTagByName(l.ctx, name); err != nil {
			return err
		} else if exist != nil && exist.Id != id {
			return errorx.New(400, "标签名称已存在")
		}
		row.Name = name
	}
	if err := l.svcCtx.OjRepo.SaveTag(l.ctx, row); err != nil {
		return err
	}
	audit.SetSummary(l.ctx, "更新标签「"+row.Name+"」")
	return nil
}
