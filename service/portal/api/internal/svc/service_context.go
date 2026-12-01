package svc

import (
	"context"
	"time"

	"github.com/jiangbyte/light-gozero/common/appcfg"
	"github.com/jiangbyte/light-gozero/common/captcha"
	"github.com/jiangbyte/light-gozero/common/idconvert"
	"github.com/jiangbyte/light-gozero/common/pwdcipher"
	"github.com/jiangbyte/light-gozero/common/session"
	"github.com/jiangbyte/light-gozero/service/portal/api/internal/config"
	"github.com/jiangbyte/light-gozero/service/portal/api/internal/middleware"
	"github.com/jiangbyte/light-gozero/service/portal/api/internal/model/audit"
	bizuser "github.com/jiangbyte/light-gozero/service/portal/api/internal/model/biz_user"
	sysconfig "github.com/jiangbyte/light-gozero/service/portal/api/internal/model/config"
	"github.com/zeromicro/go-zero/core/limit"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/rest"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type ServiceContext struct {
	Config       config.Config
	Auth         rest.Middleware
	OperLog      rest.Middleware
	RateLimit    rest.Middleware
	SessionStore *session.Store
	CaptchaStore *captcha.Store
	AppConfig    *appcfg.Service
	PwdCipher    *pwdcipher.Cipher
	DB           *gorm.DB
	BizUser      *bizuser.Repo
	Audit        *audit.Repo
}

func NewServiceContext(c config.Config) *ServiceContext {
	// 1. 密码传输密钥（与 system 同算法；可用 PORTAL_PWD_PRIVATE_KEY 覆盖）
	pwdc, err := pwdcipher.NewFromPrivateKeyHex(c.PwdCipher.PrivateKey)
	if err != nil {
		panic(err)
	}

	// 2. GORM + Redis
	db, err := gorm.Open(mysql.Open(c.Mysql.DataSource), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		panic(err)
	}
	rdb := redis.MustNewRedis(c.Redis)
	bizRepo := bizuser.NewRepo(db)
	cfgRepo := sysconfig.NewRepo(db)
	auditRepo := audit.NewRepo(db)

	// 3. 动态配置（共用 sys_config）+ portal:* Redis 命名空间
	appCfg := appcfg.New(rdb, cfgRepo, 60*time.Second)
	ttlFn := func(ctx context.Context) time.Duration {
		sec := appCfg.GetInt(ctx, appcfg.KeyTokenTTLSeconds, appcfg.DefaultTokenTTLSeconds)
		return time.Duration(sec) * time.Second
	}
	store := session.NewStore(rdb, ttlFn, session.PortalKeyPrefix, session.RealmBiz)
	store.SetIdleTimeout(func(ctx context.Context) int {
		return appCfg.GetInt(ctx, appcfg.KeyIdleTimeoutSeconds, appcfg.DefaultIdleTimeoutSeconds)
	})
	store.SetMaxConcurrent(func(ctx context.Context) int {
		return appCfg.GetInt(ctx, appcfg.KeyMaxConcurrentSessions, appcfg.DefaultMaxConcurrentSessions)
	})
	capStore := captcha.NewStore(rdb,
		func(ctx context.Context) time.Duration {
			sec := appCfg.GetInt(ctx, appcfg.KeyCaptchaTTLSeconds, appcfg.DefaultCaptchaTTLSeconds)
			return time.Duration(sec) * time.Second
		},
		func(ctx context.Context) int {
			return appCfg.GetInt(ctx, appcfg.KeyCaptchaLength, appcfg.DefaultCaptchaLength)
		},
		captcha.PortalKeyPrefix,
	)

	authMw := middleware.NewAuthMiddleware(store, func(userId string) (middleware.UserAccess, error) {
		uid, _ := idconvert.ParseID(userId)
		u, err := bizRepo.FindById(context.Background(), uid)
		if err != nil {
			return middleware.UserAccess{}, err
		}
		return middleware.UserAccess{Status: u.Status, LockedUntil: u.LockedUntil}, nil
	})

	operMw := middleware.NewOperLogMiddleware(func(row *audit.OperLog) {
		if row == nil {
			return
		}
		if err := auditRepo.CreateOperLog(context.Background(), row); err != nil {
			logx.Errorf("write oper log: %v", err)
		}
	})

	period := c.RateLimit.PeriodSeconds
	if period <= 0 {
		period = 60
	}
	loginQ := c.RateLimit.LoginQuota
	if loginQ <= 0 {
		loginQ = 20
	}
	captchaQ := c.RateLimit.CaptchaQuota
	if captchaQ <= 0 {
		captchaQ = 60
	}
	pkQ := c.RateLimit.PublicKeyQuota
	if pkQ <= 0 {
		pkQ = 60
	}
	rateMw := middleware.NewRateLimitMiddleware(
		limit.NewPeriodLimit(period, loginQ, rdb, "portal:rl:login:"),
		limit.NewPeriodLimit(period, captchaQ, rdb, "portal:rl:captcha:"),
		limit.NewPeriodLimit(period, pkQ, rdb, "portal:rl:pubkey:"),
	)

	return &ServiceContext{
		Config:       c,
		Auth:         authMw.Handle,
		OperLog:      operMw.Handle,
		RateLimit:    rateMw.Handle,
		SessionStore: store,
		CaptchaStore: capStore,
		AppConfig:    appCfg,
		PwdCipher:    pwdc,
		DB:           db,
		BizUser:      bizRepo,
		Audit:        auditRepo,
	}
}
