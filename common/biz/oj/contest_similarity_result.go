package oj

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// SimilarityPair 本地 pairs.jsonl 一行。
type SimilarityPair struct {
	A          string            `json:"a"`
	B          string            `json:"b"`
	Similarity float64           `json:"similarity"`
	Matches    []SimilarityMatch `json:"matches"`
}

// SimilarityMatch 匹配片段（行号用于高亮）。
type SimilarityMatch struct {
	AStartLine int `json:"a_start_line"`
	AEndLine   int `json:"a_end_line"`
	BStartLine int `json:"b_start_line"`
	BEndLine   int `json:"b_end_line"`
	Length     int `json:"length"`
}

// SimilarityManifest 本地 manifest.json。
type SimilarityManifest struct {
	RunId       string                     `json:"run_id"`
	Language    string                     `json:"language"`
	Submissions []SimilarityManifestSubmit `json:"submissions"`
}

// SimilarityManifestSubmit manifest 中的提交。
type SimilarityManifestSubmit struct {
	Id    string                   `json:"id"`
	Files []SimilarityManifestFile `json:"files"`
}

// SimilarityManifestFile 含源码 content。
type SimilarityManifestFile struct {
	Path    string `json:"path"`
	Content string `json:"content"`
}

// SimilarityResultDir 拼 ACOJ 本地结果目录。
func SimilarityResultDir(resultRoot string, contestId, batchId, problemId uint64, language string) string {
	return filepath.Join(
		resultRoot,
		strconv.FormatUint(contestId, 10),
		strconv.FormatUint(batchId, 10),
		fmt.Sprintf("%d_%s", problemId, language),
	)
}

// WriteSimilarityResultFiles 将 pairs/manifest（及可选 parse_errors）写入本地目录。
func WriteSimilarityResultFiles(dir string, pairs, manifest, parseErrors []byte) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "pairs.jsonl"), pairs, 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "manifest.json"), manifest, 0o644); err != nil {
		return err
	}
	if len(parseErrors) > 0 {
		if err := os.WriteFile(filepath.Join(dir, "parse_errors.jsonl"), parseErrors, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// SimilarityPairBrief 报告扫描用轻量对（不含 matches，避免大行占内存）。
type SimilarityPairBrief struct {
	A          string  `json:"a"`
	B          string  `json:"b"`
	Similarity float64 `json:"similarity"`
}

// ScanSimilarityPairBriefs 流式扫描 pairs.jsonl；逐行回调，不整文件装载、不解析 matches。
func ScanSimilarityPairBriefs(dir string, fn func(SimilarityPairBrief) error) error {
	// 1. 打开文件；不存在视为空结果
	f, err := os.Open(filepath.Join(dir, "pairs.jsonl"))
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	defer f.Close()

	// 2. 按行扫描；单行可能很大，抬高 buffer
	sc := bufio.NewScanner(f)
	buf := make([]byte, 0, 64*1024)
	sc.Buffer(buf, 8*1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var p SimilarityPairBrief
		if err := json.Unmarshal([]byte(line), &p); err != nil {
			return err
		}
		if err := fn(p); err != nil {
			return err
		}
	}
	return sc.Err()
}

// ReadSimilarityPairs 读取本地 pairs.jsonl（含 matches；详情对比用）。
func ReadSimilarityPairs(dir string) ([]SimilarityPair, error) {
	raw, err := os.ReadFile(filepath.Join(dir, "pairs.jsonl"))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var out []SimilarityPair
	sc := bufio.NewScanner(bytes.NewReader(raw))
	// 大行：单行 pair 可能含 matches
	buf := make([]byte, 0, 64*1024)
	sc.Buffer(buf, 8*1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var p SimilarityPair
		if err := json.Unmarshal([]byte(line), &p); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, sc.Err()
}

// ReadSimilarityManifest 读取本地 manifest.json。
func ReadSimilarityManifest(dir string) (*SimilarityManifest, error) {
	raw, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		return nil, err
	}
	var m SimilarityManifest
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, err
	}
	return &m, nil
}

// ManifestSource 取提交首个文件源码。
func ManifestSource(m *SimilarityManifest, submissionID string) string {
	if m == nil {
		return ""
	}
	for _, s := range m.Submissions {
		if s.Id != submissionID {
			continue
		}
		if len(s.Files) == 0 {
			return ""
		}
		return s.Files[0].Content
	}
	return ""
}

// MapSimilarityEngineLanguage 将 OJ 语言映射到 light-similarity；不支持返回空。
func MapSimilarityEngineLanguage(lang string) string {
	switch strings.ToLower(strings.TrimSpace(lang)) {
	case "c":
		return "c"
	case "cpp", "c++":
		return "cpp"
	case "go", "golang":
		return "go"
	case "java":
		return "java"
	case "python", "python3", "py":
		return "python"
	default:
		return ""
	}
}

// SimilaritySourceDir 拼一次 run 的 source_dir（相对 SubmissionRoot，批次内唯一）。
func SimilaritySourceDir(batchId, problemId uint64, language string) string {
	return fmt.Sprintf("b%d/p%d_%s", batchId, problemId, language)
}

// SimilaritySourceFilename 按引擎语言给源文件名。
func SimilaritySourceFilename(engineLang string) string {
	switch engineLang {
	case "c":
		return "main.c"
	case "cpp":
		return "main.cpp"
	case "go":
		return "main.go"
	case "java":
		return "Main.java"
	case "python":
		return "main.py"
	default:
		return "main.txt"
	}
}
