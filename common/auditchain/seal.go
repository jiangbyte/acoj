package auditchain

import (
	"strconv"
	"strings"

	"github.com/jiangbyte/light-gozero/common/gmhash"
)

// LoginRowHash 计算登录审计行 SM3 哈希（含 prev 链）。
func LoginRowHash(userID uint64, username, ip, userAgent, result, message, prevHash string) string {
	return gmhash.SM3HexString(strings.Join([]string{
		strconv.FormatUint(userID, 10),
		username,
		ip,
		userAgent,
		result,
		message,
		prevHash,
	}, "|"))
}

// OperRowHash 计算操作审计行 SM3 哈希（含 prev 链）。
func OperRowHash(userID uint64, username, module, action, method, path, reqBody, ip string, latencyMs int64, result, message, prevHash string) string {
	return gmhash.SM3HexString(strings.Join([]string{
		strconv.FormatUint(userID, 10),
		username,
		module,
		action,
		method,
		path,
		reqBody,
		ip,
		strconv.FormatInt(latencyMs, 10),
		result,
		message,
		prevHash,
	}, "|"))
}
