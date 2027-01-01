package similarity

import "math"

// MatchTile 表示匹配的区块
type MatchTile struct {
	Start1 int `json:"start1"`
	Start2 int `json:"start2"`
	Length int `json:"length"`
}

// SimilarityScorePrecise 与线上 workspace.calculateSimilarityScorePrecise 同一公式：
// round(2 * matches / (len1 + len2), 4)；matches 为 0 时返回 0。
func SimilarityScorePrecise(matches int, token1, token2 []int) float64 {
	if matches == 0 {
		return 0.0
	}
	totalSize := float64(len(token1) + len(token2))
	if totalSize == 0 {
		return 0.0
	}
	similarity := (float64(matches) * 2) / totalSize
	return math.Round(similarity*10000) / 10000
}

func tokensEqual(token1, token2 []int) bool {
	if len(token1) == 0 || len(token1) != len(token2) {
		return false
	}
	for i := range token1 {
		if token1[i] != token2[i] {
			return false
		}
	}
	return true
}

func identicalTiles(n int) []MatchTile {
	if n <= 0 {
		return nil
	}
	return []MatchTile{{Start1: 0, Start2: 0, Length: n}}
}

// GreedyStringTiling 贪婪字符串匹配算法，返回匹配 token 数
func GreedyStringTiling(token1, token2 []int, minMatchLength int) int {
	total, _ := GreedyStringTilingTiles(token1, token2, minMatchLength)
	return total
}

// GreedyStringTilingTiles 返回匹配 token 数和匹配块。
// minMatchLength 为最小保留长度：保留 length >= minMatchLength 的 tile（与“最小匹配长度”语义一致）。
func GreedyStringTilingTiles(token1, token2 []int, minMatchLength int) (int, []MatchTile) {
	if len(token1) == 0 || len(token2) == 0 {
		return 0, nil
	}
	// 非空且完全相同的序列直接记满分，避免短代码被 minMatchLength 门槛打成 0。
	if tokensEqual(token1, token2) {
		return len(token1), identicalTiles(len(token1))
	}
	if minMatchLength < 1 {
		minMatchLength = 1
	}
	matched1 := make([]bool, len(token1))
	matched2 := make([]bool, len(token2))
	var tiles []MatchTile
	for {
		// 1. 本轮从 minMatchLength-1 起搜，使恰好等于阈值的公共串也能入选
		maxMatch := minMatchLength - 1
		var maxTiles []MatchTile
		findMaxMatches(token1, token2, matched1, matched2, minMatchLength, &maxMatch, &maxTiles)
		if maxMatch < minMatchLength {
			break
		}
		// 2. 标记本轮最长 tiles，避免后续轮次重叠使用
		for _, tile := range maxTiles {
			for k := 0; k < tile.Length; k++ {
				matched1[tile.Start1+k] = true
				matched2[tile.Start2+k] = true
			}
			tiles = append(tiles, tile)
		}
	}
	totalMatches := 0
	for _, tile := range tiles {
		totalMatches += tile.Length
	}

	return totalMatches, tiles
}

func findMaxMatches(token1, token2 []int, matched1, matched2 []bool,
	minMatchLength int, maxMatch *int, maxTiles *[]MatchTile) {

	n1, n2 := len(token1), len(token2)
	availableStarts1 := getAvailableStarts(matched1, n1)
	availableStarts2 := getAvailableStarts(matched2, n2)

	for _, i := range availableStarts1 {
		if matched1[i] {
			continue
		}
		if n1-i <= *maxMatch {
			continue
		}

		for _, j := range availableStarts2 {
			if matched2[j] {
				continue
			}
			if n2-j <= *maxMatch {
				continue
			}
			if !quickCheck(token1, token2, i, j, *maxMatch) {
				continue
			}

			k := computeMatchLength(token1, token2, matched1, matched2, i, j, n1, n2)

			if k > *maxMatch {
				*maxMatch = k
				*maxTiles = (*maxTiles)[:0]
				*maxTiles = append(*maxTiles, MatchTile{i, j, k})
			} else if k == *maxMatch && k >= minMatchLength {
				*maxTiles = append(*maxTiles, MatchTile{i, j, k})
			}
		}
	}
}

func getAvailableStarts(matched []bool, length int) []int {
	var starts []int
	for i := 0; i < length; i++ {
		if !matched[i] {
			starts = append(starts, i)
		}
	}
	return starts
}

func quickCheck(token1, token2 []int, i, j, n int) bool {
	if i+n > len(token1) || j+n > len(token2) {
		return false
	}
	for k := 0; k < n; k++ {
		if token1[i+k] != token2[j+k] {
			return false
		}
	}
	return true
}

func computeMatchLength(token1, token2 []int, matched1, matched2 []bool,
	i, j, n1, n2 int) int {

	k := 0
	for i+k < n1 && j+k < n2 {
		if matched1[i+k] || matched2[j+k] {
			break
		}
		if token1[i+k] != token2[j+k] {
			break
		}
		k++
	}
	return k
}
