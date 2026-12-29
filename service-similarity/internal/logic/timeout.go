package logic

import (
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	similarityMinTimeout = 5 * time.Minute
	similarityMaxTimeout = 30 * time.Minute
	similarityBaseDelay  = 2 * time.Minute
	similarityPairBudget = 50 * time.Millisecond
)

// similarityTimeout 按样本对数放宽查重超时：max(5m, min(30m, 2m + pairCount*50ms))。
// ACOJ_SIMILARITY_TIMEOUT_MS 仅用于本地闭环验证 deadline 重入队，未设置时走生产公式。
func similarityTimeout(libCount int) time.Duration {
	if raw := strings.TrimSpace(os.Getenv("ACOJ_SIMILARITY_TIMEOUT_MS")); raw != "" {
		if ms, err := strconv.Atoi(raw); err == nil && ms > 0 {
			return time.Duration(ms) * time.Millisecond
		}
	}
	if libCount < 2 {
		return similarityMinTimeout
	}
	pairCount := libCount * (libCount - 1) / 2
	timeout := similarityBaseDelay + time.Duration(pairCount)*similarityPairBudget
	if timeout < similarityMinTimeout {
		return similarityMinTimeout
	}
	if timeout > similarityMaxTimeout {
		return similarityMaxTimeout
	}
	return timeout
}
