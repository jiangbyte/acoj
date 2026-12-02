package audit

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/jiangbyte/light-gozero/common/gmhash"
)

func loginCanonical(row *LoginLog) string {
	return strings.Join([]string{
		strconv.FormatUint(row.UserId, 10),
		row.Username,
		row.Ip,
		row.UserAgent,
		row.Result,
		row.Message,
		row.PrevHash,
	}, "|")
}

func operCanonical(row *OperLog) string {
	return strings.Join([]string{
		strconv.FormatUint(row.UserId, 10),
		row.Username,
		row.Module,
		row.Action,
		row.Method,
		row.Path,
		row.ReqBody,
		row.Ip,
		strconv.FormatInt(row.LatencyMs, 10),
		row.Result,
		row.Message,
		row.PrevHash,
	}, "|")
}

func sealLogin(row *LoginLog) {
	row.RowHash = gmhash.SM3HexString(loginCanonical(row))
}

func sealOper(row *OperLog) {
	row.RowHash = gmhash.SM3HexString(operCanonical(row))
}

func verifyLoginRow(row *LoginLog) bool {
	return row.RowHash != "" && row.RowHash == gmhash.SM3HexString(loginCanonical(row))
}

func verifyOperRow(row *OperLog) bool {
	return row.RowHash != "" && row.RowHash == gmhash.SM3HexString(operCanonical(row))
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
