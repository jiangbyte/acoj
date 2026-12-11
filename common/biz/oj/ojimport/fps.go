package ojimport

import (
	"encoding/xml"
	"io"
	"strconv"
	"strings"
)

// ParsedProblem 归一化题目（导入中间态）。
type ParsedProblem struct {
	Title           string
	StatementFormat string
	Description     string
	InputDesc       string
	OutputDesc      string
	Hint            string
	TimeLimitMs     int64
	MemoryLimitMb   int64
	Source          string
	Samples         []IOPair
	Tests           []IOPair
}

// IOPair 输入输出对。
type IOPair struct {
	Input  string
	Output string
}

type fpsRoot struct {
	Items []fpsItem `xml:"item"`
}

type fpsItem struct {
	Title        string   `xml:"title"`
	Description  string   `xml:"description"`
	Input        string   `xml:"input"`
	Output       string   `xml:"output"`
	SampleInput  []string `xml:"sample_input"`
	SampleOutput []string `xml:"sample_output"`
	TestInput    []string `xml:"test_input"`
	TestOutput   []string `xml:"test_output"`
	Hint         string   `xml:"hint"`
	Source       string   `xml:"source"`
	TimeLimit    string   `xml:"time_limit"`
	MemoryLimit  string   `xml:"memory_limit"`
}

// ParseFPS 解析 FPS XML（可含多个 item）。
func ParseFPS(r io.Reader) ([]ParsedProblem, error) {
	var root fpsRoot
	dec := xml.NewDecoder(r)
	if err := dec.Decode(&root); err != nil {
		return nil, err
	}
	out := make([]ParsedProblem, 0, len(root.Items))
	for _, it := range root.Items {
		p := ParsedProblem{
			Title:           strings.TrimSpace(it.Title),
			StatementFormat: "html",
			Description:     it.Description,
			InputDesc:       it.Input,
			OutputDesc:      it.Output,
			Hint:            it.Hint,
			Source:          strings.TrimSpace(it.Source),
			TimeLimitMs:     parseFPSTimeMs(it.TimeLimit),
			MemoryLimitMb:   parseFPSMemMb(it.MemoryLimit),
		}
		n := len(it.SampleInput)
		if len(it.SampleOutput) < n {
			n = len(it.SampleOutput)
		}
		for i := 0; i < n; i++ {
			p.Samples = append(p.Samples, IOPair{Input: it.SampleInput[i], Output: it.SampleOutput[i]})
		}
		n = len(it.TestInput)
		if len(it.TestOutput) < n {
			n = len(it.TestOutput)
		}
		for i := 0; i < n; i++ {
			p.Tests = append(p.Tests, IOPair{Input: it.TestInput[i], Output: it.TestOutput[i]})
		}
		if p.Title == "" {
			p.Title = "Untitled"
		}
		out = append(out, p)
	}
	return out, nil
}

func parseFPSTimeMs(s string) int64 {
	s = strings.TrimSpace(s)
	if s == "" {
		return 1000
	}
	// FPS 常见为秒
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 1000
	}
	if f < 20 { // 视为秒
		return int64(f * 1000)
	}
	return int64(f)
}

func parseFPSMemMb(s string) int64 {
	s = strings.TrimSpace(s)
	if s == "" {
		return 256
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 256
	}
	if f > 4096 { // 可能是 KB
		return int64(f / 1024)
	}
	return int64(f)
}
