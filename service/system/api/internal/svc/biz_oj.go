package svc

import (
	"os"
	"strings"
	"time"

	ojmodel "github.com/jiangbyte/acoj/common/biz/oj"
	"github.com/jiangbyte/acoj/common/biz/oj/casesync"
	"github.com/jiangbyte/acoj/common/biz/similarity"
	"github.com/jiangbyte/acoj/common/storage"
	"github.com/jiangbyte/acoj/service/system/api/internal/config"
	"gorm.io/gorm"
)

// bizOJ 承载管理端 OJ 业务依赖，内嵌进 ServiceContext 以隔离 OJ 注入（字段提升后 svcCtx.OjRepo 等引用不变）。
type bizOJ struct {
	OjRepo               *ojmodel.Repo
	CaseSyncer           *casesync.Syncer
	SimilarityClient     *similarity.Client
	SimilarityResultRoot string
}

// newBizOJ 初始化管理端 OJ 依赖（题库仓库、测例同步、相似度客户端）。
func newBizOJ(c config.Config, db *gorm.DB, st storage.Store) *bizOJ {
	// 1. 创建测例根目录
	if c.Oj.TestCaseRoot != "" {
		_ = os.MkdirAll(c.Oj.TestCaseRoot, 0o755)
	}

	// 2. 题库仓库与测例同步器
	ojRepo := ojmodel.NewRepo(db)
	testCaseRoot := c.Oj.TestCaseRoot
	if testCaseRoot == "" {
		testCaseRoot = "./data/acoj/cases"
	}
	caseSyncer := &casesync.Syncer{Repo: ojRepo, Store: st, TestCaseRoot: testCaseRoot}

	// 3. 相似度客户端（查重），配置缺失时回落到本地默认
	simTimeout := time.Duration(c.Oj.Similarity.TimeoutMs) * time.Millisecond
	if simTimeout <= 0 {
		simTimeout = 60 * time.Second
	}
	simBase := strings.TrimSpace(c.Oj.Similarity.BaseURL)
	if simBase == "" {
		simBase = "http://127.0.0.1:8892"
	}
	simResultRoot := strings.TrimSpace(c.Oj.Similarity.ResultRoot)
	if simResultRoot == "" {
		simResultRoot = "./data/acoj/similarity"
	}
	simClient := similarity.NewClient(similarity.Config{
		BaseURL:   simBase,
		AccessKey: c.Oj.Similarity.AccessKeyId,
		Secret:    c.Oj.Similarity.SignSecret,
		Timeout:   simTimeout,
		Enabled:   c.Oj.Similarity.AuthEnabled,
	})

	return &bizOJ{
		OjRepo:               ojRepo,
		CaseSyncer:           caseSyncer,
		SimilarityClient:     simClient,
		SimilarityResultRoot: simResultRoot,
	}
}
