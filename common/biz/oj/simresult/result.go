// Package simresult 读取竞赛查重落在本地目录的结果文件。
package simresult

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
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

// SimilarityPairBrief 报告扫描用轻量对（不含 matches，避免大行占内存）。
type SimilarityPairBrief struct {
	A          string  `json:"a"`
	B          string  `json:"b"`
	Similarity float64 `json:"similarity"`
}

// ScanSimilarityPairBriefs 流式扫描 pairs.jsonl；逐行回调，不整文件装载、不解析 matches。
func ScanSimilarityPairBriefs(dir string, fn func(SimilarityPairBrief) error) error {
	// 1. 缺失文件不能当成空报告
	f, err := os.Open(filepath.Join(dir, "pairs.jsonl"))
	if err != nil {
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

// FindSimilarityPair retains only the selected pair, including its matches.
func FindSimilarityPair(dir, a, b string) (*SimilarityPair, error) {
	f, err := os.Open(filepath.Join(dir, "pairs.jsonl"))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	dec := json.NewDecoder(f)
	for {
		var p SimilarityPair
		if err := dec.Decode(&p); err == io.EOF {
			return nil, nil
		} else if err != nil {
			return nil, err
		}
		if p.A == a && p.B == b || p.A == b && p.B == a {
			return &p, nil
		}
	}
}

// ReadSimilarityManifest scans one submission at a time. Report ingestion
// needs only metadata; the detail page retains just two source files.
func ReadSimilarityManifest(dir string, ids ...string) (*SimilarityManifest, error) {
	f, err := os.Open(filepath.Join(dir, "manifest.json"))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	dec := json.NewDecoder(f)
	invalid := fmt.Errorf("invalid similarity manifest")
	if tok, err := dec.Token(); err != nil || tok != json.Delim('{') {
		return nil, invalid
	}
	var m SimilarityManifest
	for dec.More() {
		key, err := dec.Token()
		if err != nil {
			return nil, err
		}
		switch key {
		case "run_id":
			err = dec.Decode(&m.RunId)
		case "language":
			err = dec.Decode(&m.Language)
		case "submissions":
			if tok, e := dec.Token(); e != nil || tok != json.Delim('[') {
				return nil, invalid
			}
			for dec.More() {
				var sub SimilarityManifestSubmit
				if err := dec.Decode(&sub); err != nil {
					return nil, err
				}
				for _, id := range ids {
					if sub.Id == id {
						m.Submissions = append(m.Submissions, sub)
						break
					}
				}
			}
			_, err = dec.Token()
		default:
			var skip json.RawMessage
			err = dec.Decode(&skip)
		}
		if err != nil {
			return nil, err
		}
	}
	if tok, e := dec.Token(); e != nil || tok != json.Delim('}') || m.RunId == "" {
		return nil, invalid
	}
	if _, e := dec.Token(); e != io.EOF {
		return nil, invalid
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

// MapSimilarityEngineLanguage 将 OJ 语言映射到 acoj-similarity；不支持返回空。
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
