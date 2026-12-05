package file

import (
	"context"

	"github.com/jiangbyte/acoj/common/authctx"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/idconvert"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
)

// AssertCanAccessSysFile 管理端 sys_file：属主可访问，否则须具备全局数据范围。
func AssertCanAccessSysFile(ctx context.Context, svcCtx *svc.ServiceContext, createdBy uint64) error {
	uid := authctx.UserId(ctx)
	opID, err := idconvert.ParseID(uid)
	if err != nil || opID == 0 {
		return errorx.New(401, "未登录")
	}
	if createdBy != 0 && opID == createdBy {
		return nil
	}
	scope, err := svcCtx.RbacGuard.ResolveDataScope(ctx, uid)
	if err != nil {
		return err
	}
	if scope != nil && scope.All {
		return nil
	}
	return errorx.New(403, "无权限访问该文件")
}

// AssertCanAccessOwnedFile 兼容旧名，等同 AssertCanAccessSysFile。
func AssertCanAccessOwnedFile(ctx context.Context, svcCtx *svc.ServiceContext, createdBy uint64) error {
	return AssertCanAccessSysFile(ctx, svcCtx, createdBy)
}
