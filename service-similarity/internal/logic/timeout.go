package logic

import (
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/streadway/amqp"
)

const (
	similarityMinTimeout        = 5 * time.Minute
	similarityMaxTimeout        = 30 * time.Minute
	similarityBaseDelay         = 2 * time.Minute
	similarityPairBudget        = 50 * time.Millisecond
	similarityRetryHeader       = "x-similarity-retry"
	similarityMaxTimeoutRetries = 2
)

type timeoutAction int

const (
	timeoutActionNone timeoutAction = iota
	timeoutActionRetry
	timeoutActionFail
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

func similarityRetryCount(headers amqp.Table) int {
	if headers == nil {
		return 0
	}
	raw, ok := headers[similarityRetryHeader]
	if !ok || raw == nil {
		return 0
	}
	switch value := raw.(type) {
	case int:
		return value
	case int8:
		return int(value)
	case int16:
		return int(value)
	case int32:
		return int(value)
	case int64:
		return int(value)
	case float32:
		return int(value)
	case float64:
		return int(value)
	case string:
		n, err := strconv.Atoi(value)
		if err != nil {
			return 0
		}
		return n
	default:
		return 0
	}
}

func decideTimeoutAction(timedOut, execOK bool, retryCount int) timeoutAction {
	if !timedOut || execOK {
		return timeoutActionNone
	}
	if retryCount < similarityMaxTimeoutRetries {
		return timeoutActionRetry
	}
	return timeoutActionFail
}

func cloneHeadersWithRetry(headers amqp.Table, retryCount int) amqp.Table {
	cloned := amqp.Table{}
	for key, value := range headers {
		cloned[key] = value
	}
	cloned[similarityRetryHeader] = int32(retryCount)
	return cloned
}
