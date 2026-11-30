// 离线 GST 对照入口：直接调用线上同一 similarity 包，不经 MQ。
package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"service-similarity/internal/similarity"
)

func main() {
	// 1. 仅支持 score：pairs.csv + tokens.csv → 结果 csv
	if len(os.Args) != 5 || os.Args[1] != "score" {
		fatal("usage: offline_gst score <pairs.csv> <tokens.csv> <output.csv>")
	}
	pairsPath, tokensPath, outPath := os.Args[2], os.Args[3], os.Args[4]
	tokensByPath, err := loadTokens(tokensPath)
	if err != nil {
		fatal(err.Error())
	}
	if err := scorePairs(pairsPath, outPath, tokensByPath); err != nil {
		fatal(err.Error())
	}
}

func loadTokens(path string) (map[string]tokenRow, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}
	if len(records) < 1 {
		return nil, fmt.Errorf("empty tokens csv")
	}
	header := indexHeader(records[0])
	out := make(map[string]tokenRow)
	for _, row := range records[1:] {
		filePath := col(row, header, "path")
		raw := col(row, header, "tokens_json")
		var tokens []int
		if raw != "" {
			if err := json.Unmarshal([]byte(raw), &tokens); err != nil {
				return nil, fmt.Errorf("tokens_json %s: %w", filePath, err)
			}
		}
		out[filepath.Clean(filePath)] = tokenRow{
			ProgID:   col(row, header, "prog_id"),
			Language: col(row, header, "language"),
			Length:   len(tokens),
			SHA256:   col(row, header, "token_sha256"),
			Tokens:   tokens,
		}
	}
	return out, nil
}

type tokenRow struct {
	ProgID   string
	Language string
	Length   int
	SHA256   string
	Tokens   []int
}

func scorePairs(pairsPath, outPath string, tokensByPath map[string]tokenRow) error {
	file, err := os.Open(pairsPath)
	if err != nil {
		return err
	}
	defer file.Close()
	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return err
	}
	if len(records) < 1 {
		return fmt.Errorf("empty pairs csv")
	}
	header := indexHeader(records[0])

	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return err
	}
	outFile, err := os.Create(outPath)
	if err != nil {
		return err
	}
	defer outFile.Close()
	writer := csv.NewWriter(outFile)
	defer writer.Flush()

	_ = writer.Write([]string{
		"pair_id", "include_in_main", "language", "left_prog_id", "right_prog_id",
		"left_token_length", "right_token_length", "left_token_sha256", "right_token_sha256",
		"match_tokens", "tile_count", "tiles_json", "similarity", "min_match_length",
		"gst_engine",
	})

	const minMatch = 8
	for _, row := range records[1:] {
		leftPath := filepath.Clean(col(row, header, "left_path"))
		rightPath := filepath.Clean(col(row, header, "right_path"))
		left := tokensByPath[leftPath]
		right := tokensByPath[rightPath]
		// 2. 调用线上同一 GreedyStringTilingTiles + SimilarityScorePrecise
		matches, tiles := similarity.GreedyStringTilingTiles(left.Tokens, right.Tokens, minMatch)
		score := similarity.SimilarityScorePrecise(matches, left.Tokens, right.Tokens)
		_ = writer.Write([]string{
			col(row, header, "pair_id"),
			col(row, header, "include_in_main"),
			col(row, header, "language"),
			col(row, header, "left_prog_id"),
			col(row, header, "right_prog_id"),
			strconv.Itoa(left.Length),
			strconv.Itoa(right.Length),
			left.SHA256,
			right.SHA256,
			strconv.Itoa(matches),
			strconv.Itoa(len(tiles)),
			tilesJSON(tiles),
			fmt.Sprintf("%.4f", score),
			strconv.Itoa(minMatch),
			"service-similarity/internal/similarity",
		})
	}
	return writer.Error()
}

func tilesJSON(tiles []similarity.MatchTile) string {
	payload, err := json.Marshal(tiles)
	if err != nil {
		return "[]"
	}
	return string(payload)
}

func indexHeader(header []string) map[string]int {
	out := make(map[string]int, len(header))
	for i, name := range header {
		out[name] = i
	}
	return out
}

func col(row []string, header map[string]int, name string) string {
	i, ok := header[name]
	if !ok || i >= len(row) {
		return ""
	}
	return row[i]
}

func fatal(msg string) {
	fmt.Fprintln(os.Stderr, msg)
	os.Exit(1)
}
