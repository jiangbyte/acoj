package config

import (
	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/rest"
)

type Config struct {
	rest.RestConf
	IdGen struct {
		Mode string
	}
	PwdCipher struct {
		PrivateKey string `json:",env=PORTAL_PWD_PRIVATE_KEY"`
	}
	Mysql struct {
		DataSource string `json:",env=PORTAL_MYSQL_DATASOURCE"`
	}
	Redis      redis.RedisConf
	TrustProxy bool `json:",optional"`
	RateLimit  struct {
		PeriodSeconds  int `json:",default=60"`
		LoginQuota     int `json:",default=20"`
		CaptchaQuota   int `json:",default=60"`
		PublicKeyQuota int `json:",default=60"`
	} `json:",optional"`
}
