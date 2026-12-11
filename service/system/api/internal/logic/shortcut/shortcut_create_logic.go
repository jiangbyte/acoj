// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package shortcut

import (
	"context"
	"strings"

	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"

	"github.com/jiangbyte/light-gozero/common/authctx"
	"github.com/jiangbyte/light-gozero/common/convert"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/idconvert"
	"github.com/jiangbyte/light-gozero/common/operlog"
	shortcutmodel "github.com/jiangbyte/light-gozero/service/system/api/internal/model/shortcut"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"
)

type ShortcutCreateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewShortcutCreateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ShortcutCreateLogic {
	return &ShortcutCreateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// ShortcutCreate 为当前用户绑定菜单资源为快捷入口。
func (l *ShortcutCreateLogic) ShortcutCreate(req *types.ShortcutCreateReq) (resp *types.IdResp, err error) {
	// 1. 登录与入参
	uid, _ := idconvert.ParseID(authctx.UserId(l.ctx))
	if uid == 0 {
		return nil, errorx.New(401, "未登录或登录已失效")
	}
	resourceId, _ := idconvert.ParseID(strings.TrimSpace(req.ResourceId))
	if resourceId == 0 {
		return nil, errorx.New(400, "请选择菜单资源")
	}
	sort, err := convert.ParseSort(req.Sort, 0)
	if err != nil {
		return nil, err
	}
	op := uid

	// 2. 资源必须是启用中的菜单，且属于当前用户资源树
	res, err := l.svcCtx.Repo.Resource.FindById(l.ctx, resourceId)
	if err != nil {
		return nil, errorx.New(400, "资源不存在")
	}
	if res.Type != "menu" {
		return nil, errorx.New(400, "只能选择菜单类型资源")
	}
	if res.Status != 1 {
		return nil, errorx.New(400, "资源已停用")
	}
	owned, err := l.svcCtx.Repo.Resource.ListByUser(l.ctx, uid)
	if err != nil {
		return nil, err
	}
	ok := false
	for i := range owned {
		if owned[i].Id == resourceId {
			ok = true
			break
		}
	}
	if !ok {
		return nil, errorx.New(403, "无权添加该菜单快捷入口")
	}

	// 3. 上限与去重
	n, err := l.svcCtx.Repo.Shortcut.CountByUser(l.ctx, uid)
	if err != nil {
		return nil, err
	}
	if n >= shortcutmodel.MaxPerUser {
		return nil, errorx.New(400, "快捷入口已达上限")
	}
	if _, err := l.svcCtx.Repo.Shortcut.FindByUserAndResource(l.ctx, uid, resourceId); err == nil {
		return nil, errorx.New(400, "该菜单已添加")
	} else if err != gorm.ErrRecordNotFound {
		return nil, err
	}

	// 4. 只落 resource_id；主键由数据库自增填充
	row := &shortcutmodel.SysUserShortcut{
		UserId: uid, ResourceId: resourceId, Sort: sort, CreatedBy: op, UpdatedBy: op,
	}
	if err := l.svcCtx.Repo.Shortcut.Create(l.ctx, row); err != nil {
		return nil, err
	}
	operlog.SetSummary(l.ctx, "添加快捷入口「"+res.Name+"」")
	return &types.IdResp{Id: idconvert.FormatID(row.Id)}, nil
}
