package svc

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jiangbyte/acoj/common/appcfg"
	"github.com/jiangbyte/acoj/common/auditoutbox"
	"github.com/jiangbyte/acoj/common/captcha"
	"github.com/jiangbyte/acoj/common/idconvert"
	"github.com/jiangbyte/acoj/common/notify"
	"github.com/jiangbyte/acoj/common/oj"
	"github.com/jiangbyte/acoj/common/oj/casesync"
	"github.com/jiangbyte/acoj/common/otp"
	"github.com/jiangbyte/acoj/common/pwdcipher"
	"github.com/jiangbyte/acoj/common/reauth"
	"github.com/jiangbyte/acoj/common/sandbox"
	"github.com/jiangbyte/acoj/common/session"
	"github.com/jiangbyte/acoj/common/storage"
	"github.com/jiangbyte/acoj/service/portal/api/internal/config"
	"github.com/jiangbyte/acoj/service/portal/api/internal/middleware"
	"github.com/jiangbyte/acoj/service/portal/api/internal/model/audit"
	bizfile "github.com/jiangbyte/acoj/service/portal/api/internal/model/biz/file"
	bizuser "github.com/jiangbyte/acoj/service/portal/api/internal/model/biz/user"
	sysconfig "github.com/jiangbyte/acoj/service/portal/api/internal/model/config"
	"github.com/jiangbyte/acoj/service/portal/api/internal/model/dict"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/rest"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type ServiceContext struct {
	Config          config.Config
	Auth            rest.Middleware
	AuthOptional    rest.Middleware
	OperLog         rest.Middleware
	RateLimit       rest.Middleware
	SessionStore    *session.Store
	CaptchaStore    *captcha.Store
	OtpStore        *otp.Store
	ReauthStore     *reauth.Store
	Notifier        *notify.Multi
	AppConfig       *appcfg.Service
	PwdCipher       *pwdcipher.Cipher
	DB              *gorm.DB
	BizUser         *bizuser.Repo
	BizFile         *bizfile.Repo
	Dict            *dict.Repo
	Audit           *audit.Repo
	OjRepo          *oj.Repo
	CaseSyncer      *casesync.Syncer
	Sandbox         *sandbox.Client
	FileStore       *storage.Manager
	stopStorageGC   func()
	stopAuditWorker func()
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
	ojRepo := oj.NewRepo(db)
	cfgRepo := sysconfig.NewRepo(db)
	dictRepo := dict.NewRepo(db)
	auditRepo := audit.NewRepo(db)
	auditQueue := auditoutbox.New(db)
	stopAuditWorker := auditQueue.Start(func(ctx context.Context, event *auditoutbox.Event) error {
		return auditRepo.CreateOperLog(ctx, &audit.OperLog{
			UserId: event.UserId, Username: event.Username, Module: event.Module,
			Action: event.Action, Method: event.Method, Path: event.Path, ReqBody: event.ReqBody,
			Ip: event.Ip, LatencyMs: event.LatencyMs, Result: event.Result, Message: event.Message,
			CreatedAt: event.CreatedAt,
		})
	})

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
	otpStore := otp.NewStore(rdb, otp.PortalKeyPrefix,
		func(ctx context.Context) int {
			return appCfg.GetInt(ctx, appcfg.KeyOtpEmailTTLSeconds, appcfg.DefaultOtpEmailTTLSeconds)
		},
		func(ctx context.Context) int {
			return appCfg.GetInt(ctx, appcfg.KeyOtpEmailLength, appcfg.DefaultOtpEmailLength)
		},
		func(ctx context.Context) int {
			return appCfg.GetInt(ctx, appcfg.KeyOtpSendIntervalSeconds, appcfg.DefaultOtpSendIntervalSeconds)
		},
	)
	reauthStore := reauth.NewStore(rdb, reauth.PortalKeyPrefix, reauth.DefaultTTLSec)
	var mailSender notify.Sender = notify.NewLogSender()
	if c.Mail.Host != "" && c.Mail.From != "" {
		mailSender = notify.NewSMTPSender(notify.SMTPConfig{
			Host: c.Mail.Host, Port: c.Mail.Port, Username: c.Mail.Username,
			Password: c.Mail.Password, From: c.Mail.From,
		})
	}
	notifier := notify.NewMulti(mailSender, notify.NewSMSStub())

	authMw := middleware.NewAuthMiddleware(store, func(ctx context.Context, userId string) (middleware.UserAccess, error) {
		uid, _ := idconvert.ParseID(userId)
		status, lockedUntil, authVersion, err := bizRepo.FindAccessById(ctx, uid)
		if err != nil {
			return middleware.UserAccess{}, err
		}
		return middleware.UserAccess{Status: status, LockedUntil: lockedUntil, AuthVersion: authVersion}, nil
	})
	authMw.SetBindIPProvider(func(ctx context.Context) bool {
		return appCfg.GetBool(ctx, appcfg.KeySessionBindIP, appcfg.DefaultSessionBindIP)
	})
	authMw.SetBindUAProvider(func(ctx context.Context) bool {
		return appCfg.GetBool(ctx, appcfg.KeySessionBindUA, appcfg.DefaultSessionBindUA)
	})

	operMw := middleware.NewOperLogMiddleware(func(ctx context.Context, row *audit.OperLog) {
		if row == nil {
			return
		}
		if err := auditRepo.CreateOperLog(ctx, row); err != nil {
			logx.WithContext(ctx).Errorf("write oper log: %v", err)
		}
	}, auditQueue)

	rateMw := middleware.NewRateLimitMiddleware(rdb, appCfg)

	// 4. 对象存储（与 system 共用 sys_config；公开路径走 portal 网关前缀）
	fileStore := storage.NewManager(appCfg, c.Storage.AllowInsecurePublicURL, "/api/v1/file/public", c.PwdCipher.PrivateKey, "/api/v1")
	if st, err := fileStore.Get(context.Background()); err != nil {
		panic(err)
	} else {
		fmt.Printf("Storage.Provider=%s AccessMode=%s\n", st.Provider(), st.AccessMode())
	}
	stopGC := fileStore.StartExpiredGC(15 * time.Minute)
	bizFileRepo := bizfile.NewRepo(db)

	testCaseRoot := c.Oj.TestCaseRoot
	if testCaseRoot == "" {
		testCaseRoot = "./data/acoj/cases"
	}
	st, _ := fileStore.Get(context.Background())
	caseSyncer := &casesync.Syncer{Repo: ojRepo, Store: st, TestCaseRoot: testCaseRoot}

	var sbClient *sandbox.Client
	if strings.TrimSpace(c.Sandbox.BaseURL) != "" {
		sbClient = sandbox.NewClient(sandbox.Config{
			BaseURL:   c.Sandbox.BaseURL,
			AccessKey: c.Sandbox.AccessKey,
			Secret:    c.Sandbox.Secret,
			Enabled:   c.Sandbox.AuthEnabled,
			Timeout:   time.Duration(c.Sandbox.TimeoutMs) * time.Millisecond,
		})
	}

	return &ServiceContext{
		Config:          c,
		Auth:            authMw.Handle,
		AuthOptional:    authMw.HandleOptional,
		OperLog:         operMw.Handle,
		RateLimit:       rateMw.Handle,
		SessionStore:    store,
		CaptchaStore:    capStore,
		OtpStore:        otpStore,
		ReauthStore:     reauthStore,
		Notifier:        notifier,
		AppConfig:       appCfg,
		PwdCipher:       pwdc,
		DB:              db,
		BizUser:         bizRepo,
		BizFile:         bizFileRepo,
		Dict:            dictRepo,
		Audit:           auditRepo,
		OjRepo:          ojRepo,
		CaseSyncer:      caseSyncer,
		Sandbox:         sbClient,
		FileStore:       fileStore,
		stopStorageGC:   stopGC,
		stopAuditWorker: stopAuditWorker,
	}
}

// Close 释放后台任务。
func (s *ServiceContext) Close() {
	if s != nil && s.stopStorageGC != nil {
		s.stopStorageGC()
	}
	if s != nil && s.stopAuditWorker != nil {
		s.stopAuditWorker()
	}
}
