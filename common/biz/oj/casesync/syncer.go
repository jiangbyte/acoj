package casesync

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/jiangbyte/acoj/common/biz/oj/model"
	"github.com/jiangbyte/acoj/common/biz/oj/repo"
	"github.com/jiangbyte/acoj/common/biz/oj/storageutil"
	"github.com/jiangbyte/acoj/common/storage"
)

// Syncer 将对象存储中的测例同步到沙箱 TestCaseRoot。
type Syncer struct {
	Repo         *repo.Repo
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
	rel := model.CaseDirRel(problemId)
	finalDir := filepath.Join(root, filepath.FromSlash(rel))
	tmpDir := finalDir + ".tmp." + fmt.Sprintf("%d", time.Now().UnixNano())
	bakDir := finalDir + ".bak." + fmt.Sprintf("%d", time.Now().UnixNano())

	// 2. 写临时目录
	if err := os.MkdirAll(tmpDir, 0o755); err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	if err := s.writeCases(ctx, tmpDir, cases); err != nil {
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
	return s.Repo.DB().WithContext(ctx).Model(&model.OjProblem{}).
		Where("id = ?", problemId).Update("synced_at", now).Error
}

// PrepareAttempt writes each attempt's testcase files into an independent
// directory so a concurrent sync or rejudge cannot replace them during execution.
func (s *Syncer) PrepareAttempt(ctx context.Context, cases []model.OjTestcase, rel string) (string, error) {
	if s.TestCaseRoot == "" {
		return "", fmt.Errorf("TestCaseRoot 未配置")
	}
	finalDir, err := filepath.Localize(rel)
	if err != nil || finalDir == "." {
		return "", fmt.Errorf("无效的测例目录")
	}
	finalDir = filepath.Join(s.TestCaseRoot, finalDir)
	if err := os.MkdirAll(filepath.Dir(finalDir), 0o755); err != nil {
		return "", err
	}
	tmpDir, err := os.MkdirTemp(filepath.Dir(finalDir), ".cases-*")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmpDir)
	if err := os.Chmod(tmpDir, 0o755); err != nil {
		return "", err
	}
	if err := s.writeCases(ctx, tmpDir, cases); err != nil {
		return "", err
	}
	if err := os.Rename(tmpDir, finalDir); err != nil {
		return "", err
	}
	return finalDir, nil
}

func (s *Syncer) writeCases(ctx context.Context, dir string, cases []model.OjTestcase) error {
	info := infoJSON{}
	for _, c := range cases {
		if !filepath.IsLocal(c.CaseKey) || filepath.Base(c.CaseKey) != c.CaseKey || c.CaseKey == "." {
			return fmt.Errorf("无效的测例编号 %q", c.CaseKey)
		}
		inName, outName := c.CaseKey+".in", c.CaseKey+".out"
		if err := storageutil.DownloadFile(ctx, s.Store, c.InputObjectKey, filepath.Join(dir, inName), c.InputSha256); err != nil {
			return fmt.Errorf("保存测例输入 %s: %w", c.CaseKey, err)
		}
		if err := storageutil.DownloadFile(ctx, s.Store, c.OutputObjectKey, filepath.Join(dir, outName), c.OutputSha256); err != nil {
			return fmt.Errorf("保存测例输出 %s: %w", c.CaseKey, err)
		}
		info.Cases = append(info.Cases, struct {
			ID    string `json:"id"`
			Input string `json:"input"`
		}{ID: c.CaseKey, Input: inName})
	}
	raw, err := json.Marshal(info)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "info.json"), raw, 0o644)
}

// ExpectedOutPath 期望输出本地路径。
func ExpectedOutPath(testCaseRoot string, problemId uint64, caseKey string) string {
	return filepath.Join(testCaseRoot, filepath.FromSlash(model.CaseDirRel(problemId)), caseKey+".out")
}
