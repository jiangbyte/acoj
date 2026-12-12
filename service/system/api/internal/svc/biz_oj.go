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
	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
)

// bizOJ 承载管理端 OJ 业务依赖，内嵌进 ServiceContext 以隔离 OJ 注入（字段提升后 svcCtx.OjRepo 等引用不变）。
type bizOJ struct {
	OjRepo                   *ojmodel.Repo
	CaseSyncer               *casesync.Syncer
	SimilarityClient         *similarity.Client
	SimilaritySubmissionRoot string
	SimilarityResultRoot     string
	SimilarityOutputRoot     string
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

	// 3. 相似度客户端（查重）：NATS 执行 + etcd 发现；未配置 NatsUrl 时为 nil
	simTimeout := time.Duration(c.Oj.Similarity.TimeoutMs) * time.Millisecond
	if simTimeout <= 0 {
		simTimeout = 60 * time.Second
	}
	simResultRoot := strings.TrimSpace(c.Oj.Similarity.ResultRoot)
	if simResultRoot == "" {
		simResultRoot = "./data/acoj/similarity"
	}
	simOutputRoot := strings.TrimSpace(c.Oj.Similarity.OutputRoot)
	if simOutputRoot == "" {
		simOutputRoot = "./data/acoj/similarity-outputs"
	}
	simSubmissionRoot := strings.TrimSpace(c.Oj.Similarity.SubmissionRoot)
	if simSubmissionRoot == "" {
		simSubmissionRoot = "./data/acoj/similarity-submissions"
	}
	_ = os.MkdirAll(simSubmissionRoot, 0o755)
	var simClient *similarity.Client
	if strings.TrimSpace(c.Oj.Similarity.NatsUrl) != "" {
		var err error
		simClient, err = similarity.NewClient(similarity.Config{
			NatsUrl:         c.Oj.Similarity.NatsUrl,
			SubmitSubject:   c.Oj.Similarity.SubmitSubject,
			ResultSubject:   c.Oj.Similarity.ResultSubject,
			Username:        c.Oj.Similarity.Username,
			Password:        c.Oj.Similarity.Password,
			CredentialsFile: c.Oj.Similarity.CredentialsFile,
			EtcdEndpoints:   c.Etcd.Endpoints,
			EtcdPrefix:      c.Oj.Similarity.EtcdPrefix,
			EtcdUsername:    c.Etcd.Username,
			EtcdPassword:    c.Etcd.Password,
			Timeout:         simTimeout,
		})
		if err != nil {
			logx.Errorf("相似度客户端初始化失败: %v", err)
			simClient = nil
		}
	}

	return &bizOJ{
		OjRepo:                   ojRepo,
		CaseSyncer:               caseSyncer,
		SimilarityClient:         simClient,
		SimilaritySubmissionRoot: simSubmissionRoot,
		SimilarityResultRoot:     simResultRoot,
		SimilarityOutputRoot:     simOutputRoot,
	}
}

// close 释放 OJ 相关连接。
func (b *bizOJ) close() {
	if b != nil && b.SimilarityClient != nil {
		b.SimilarityClient.Close()
	}
}
