package similarity

import "testing"

func TestGreedyStringTilingKeepsExactMinMatchLength(t *testing.T) {
	// 恰好 8 个连续相同 token：minMatchLength=8 时应保留，而不是因 >8 被丢掉
	left := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	right := []int{99, 1, 2, 3, 4, 5, 6, 7, 8, 88}
	matches, tiles := GreedyStringTilingTiles(left, right, 8)
	if matches != 8 {
		t.Fatalf("matches=%d want 8; tiles=%v", matches, tiles)
	}
	score := SimilarityScorePrecise(matches, left, right)
	if score <= 0 {
		t.Fatalf("score=%v want > 0", score)
	}
}

func TestGreedyStringTilingDropsBelowMinMatchLength(t *testing.T) {
	left := []int{1, 2, 3, 4, 5, 6, 7}
	right := []int{1, 2, 3, 4, 5, 6, 7}
	matches, _ := GreedyStringTilingTiles(left, right, 8)
	if matches != 0 {
		t.Fatalf("matches=%d want 0 for run shorter than minMatchLength", matches)
	}
}
