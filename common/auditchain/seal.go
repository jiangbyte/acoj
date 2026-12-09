package auditchain

import (
	"encoding/binary"
	"strconv"
	"strings"

	"github.com/jiangbyte/light-gozero/common/gmhash"
)

const HashVersionLengthPrefixed = 2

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

// LoginRowHashV2 使用长度前缀编码，消除字段分隔符歧义。
func LoginRowHashV2(userID uint64, username, ip, userAgent, result, message, prevHash string) string {
	return hashFields(
		strconv.FormatUint(userID, 10), username, ip, userAgent, result, message, prevHash,
	)
}

// OperRowHashV2 使用长度前缀编码，消除字段分隔符歧义。
func OperRowHashV2(userID uint64, username, module, action, method, path, reqBody, ip string, latencyMs int64, result, message, prevHash string) string {
	return hashFields(
		strconv.FormatUint(userID, 10), username, module, action, method, path, reqBody, ip,
		strconv.FormatInt(latencyMs, 10), result, message, prevHash,
	)
}

func hashFields(fields ...string) string {
	var b strings.Builder
	var size [8]byte
	for _, field := range fields {
		binary.BigEndian.PutUint64(size[:], uint64(len(field)))
		_, _ = b.Write(size[:])
		b.WriteString(field)
	}
	return gmhash.SM3HexString(b.String())
}
