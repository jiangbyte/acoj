package password

import "testing"

func TestHistoryCount(t *testing.T) {
	if got := HistoryCount(0); got != 0 {
		t.Fatalf("0 should disable history, got %d", got)
	}
	if got := HistoryCount(-1); got != 5 {
		t.Fatalf("negative should fall back, got %d", got)
	}
	if got := HistoryCount(3); got != 3 {
		t.Fatalf("got %d", got)
	}
}
