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
	Mysql struct {
		DataSource string `json:",env=PORTAL_MYSQL_DATASOURCE"`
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
	Mail struct {
		Host     string `json:",optional,env=PORTAL_MAIL_HOST"`
		Port     int    `json:",default=465"`
		Username string `json:",optional,env=PORTAL_MAIL_USERNAME"`
		Password string `json:",optional,env=PORTAL_MAIL_PASSWORD"`
		From     string `json:",optional,env=PORTAL_MAIL_FROM"`
	} `json:",optional"`
	// Oj 业务侧判题：测例目录 + 沙箱输出目录。
	Oj struct {
		TestCaseRoot   string `json:",optional,env=PORTAL_OJ_TESTCASE_ROOT"`
		OutputRoot     string `json:",optional,env=PORTAL_OJ_OUTPUT_ROOT"`
		PollIntervalMs int    `json:",default=1500,env=PORTAL_OJ_POLL_INTERVAL_MS"`
	} `json:",optional"`
	// Sandbox light-sandbox（门户提交后的判题调用）。
	Sandbox struct {
		BaseURL     string `json:",optional,env=PORTAL_SANDBOX_BASE_URL"`
		AccessKey   string `json:",optional,env=PORTAL_SANDBOX_ACCESS_KEY"`
		Secret      string `json:",optional,env=PORTAL_SANDBOX_SECRET"`
		AuthEnabled bool   `json:",optional,env=PORTAL_SANDBOX_AUTH_ENABLED"`
		TimeoutMs   int    `json:",default=120000,env=PORTAL_SANDBOX_TIMEOUT_MS"`
	} `json:",optional"`
	// Swagger 本地调试可开；生产务必保持 false（可用 PORTAL_SWAGGER_ENABLED 覆盖）。
	Swagger struct {
		Enabled bool `json:",default=false,env=PORTAL_SWAGGER_ENABLED"`
	} `json:",optional"`
}
