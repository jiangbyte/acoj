package gmhash

import (
	"encoding/hex"

	"github.com/tjfoc/gmsm/sm3"
)

// SM3Hex 对数据做 SM3 摘要并返回小写十六进制。
func SM3Hex(data []byte) string {
	sum := sm3.Sm3Sum(data)
	return hex.EncodeToString(sum)
}

// SM3HexString 对字符串做 SM3 摘要。
func SM3HexString(s string) string {
	return SM3Hex([]byte(s))
}
