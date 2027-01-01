package session

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"

	auditkit "github.com/jiangbyte/acoj/common/audit"
	"github.com/jiangbyte/acoj/common/convert"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/reqctx"
	"github.com/jiangbyte/acoj/service/portal/api/internal/model/audit"
	"github.com/jiangbyte/acoj/service/portal/api/internal/svc"
)

type LogoutLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewLogoutLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LogoutLogic {
	return &LogoutLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

// Logout 注销当前 portal token，并写入登录审计（对齐 system）。
func (l *LogoutLogic) Logout() error {
	// 1. 校验会话并删除 token
	s, ok := reqctx.SessionFrom(l.ctx)
	if !ok {
		return errorx.New(401, "未登录或登录已失效")
	}
	if err := l.svcCtx.SessionStore.Delete(l.ctx, s.Token, s.UserId); err != nil {
		return err
	}
	// 2. 写入登录/登出审计
	l.writeLogoutLog(s.UserId, s.Username)
	auditkit.SetSummary(l.ctx, "注销登录")
	return nil
}

func (l *LogoutLogic) writeLogoutLog(userId, username string) {
	if !auditkit.LoginEnabled(l.ctx, l.svcCtx.AppConfig) {
		return
	}
	uid, _ := convert.ParseID(userId)
	row := &audit.LoginLog{
		UserId: uid, Username: username,
		Ip: reqctx.ClientIP(l.ctx), UserAgent: reqctx.UserAgent(l.ctx),
		Result: "logout", Message: "退出登录",
	}
	if err := l.svcCtx.Audit.CreateLoginLog(l.ctx, row); err != nil {
		l.Errorf("write logout log: %v", err)
	}
}
