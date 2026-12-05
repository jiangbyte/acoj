package oper

import (
	"context"

	auditlogic "github.com/jiangbyte/light-gozero/service/system/api/internal/logic/audit"

	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jiangbyte/light-gozero/common/authctx"
	"github.com/jiangbyte/light-gozero/common/convert"
	"github.com/jiangbyte/light-gozero/common/idconvert"
	"github.com/jiangbyte/light-gozero/common/perm"
	"github.com/jiangbyte/light-gozero/common/reauth"
	"github.com/jiangbyte/light-gozero/common/reqmeta"
	auditmodel "github.com/jiangbyte/light-gozero/service/system/api/internal/model/audit"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"
)

type AuditOperExportLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAuditOperExportLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AuditOperExportLogic {
	return &AuditOperExportLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

// AuditOperExport 导出操作审计 CSV（限时间窗与行数，不提供删改）。
func (l *AuditOperExportLogic) AuditOperExport(req *types.AuditOperExportReq) (filename string, data []byte, err error) {
	// 1. 权限、二次确认与时间窗
	if err := l.svcCtx.RbacGuard.Require(l.ctx, authctx.UserId(l.ctx), perm.SystemAuditOperExport); err != nil {
		return "", nil, err
	}
	if err := reauth.Require(l.ctx, l.svcCtx.ReauthStore, reqmeta.ReauthTicket(l.ctx)); err != nil {
		return "", nil, err
	}
	from, to, err := auditlogic.ParseExportRange(req.CreatedFrom, req.CreatedTo)
	if err != nil {
		return "", nil, err
	}
	// 2. 查询并组装 CSV
	list, err := l.svcCtx.Repo.Audit.ListOperLogsForExport(
		l.ctx, req.Username, req.Module, req.Result, from, to, auditmodel.MaxExportRows,
	)
	if err != nil {
		return "", nil, err
	}
	rows := make([][]string, 0, len(list))
	for _, row := range list {
		rows = append(rows, []string{
			idconvert.FormatID(row.Id),
			idconvert.FormatID(row.UserId),
			row.Username,
			row.Module,
			row.Action,
			row.Method,
			row.Path,
			row.ReqBody,
			row.Ip,
			convert.Int64ToString(row.LatencyMs),
			row.Result,
			row.Message,
			convert.TimeToString(row.CreatedAt),
		})
	}
	data, err = auditlogic.WriteCSV([]string{
		"id", "user_id", "username", "module", "action", "method", "path", "req_body",
		"ip", "latency_ms", "result", "message", "created_at",
	}, rows)
	if err != nil {
		return "", nil, err
	}
	// GET 导出不经 OperLog 中间件写库，此处显式记一条审计
	sess, _ := authctx.SessionFrom(l.ctx)
	uid, _ := idconvert.ParseID(sess.UserId)
	_ = l.svcCtx.Repo.Audit.CreateOperLog(l.ctx, &auditmodel.OperLog{
		UserId: uid, Username: sess.Username, Module: "audit", Action: "oper_export",
		Method: "GET", Path: "/api/v1/audit/oper_export", Ip: reqmeta.ClientIP(l.ctx),
		Result: "success", Message: "导出操作日志 " + convert.Int64ToString(int64(len(list))) + " 条",
	})
	return "oper_audit.csv", data, nil
}
