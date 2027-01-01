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
	right := []int{1, 2, 3, 4, 5, 6, 9}
	matches, _ := GreedyStringTilingTiles(left, right, 8)
	if matches != 0 {
		t.Fatalf("matches=%d want 0 for run shorter than minMatchLength", matches)
	}
}

func TestIdenticalShortSequencesScoreOne(t *testing.T) {
	tokens := []int{1, 2, 3, 4, 5, 6, 7}
	matches, tiles := GreedyStringTilingTiles(tokens, tokens, 8)
	if matches != 7 {
		t.Fatalf("matches=%d want 7 for identical short sequences", matches)
	}
	if len(tiles) != 1 || tiles[0].Length != 7 {
		t.Fatalf("tiles=%v want one full-length tile", tiles)
	}
	score := SimilarityScorePrecise(matches, tokens, tokens)
	if score != 1 {
		t.Fatalf("score=%v want 1", score)
	}
}

func TestIdenticalSequencesKeepZeroToken(t *testing.T) {
	tokens := []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}
	matches, _ := GreedyStringTilingTiles(tokens, append([]int{}, tokens...), 8)
	if matches != len(tokens) {
		t.Fatalf("matches=%d want %d", matches, len(tokens))
	}
	score := SimilarityScorePrecise(matches, tokens, tokens)
	if score != 1 {
		t.Fatalf("score=%v want 1", score)
	}
}

func TestEmptySequencesScoreZero(t *testing.T) {
	matches, tiles := GreedyStringTilingTiles(nil, []int{1, 2, 3, 4, 5, 6, 7, 8}, 8)
	if matches != 0 || tiles != nil {
		t.Fatalf("matches=%d tiles=%v want empty result", matches, tiles)
	}
	if score := SimilarityScorePrecise(matches, nil, []int{1, 2}); score != 0 {
		t.Fatalf("score=%v want 0", score)
	}
}
