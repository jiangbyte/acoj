package svc

import (
	"os"
	"strings"
	"time"

	"github.com/jiangbyte/acoj/common/biz/oj"
	"github.com/jiangbyte/acoj/common/biz/oj/casesync"
	"github.com/jiangbyte/acoj/common/biz/sandbox"
	"github.com/jiangbyte/acoj/common/storage"
	"github.com/jiangbyte/acoj/service/portal/api/internal/config"
	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
)

// bizOJ 承载门户端 OJ 业务依赖，内嵌进 ServiceContext 以隔离 OJ 注入（字段提升后 svcCtx.OjRepo 等引用不变）。
type bizOJ struct {
	OjRepo     *oj.Repo
	CaseSyncer *casesync.Syncer
	Sandbox    *sandbox.Client
}

// newBizOJ 初始化门户端 OJ 依赖（题库仓库、测例同步、沙箱判题客户端）。
func newBizOJ(c config.Config, db *gorm.DB, st storage.Store) *bizOJ {
	// 1. 创建测例、源码与输出目录
	if c.Oj.TestCaseRoot != "" {
		_ = os.MkdirAll(c.Oj.TestCaseRoot, 0o755)
	}
	if c.Oj.FilesRoot != "" {
		_ = os.MkdirAll(c.Oj.FilesRoot, 0o755)
	}
	if c.Oj.OutputRoot != "" {
		_ = os.MkdirAll(c.Oj.OutputRoot, 0o755)
	}

	// 2. 题库仓库与测例同步器
	ojRepo := oj.NewRepo(db)
	testCaseRoot := c.Oj.TestCaseRoot
	if testCaseRoot == "" {
		testCaseRoot = "./data/acoj/cases"
	}
	caseSyncer := &casesync.Syncer{Repo: ojRepo, Store: st, TestCaseRoot: testCaseRoot}

	// 3. 沙箱客户端（未配置 NatsUrl 时为 nil，判题 worker 据此跳过）
	var sbClient *sandbox.Client
	if strings.TrimSpace(c.Sandbox.NatsUrl) != "" {
		var err error
		sbClient, err = sandbox.NewClient(sandbox.Config{
			NatsUrl:         c.Sandbox.NatsUrl,
			SubmitSubject:   c.Sandbox.SubmitSubject,
			ResultSubject:   c.Sandbox.ResultSubject,
			Username:        c.Sandbox.Username,
			Password:        c.Sandbox.Password,
			CredentialsFile: c.Sandbox.CredentialsFile,
			EtcdEndpoints:   c.Etcd.Endpoints,
			EtcdPrefix:      c.Sandbox.EtcdPrefix,
			EtcdUsername:    c.Etcd.Username,
			EtcdPassword:    c.Etcd.Password,
			Timeout:         time.Duration(c.Sandbox.TimeoutMs) * time.Millisecond,
		})
		if err != nil {
			logx.Errorf("沙箱客户端初始化失败: %v", err)
			sbClient = nil
		}
	}

	return &bizOJ{
		OjRepo:     ojRepo,
		CaseSyncer: caseSyncer,
		Sandbox:    sbClient,
	}
}

// close 释放 OJ 相关连接。
func (b *bizOJ) close() {
	if b != nil && b.Sandbox != nil {
		b.Sandbox.Close()
	}
}
