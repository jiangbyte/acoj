// Code scaffolded by goctl. Safe to edit.
package config

import (
	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/rest"
)

type Config struct {
	rest.RestConf
	PwdCipher struct {
		PrivateKey string `json:",env=SYSTEM_PWD_PRIVATE_KEY"`
	}
	Postgres struct {
		DataSource string `json:",env=SYSTEM_POSTGRES_DATASOURCE"`
	}
	Redis redis.RedisConf
	// TrustProxy 为 true 时才信任 X-Forwarded-For / X-Real-IP。
	TrustProxy bool `json:",optional"`
	// TrustedProxyCIDRs 为允许提供转发头的代理网段；为空永不信任转发头。
	TrustedProxyCIDRs []string `json:",optional"`
	// FrontendBaseURL 管理端前端根地址，用于拼密码重置邮件链接。
	FrontendBaseURL string `json:",optional,env=SYSTEM_FRONTEND_BASE_URL"`
	// Storage 仅保留本地调试开关；运营项与密钥见 sys_config。
	Storage struct {
		AllowInsecurePublicURL bool `json:",optional"`
	} `json:",optional"`
	// Mail 仅兼容旧 yaml/环境变量；运行时通道以 sys_config 的 mail.* 为准。
	Mail struct {
		Host     string `json:",optional,env=SYSTEM_MAIL_HOST"`
		Port     int    `json:",default=465"`
		Username string `json:",optional,env=SYSTEM_MAIL_USERNAME"`
		Password string `json:",optional,env=SYSTEM_MAIL_PASSWORD"`
		From     string `json:",optional,env=SYSTEM_MAIL_FROM"`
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
	// Oj 运营侧测例同步到沙箱 TestCaseRoot（判题在 portal）；Similarity 接 acoj-similarity（NATS + etcd 发现）。
	Oj struct {
		TestCaseRoot string `json:",optional,env=SYSTEM_OJ_TESTCASE_ROOT"`
		Similarity   struct {
			NatsUrl         string `json:",optional,env=SYSTEM_OJ_SIMILARITY_NATS_URL"`
			SubmitSubject   string `json:",optional,env=SYSTEM_OJ_SIMILARITY_SUBMIT_SUBJECT"`
			ResultSubject   string `json:",optional,env=SYSTEM_OJ_SIMILARITY_RESULT_SUBJECT"`
			Username        string `json:",optional,env=SYSTEM_OJ_SIMILARITY_NATS_USERNAME"`
			Password        string `json:",optional,env=SYSTEM_OJ_SIMILARITY_NATS_PASSWORD"`
			CredentialsFile string `json:",optional,env=SYSTEM_OJ_SIMILARITY_NATS_CREDS_FILE"`
			EtcdPrefix      string `json:",optional,env=SYSTEM_OJ_SIMILARITY_ETCD_PREFIX"`
			SubmissionRoot  string `json:",optional,env=SYSTEM_OJ_SIMILARITY_SUBMISSION_ROOT"`
			OutputRoot      string `json:",optional,env=SYSTEM_OJ_SIMILARITY_OUTPUT_ROOT"`
			ResultRoot      string `json:",optional,env=SYSTEM_OJ_SIMILARITY_RESULT_ROOT"`
			TimeoutMs       int    `json:",default=60000,env=SYSTEM_OJ_SIMILARITY_TIMEOUT_MS"`
		} `json:",optional"`
	} `json:",optional"`
	// Ops 运营监控采集：周期采样 etcd 节点 + NATS 队列 + 依赖健康，结果写 Redis（不落 PostgreSQL）。
	// 开关 Enable 默认开启；仅在配置了 etcd Endpoints 时真正启动采集。
	Ops struct {
		Enable                  bool   `json:",default=true"`
		IntervalMs              int    `json:",default=5000"`
		SandboxNodesPrefix      string `json:",optional"`
		SandboxSubmitStream     string `json:",optional"`
		SandboxDurable          string `json:",optional"`
		SandboxResultSubject    string `json:",optional"`
		SimilarityNodesPrefix   string `json:",optional"`
		SimilaritySubmitStream  string `json:",optional"`
		SimilarityDurable       string `json:",optional"`
		SimilarityResultSubject string `json:",optional"`
		AlertQueueThreshold     int    `json:",default=100"`
		AlertErrorRateThreshold string `json:",default=0.5"`
	} `json:",optional"`
	// Swagger 本地调试可开；生产务必保持 false（可用 SYSTEM_SWAGGER_ENABLED 覆盖）。
	Swagger struct {
		Enabled bool `json:",default=false,env=SYSTEM_SWAGGER_ENABLED"`
	} `json:",optional"`
}
