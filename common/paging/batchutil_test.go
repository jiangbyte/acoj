package paging

import (
	"errors"
	"testing"
)

func TestSafeInBatchesAndMerges(t *testing.T) {
	items := make([]int, 2000)
	for i := range items {
		items[i] = i + 1
	}
	var got []int
	var sizes []int
	err := SafeIn(items, func(batch []int) error {
		sizes = append(sizes, len(batch))
		got = append(got, batch...)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(sizes) != 3 || sizes[0] != 999 || sizes[1] != 999 || sizes[2] != 2 {
		t.Fatalf("batch sizes = %v", sizes)
	}
	if len(got) != len(items) {
		t.Fatalf("merged %d rows, want %d", len(got), len(items))
	}
	for i := range items {
		if got[i] != items[i] {
			t.Fatalf("row %d = %d, want %d", i, got[i], items[i])
		}
	}
}

func TestSafeInEmptySkipsCallback(t *testing.T) {
	called := false
	if err := SafeIn([]uint64(nil), func([]uint64) error {
		called = true
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if called {
		t.Fatal("empty IN must not query")
	}
}

func TestSafeInStopsOnError(t *testing.T) {
	n := 0
	err := SafeIn([]int{1, 2, 3}, func(batch []int) error {
		n++
		return errors.New("boom")
	})
	if err == nil || n != 1 {
		t.Fatalf("err=%v calls=%d", err, n)
	}
}

func TestSafeInPartsUsesInSize(t *testing.T) {
	items := make([]uint64, 1000)
	parts := SafeInParts(items)
	if len(parts) != 2 || len(parts[0]) != InSize || len(parts[1]) != 1 {
		t.Fatalf("parts lens = %v %v", len(parts), func() []int {
			out := make([]int, len(parts))
			for i := range parts {
				out[i] = len(parts[i])
			}
			return out
		}())
	}
}
