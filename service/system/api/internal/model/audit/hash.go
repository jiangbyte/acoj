package audit

import (
	"fmt"
	"strings"

	"github.com/jiangbyte/light-gozero/common/auditchain"
)

func sealLogin(row *LoginLog) {
	row.HashVersion = auditchain.HashVersionLengthPrefixed
	row.RowHash = auditchain.LoginRowHashV2(row.UserId, row.Username, row.Ip, row.UserAgent, row.Result, row.Message, row.PrevHash)
}

func sealOper(row *OperLog) {
	row.HashVersion = auditchain.HashVersionLengthPrefixed
	row.RowHash = auditchain.OperRowHashV2(
		row.UserId, row.Username, row.Module, row.Action, row.Method, row.Path, row.ReqBody,
		row.Ip, row.LatencyMs, row.Result, row.Message, row.PrevHash,
	)
}

func verifyLoginRow(row *LoginLog) bool {
	if row.HashVersion >= auditchain.HashVersionLengthPrefixed {
		return row.RowHash != "" && row.RowHash == auditchain.LoginRowHashV2(
			row.UserId, row.Username, row.Ip, row.UserAgent, row.Result, row.Message, row.PrevHash,
		)
	}
	return row.RowHash != "" && row.RowHash == auditchain.LoginRowHash(
		row.UserId, row.Username, row.Ip, row.UserAgent, row.Result, row.Message, row.PrevHash,
	)
}

func verifyOperRow(row *OperLog) bool {
	if row.HashVersion >= auditchain.HashVersionLengthPrefixed {
		return row.RowHash != "" && row.RowHash == auditchain.OperRowHashV2(
			row.UserId, row.Username, row.Module, row.Action, row.Method, row.Path, row.ReqBody,
			row.Ip, row.LatencyMs, row.Result, row.Message, row.PrevHash,
		)
	}
	return row.RowHash != "" && row.RowHash == auditchain.OperRowHash(
		row.UserId, row.Username, row.Module, row.Action, row.Method, row.Path, row.ReqBody,
		row.Ip, row.LatencyMs, row.Result, row.Message, row.PrevHash,
	)
}

// IntegrityResult 审计链巡检结果。
type IntegrityResult struct {
	LoginOK      bool
	OperOK       bool
	LoginChecked int
	OperChecked  int
	Message      string
}

func formatIntegrityMsg(r IntegrityResult) string {
	parts := make([]string, 0, 2)
	if !r.LoginOK {
		parts = append(parts, "登录审计链异常")
	}
	if !r.OperOK {
		parts = append(parts, "操作审计链异常")
	}
	if len(parts) == 0 {
		return fmt.Sprintf("审计完整性正常（登录%d/操作%d）", r.LoginChecked, r.OperChecked)
	}
	return strings.Join(parts, "；")
}
