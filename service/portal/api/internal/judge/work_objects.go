package judge

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/jiangbyte/acoj/common/biz/sandbox/pb"
	"github.com/jiangbyte/acoj/common/storage/workobjects"
)

func readJudgeObjects(ctx context.Context, id string, req *pb.RunRequest, result *pb.RunResponse) (string, string, func(), error) {
	store := workobjects.FromEnv()
	prefix := "s3/judge/output/" + id + "/"
	if store == nil || !strings.HasPrefix(result.OutputDir, prefix) || !filepath.IsLocal(result.CasesFile) {
		return "", "", nil, fmt.Errorf("invalid Sandbox object result")
	}
	dir, err := os.MkdirTemp("", "acoj-judge-review-")
	if err != nil {
		return "", "", nil, err
	}
	cleanup := func() { _ = os.RemoveAll(dir) }
	cases, output := filepath.Join(dir, "cases"), filepath.Join(dir, "output")
	for path, key := range map[string]string{cases: req.TestCaseDir, output: result.OutputDir} {
		if err := os.Mkdir(path, 0700); err != nil {
			cleanup()
			return "", "", nil, err
		}
		if err := store.Download(ctx, key, path); err != nil {
			cleanup()
			return "", "", nil, err
		}
	}
	return cases, output, cleanup, nil
}
