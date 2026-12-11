package casesync

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/jiangbyte/acoj/common/biz/oj"
	"github.com/jiangbyte/acoj/common/biz/oj/storageutil"
	"github.com/jiangbyte/acoj/common/storage"
)

// Syncer 将对象存储中的测例同步到沙箱 TestCaseRoot。
type Syncer struct {
	Repo         *oj.Repo
	Store        storage.Store
	TestCaseRoot string
}

type infoJSON struct {
	Cases []struct {
		ID    string `json:"id"`
		Input string `json:"input"`
	} `json:"cases"`
}

// SyncProblem 同步单题测例目录（原子替换）。
func (s *Syncer) SyncProblem(ctx context.Context, problemId uint64) error {
	// 1. 读取启用测例
	cases, err := s.Repo.ListTestcases(ctx, problemId, true)
	if err != nil {
		return err
	}
	root := s.TestCaseRoot
	if root == "" {
		return fmt.Errorf("TestCaseRoot 未配置")
	}
	rel := oj.CaseDirRel(problemId)
	finalDir := filepath.Join(root, filepath.FromSlash(rel))
	tmpDir := finalDir + ".tmp." + fmt.Sprintf("%d", time.Now().UnixNano())
	bakDir := finalDir + ".bak." + fmt.Sprintf("%d", time.Now().UnixNano())

	// 2. 写临时目录
	if err := os.MkdirAll(tmpDir, 0o755); err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	info := infoJSON{}
	for _, c := range cases {
		inName := c.CaseKey + ".in"
		outName := c.CaseKey + ".out"
		inData, err := storageutil.ReadAll(ctx, s.Store, c.InputObjectKey)
		if err != nil {
			return fmt.Errorf("读取测例输入失败 %s: %w", c.CaseKey, err)
		}
		outData, err := storageutil.ReadAll(ctx, s.Store, c.OutputObjectKey)
		if err != nil {
			return fmt.Errorf("读取测例输出失败 %s: %w", c.CaseKey, err)
		}
		if err := os.WriteFile(filepath.Join(tmpDir, inName), inData, 0o644); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(tmpDir, outName), outData, 0o644); err != nil {
			return err
		}
		info.Cases = append(info.Cases, struct {
			ID    string `json:"id"`
			Input string `json:"input"`
		}{ID: c.CaseKey, Input: inName})
	}
	raw, _ := json.MarshalIndent(info, "", "  ")
	if err := os.WriteFile(filepath.Join(tmpDir, "info.json"), raw, 0o644); err != nil {
		return err
	}

	// 3. 原子替换
	_ = os.MkdirAll(filepath.Dir(finalDir), 0o755)
	if _, err := os.Stat(finalDir); err == nil {
		_ = os.RemoveAll(bakDir)
		if err := os.Rename(finalDir, bakDir); err != nil {
			return err
		}
		defer func() { _ = os.RemoveAll(bakDir) }()
	}
	if err := os.Rename(tmpDir, finalDir); err != nil {
		if _, e2 := os.Stat(bakDir); e2 == nil {
			_ = os.Rename(bakDir, finalDir)
		}
		return err
	}

	// 4. 回写同步时间
	now := time.Now()
	p, err := s.Repo.FindProblemById(ctx, problemId)
	if err != nil || p == nil {
		return err
	}
	p.SyncedAt = &now
	return s.Repo.SaveProblem(ctx, p)
}

// ExpectedOutPath 期望输出本地路径。
func ExpectedOutPath(testCaseRoot string, problemId uint64, caseKey string) string {
	return filepath.Join(testCaseRoot, filepath.FromSlash(oj.CaseDirRel(problemId)), caseKey+".out")
}
