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
