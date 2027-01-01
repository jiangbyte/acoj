package config

import (
	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/rest"
)

type Config struct {
	rest.RestConf
	PwdCipher struct {
		PrivateKey string `json:",env=PORTAL_PWD_PRIVATE_KEY"`
	}
	Postgres struct {
		DataSource string `json:",env=PORTAL_POSTGRES_DATASOURCE"`
	}
	Redis             redis.RedisConf
	TrustProxy        bool     `json:",optional"`
	TrustedProxyCIDRs []string `json:",optional"`
	// FrontendBaseURL 门户前端根地址，用于拼密码重置邮件链接。
	FrontendBaseURL string `json:",optional,env=PORTAL_FRONTEND_BASE_URL"`
	// Storage 仅保留本地调试开关；运营项与密钥见 sys_config。
	Storage struct {
		AllowInsecurePublicURL bool `json:",optional"`
	} `json:",optional"`
	// Mail 仅兼容旧 yaml/环境变量；运行时通道以 sys_config 的 mail.* 为准。
	Mail struct {
		Host     string `json:",optional,env=PORTAL_MAIL_HOST"`
		Port     int    `json:",default=465"`
		Username string `json:",optional,env=PORTAL_MAIL_USERNAME"`
		Password string `json:",optional,env=PORTAL_MAIL_PASSWORD"`
		From     string `json:",optional,env=PORTAL_MAIL_FROM"`
	} `json:",optional"`
	// Oj 业务侧判题：测例目录 + 沙箱源码/输出目录。
	Oj struct {
		TestCaseRoot   string `json:",optional,env=PORTAL_OJ_TESTCASE_ROOT"`
		FilesRoot      string `json:",optional,env=PORTAL_OJ_FILES_ROOT"`
		OutputRoot     string `json:",optional,env=PORTAL_OJ_OUTPUT_ROOT"`
		PollIntervalMs int    `json:",default=1500,env=PORTAL_OJ_POLL_INTERVAL_MS"`
		JudgeLeaseMs   int    `json:",default=8000,env=PORTAL_OJ_JUDGE_LEASE_MS"`
	} `json:",optional"`
	// Etcd 服务自注册（与 light 服务节点 schema 对齐）。
	Etcd struct {
		Endpoints       []string `json:",optional"`
		Username        string   `json:",optional"`
		Password        string   `json:",optional"`
		RegisterPrefix  string   `json:",optional"`
		AdvertiseHTTP   string   `json:",optional"`
		LeaseTTLSeconds int64    `json:",default=15"`
	} `json:",optional"`
	// Sandbox acoj-sandbox（NATS 执行 + etcd 发现）。
	Sandbox struct {
		NatsUrl         string `json:",optional,env=PORTAL_SANDBOX_NATS_URL"`
		SubmitSubject   string `json:",optional,env=PORTAL_SANDBOX_SUBMIT_SUBJECT"`
		ResultSubject   string `json:",optional,env=PORTAL_SANDBOX_RESULT_SUBJECT"`
		Username        string `json:",optional,env=PORTAL_SANDBOX_NATS_USERNAME"`
		Password        string `json:",optional,env=PORTAL_SANDBOX_NATS_PASSWORD"`
		CredentialsFile string `json:",optional,env=PORTAL_SANDBOX_NATS_CREDS_FILE"`
		EtcdPrefix      string `json:",optional,env=PORTAL_SANDBOX_ETCD_PREFIX"`
		TimeoutMs       int    `json:",default=120000,env=PORTAL_SANDBOX_TIMEOUT_MS"`
	} `json:",optional"`
	// Swagger 本地调试可开；生产务必保持 false（可用 PORTAL_SWAGGER_ENABLED 覆盖）。
	Swagger struct {
		Enabled bool `json:",default=false,env=PORTAL_SWAGGER_ENABLED"`
	} `json:",optional"`
}
