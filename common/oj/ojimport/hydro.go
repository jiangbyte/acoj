package ojimport

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"path"
	"sort"
	"strconv"
	"strings"

	"gopkg.in/yaml.v2"
)

type hydroYAML struct {
	Title string   `yaml:"title"`
	Tags  []string `yaml:"tag"`
}

type hydroConfig struct {
	Time   string `yaml:"time"`
	Memory string `yaml:"memory"`
}

// ParseHydroZip 解析 Hydro 单题或多题 zip。
func ParseHydroZip(data []byte) ([]ParsedProblem, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, err
	}
	// 按顶层目录分组；无目录则视为单题根
	groups := map[string][]*zip.File{}
	for _, f := range zr.File {
		name := path.Clean(f.Name)
		if name == "." || strings.HasPrefix(name, "..") {
			continue
		}
		parts := strings.Split(name, "/")
		root := ""
		if len(parts) > 1 {
			root = parts[0]
		}
		groups[root] = append(groups[root], f)
	}
	var out []ParsedProblem
	keys := make([]string, 0, len(groups))
	for k := range groups {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		p, err := parseHydroGroup(groups[k])
		if err != nil {
			continue
		}
		out = append(out, p)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("未解析到 Hydro 题目")
	}
	return out, nil
}

func parseHydroGroup(files []*zip.File) (ParsedProblem, error) {
	p := ParsedProblem{StatementFormat: "markdown", TimeLimitMs: 1000, MemoryLimitMb: 256}
	inMap := map[string]string{}
	outMap := map[string]string{}
	for _, f := range files {
		if f.FileInfo().IsDir() {
			continue
		}
		name := path.Base(f.Name)
		rc, err := f.Open()
		if err != nil {
			continue
		}
		raw, _ := io.ReadAll(rc)
		_ = rc.Close()
		switch {
		case name == "problem.yaml" || name == "problem.yml":
			var y hydroYAML
			_ = yaml.Unmarshal(raw, &y)
			if y.Title != "" {
				p.Title = y.Title
			}
		case strings.HasPrefix(name, "problem") && strings.HasSuffix(name, ".md"):
			p.Description = string(raw)
		case name == "config.yaml" || name == "config.yml":
			var c hydroConfig
			_ = yaml.Unmarshal(raw, &c)
			p.TimeLimitMs = parseHydroTime(c.Time)
			p.MemoryLimitMb = parseHydroMem(c.Memory)
		case strings.HasSuffix(name, ".in"):
			inMap[strings.TrimSuffix(name, ".in")] = string(raw)
		case strings.HasSuffix(name, ".out") || strings.HasSuffix(name, ".ans"):
			key := strings.TrimSuffix(strings.TrimSuffix(name, ".out"), ".ans")
			outMap[key] = string(raw)
		}
	}
	if p.Title == "" {
		p.Title = "Untitled"
	}
	keys := make([]string, 0, len(inMap))
	for k := range inMap {
		if _, ok := outMap[k]; ok {
			keys = append(keys, k)
		}
	}
	sort.Slice(keys, func(i, j int) bool {
		ai, ae := strconv.Atoi(keys[i])
		aj, be := strconv.Atoi(keys[j])
		if ae == nil && be == nil {
			return ai < aj
		}
		return keys[i] < keys[j]
	})
	for i, k := range keys {
		pair := IOPair{Input: inMap[k], Output: outMap[k]}
		if i < 2 {
			p.Samples = append(p.Samples, pair)
		}
		p.Tests = append(p.Tests, pair)
	}
	return p, nil
}

func parseHydroTime(s string) int64 {
	s = strings.TrimSpace(strings.ToLower(s))
	if s == "" {
		return 1000
	}
	s = strings.TrimSuffix(s, "ms")
	s = strings.TrimSuffix(s, "s")
	f, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil {
		return 1000
	}
	if strings.Contains(strings.ToLower(s), "ms") || f > 20 {
		return int64(f)
	}
	return int64(f * 1000)
}

func parseHydroMem(s string) int64 {
	s = strings.TrimSpace(strings.ToLower(s))
	if s == "" {
		return 256
	}
	mult := int64(1)
	switch {
	case strings.HasSuffix(s, "gb"):
		mult = 1024
		s = strings.TrimSuffix(s, "gb")
	case strings.HasSuffix(s, "mb"):
		s = strings.TrimSuffix(s, "mb")
	case strings.HasSuffix(s, "m"):
		s = strings.TrimSuffix(s, "m")
	case strings.HasSuffix(s, "kb"):
		s = strings.TrimSuffix(s, "kb")
		f, _ := strconv.ParseFloat(strings.TrimSpace(s), 64)
		return int64(f / 1024)
	}
	f, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil {
		return 256
	}
	return int64(f) * mult
}
