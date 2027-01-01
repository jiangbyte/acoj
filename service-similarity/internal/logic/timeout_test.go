package logic

import (
	"testing"
	"time"
)

func TestSimilarityTimeoutBounds(t *testing.T) {
	if got := similarityTimeout(0); got != 5*time.Minute {
		t.Fatalf("empty libs timeout = %v, want 5m", got)
	}
	if got := similarityTimeout(2); got != 5*time.Minute {
		t.Fatalf("small libs timeout = %v, want 5m", got)
	}

	got := similarityTimeout(200)
	want := 2*time.Minute + time.Duration(200*199/2)*50*time.Millisecond
	if got != want {
		t.Fatalf("200 libs timeout = %v, want %v", got, want)
	}
	if got > 30*time.Minute {
		t.Fatalf("200 libs timeout exceeded 30m cap: %v", got)
	}

	if got := similarityTimeout(10000); got != 30*time.Minute {
		t.Fatalf("huge libs timeout = %v, want 30m", got)
	}
}

func TestSimilarityTimeoutEnvOverride(t *testing.T) {
	t.Setenv("ACOJ_SIMILARITY_TIMEOUT_MS", "800")
	if got := similarityTimeout(2); got != 800*time.Millisecond {
		t.Fatalf("override timeout = %v, want 800ms", got)
	}
	if got := similarityTimeout(200); got != 800*time.Millisecond {
		t.Fatalf("override should ignore pair count, got %v", got)
	}
}

func TestDecideTimeoutAction(t *testing.T) {
	if got := decideTimeoutAction(true, false, 0); got != timeoutActionRetry {
		t.Fatalf("first timeout action = %v, want retry", got)
	}
	if got := decideTimeoutAction(true, false, 1); got != timeoutActionRetry {
		t.Fatalf("second timeout action = %v, want retry", got)
	}
	if got := decideTimeoutAction(true, false, 2); got != timeoutActionFail {
		t.Fatalf("exhausted timeout action = %v, want fail", got)
	}
	if got := decideTimeoutAction(true, true, 0); got != timeoutActionNone {
		t.Fatalf("successful timed-out task action = %v, want none", got)
	}
	if got := decideTimeoutAction(false, false, 0); got != timeoutActionNone {
		t.Fatalf("non-timeout action = %v, want none", got)
	}
}

func TestSimilarityRetryCount(t *testing.T) {
	if got := similarityRetryCount(nil); got != 0 {
		t.Fatalf("nil headers retry = %d, want 0", got)
	}
	headers := cloneHeadersWithRetry(nil, 2)
	if got := similarityRetryCount(headers); got != 2 {
		t.Fatalf("cloned headers retry = %d, want 2", got)
	}
}
