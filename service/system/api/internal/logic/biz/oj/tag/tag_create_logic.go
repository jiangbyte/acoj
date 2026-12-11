// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package tag

import (
	"context"
	"strings"

	"github.com/jiangbyte/acoj/common/audit"
	ojmodel "github.com/jiangbyte/acoj/common/biz/oj"
	"github.com/jiangbyte/acoj/common/convert"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/reqctx"
	"github.com/jiangbyte/acoj/service/system/api/internal/perm"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
	"github.com/jiangbyte/acoj/service/system/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type TagCreateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewTagCreateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *TagCreateLogic {
	return &TagCreateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

/**
 * 创建题目标签。
 */
func (l *TagCreateLogic) TagCreate(req *types.OjTagCreateReq) (resp *types.IdResp, err error) {
	// 1. 权限与名称校验
	if err := l.svcCtx.RbacGuard.Require(l.ctx, reqctx.UserId(l.ctx), perm.OjTagCreate); err != nil {
		return nil, err
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, errorx.New(400, "标签名称不能为空")
	}
	if exist, err := l.svcCtx.OjRepo.FindTagByName(l.ctx, name); err != nil {
		return nil, err
	} else if exist != nil {
		return nil, errorx.New(400, "标签名称已存在")
	}

	// 2. 落库
	row := &ojmodel.OjTag{Name: name}
	if err := l.svcCtx.OjRepo.CreateTag(l.ctx, row); err != nil {
		return nil, err
	}
	audit.SetSummary(l.ctx, "创建标签「"+name+"」")
	return &types.IdResp{Id: convert.FormatID(row.Id)}, nil
}
