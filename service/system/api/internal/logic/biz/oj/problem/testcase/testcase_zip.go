package testcase

import (
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"io"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
)

/**
 * 解析 zip 内成对 *.in/*.out 并 upsert；返回成功数与跳过数。
 */
func ImportTestcaseZip(ctx context.Context, svcCtx *svc.ServiceContext, pid uint64, data []byte) (okN, skipN int, msg string, err error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return 0, 0, "", fmt.Errorf("无效的 zip 文件")
	}
	type pair struct {
		in, out []byte
	}
	pairs := map[string]*pair{}
	for _, f := range zr.File {
		name := filepath.Base(f.Name)
		if strings.HasPrefix(name, ".") || f.FileInfo().IsDir() {
			continue
		}
		ext := strings.ToLower(filepath.Ext(name))
		stem := strings.TrimSuffix(name, filepath.Ext(name))
		if stem == "" || (ext != ".in" && ext != ".out") {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			skipN++
			continue
		}
		body, err := io.ReadAll(rc)
		_ = rc.Close()
		if err != nil {
			skipN++
			continue
		}
		p := pairs[stem]
		if p == nil {
			p = &pair{}
			pairs[stem] = p
		}
		if ext == ".in" {
			p.in = body
		} else {
			p.out = body
		}
	}
	sortBase := 0
	existing, _ := svcCtx.OjRepo.ListTestcases(ctx, pid, false)
	sortBase = len(existing)
	for stem, p := range pairs {
		if len(p.in) == 0 || len(p.out) == 0 {
			skipN++
			continue
		}
		sort := int64(sortBase + okN + 1)
		if n, e := strconv.ParseInt(stem, 10, 64); e == nil {
			sort = n
		}
		if _, err := upsertTestcasePair(ctx, svcCtx, pid, stem, sort, 10, p.in, p.out); err != nil {
			skipN++
			continue
		}
		okN++
	}
	msg = fmt.Sprintf("成功 %d，跳过 %d", okN, skipN)
	return okN, skipN, msg, nil
}
