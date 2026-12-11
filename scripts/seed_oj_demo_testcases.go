// 将 demo 题样例写入本地对象存储并登记为正式测例（可重复执行）。
// 用法（仓库根目录）：go run ./scripts/seed_oj_demo_testcases.go
package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	ojmodel "github.com/jiangbyte/acoj/common/biz/oj"
	"github.com/jiangbyte/acoj/common/biz/oj/storageutil"
	"github.com/jiangbyte/acoj/common/storage"
)

func main() {
	// 1. 连接库并定位本地存储根（与 portal 默认 ./data/storage 一致）
	dsn := env("SEED_DSN", "root:infra123!@tcp(127.0.0.1:3306)/acoj_gozero?charset=utf8mb4&parseTime=true&loc=Local")
	root := env("SEED_STORAGE_ROOT", "./data/storage")
	absRoot, err := filepath.Abs(root)
	must(err)
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Warn)})
	must(err)
	store, err := storage.New(storage.Config{
		Provider:            storage.ProviderLocal,
		AccessMode:          storage.AccessPrivate,
		ChunkSizeBytes:      8 << 20,
		MaxObjectBytes:      64 << 20,
		UploadExpireSeconds: 3600,
		Local:               storage.LocalConfig{Root: absRoot},
	})
	must(err)
	ctx := context.Background()

	// 2. 拉取 demo 题及其样例
	var problems []ojmodel.OjProblem
	must(db.WithContext(ctx).Where("problem_key LIKE ? AND source = ?", "P10%", "Demo").
		Order("problem_key asc").Find(&problems).Error)
	if len(problems) == 0 {
		fatal("未找到 Demo 题目")
	}

	repo := ojmodel.NewRepo(db)
	for _, p := range problems {
		var samples []ojmodel.OjSample
		must(db.WithContext(ctx).Where("problem_id = ?", p.Id).Order("sort asc, id asc").Find(&samples).Error)
		if len(samples) == 0 {
			fmt.Printf("skip %s: 无样例\n", p.ProblemKey)
			continue
		}
		// 3. 先清旧 demo 测例元数据，再按样例重建
		old, _ := repo.ListTestcases(ctx, p.Id, false)
		for _, c := range old {
			_ = repo.DeleteTestcase(ctx, c.Id)
		}
		for i, s := range samples {
			inData := normalizeIO(s.InputText)
			outData := normalizeIO(s.OutputText)
			if len(inData) == 0 || len(outData) == 0 {
				fmt.Printf("skip %s sample#%d: 空输入/输出\n", p.ProblemKey, i+1)
				continue
			}
			caseKey := fmt.Sprintf("%d", i+1)
			inKey := fmt.Sprintf("oj/testdata/%d/%s.in", p.Id, caseKey)
			outKey := fmt.Sprintf("oj/testdata/%d/%s.out", p.Id, caseKey)
			must(storageutil.PutBytes(ctx, store, inKey, inData, "text/plain"))
			must(storageutil.PutBytes(ctx, store, outKey, outData, "text/plain"))
			row := &ojmodel.OjTestcase{
				ProblemId:       p.Id,
				CaseKey:         caseKey,
				Sort:            int64(i + 1),
				Score:           0,
				Enabled:         1,
				InputObjectKey:  inKey,
				OutputObjectKey: outKey,
				InputSize:       uint64(len(inData)),
				OutputSize:      uint64(len(outData)),
				InputSha256:     shaHex(inData),
				OutputSha256:    shaHex(outData),
				CreatedAt:       time.Now(),
				UpdatedAt:       time.Now(),
			}
			must(repo.CreateTestcase(ctx, row))
		}
		_ = repo.BumpSyncVersion(ctx, p.Id)
		fmt.Printf("seeded %s: %d testcase(s)\n", p.ProblemKey, len(samples))
	}
}

func normalizeIO(s string) []byte {
	// 兼容种子里写成字面 \\n 的情况
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	if strings.Contains(s, `\n`) && !strings.Contains(s, "\n") {
		s = strings.ReplaceAll(s, `\n`, "\n")
	}
	if s != "" && !strings.HasSuffix(s, "\n") {
		s += "\n"
	}
	return []byte(s)
}

func shaHex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func env(k, def string) string {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		return v
	}
	return def
}

func must(err error) {
	if err != nil {
		fatal(err.Error())
	}
}

func fatal(msg string) {
	fmt.Fprintln(os.Stderr, msg)
	os.Exit(1)
}
