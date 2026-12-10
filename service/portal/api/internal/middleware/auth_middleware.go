package middleware

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/jiangbyte/acoj/common/authctx"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/reqmeta"
	"github.com/jiangbyte/acoj/common/session"
	"github.com/zeromicro/go-zero/rest/httpx"
	"gorm.io/gorm"
)

// UserAccess 鉴权时加载的账号访问态。
type UserAccess struct {
	Status      int64
	LockedUntil *time.Time
	AuthVersion uint64
}

// UserAccessLoader 按用户 ID 加载启用状态、锁定截止时间与认证代际。
type UserAccessLoader func(ctx context.Context, userId string) (UserAccess, error)

// BoolProvider 按请求读取动态布尔配置。
type BoolProvider func(ctx context.Context) bool

type AuthMiddleware struct {
	store    *session.Store
	loader   UserAccessLoader
	bindIPFn BoolProvider
	bindUAFn BoolProvider
}

func NewAuthMiddleware(store *session.Store, loader UserAccessLoader) *AuthMiddleware {
	return &AuthMiddleware{store: store, loader: loader}
}

func (m *AuthMiddleware) SetBindIPProvider(fn BoolProvider) { m.bindIPFn = fn }
func (m *AuthMiddleware) SetBindUAProvider(fn BoolProvider) { m.bindUAFn = fn }

// Handle 校验 portal token、biz_user 启用/锁定、会话绑定，并拦截强制改密非白名单请求。
func (m *AuthMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	return m.handle(next, true)
}

// HandleOptional 有合法 token 则写入 authctx；无 token / 非法则当游客放行（用于公开评测列表 mine 过滤）。
func (m *AuthMiddleware) HandleOptional(next http.HandlerFunc) http.HandlerFunc {
	return m.handle(next, false)
}

func (m *AuthMiddleware) handle(next http.HandlerFunc, required bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 1. 读取原始 Authorization，拒绝 Bearer 前缀
		raw := strings.TrimSpace(r.Header.Get("Authorization"))
		if raw == "" || strings.HasPrefix(raw, "Bearer ") || strings.HasPrefix(strings.ToLower(raw), "bearer ") {
			if required {
				httpx.ErrorCtx(r.Context(), w, errorx.New(401, "未登录或登录已失效"))
				return
			}
			next(w, r)
			return
		}
		// 2. Redis 查 portal 会话
		info, err := m.store.Get(r.Context(), raw)
		if err != nil || info == nil {
			if required {
				httpx.ErrorCtx(r.Context(), w, errorx.New(401, "未登录或登录已失效"))
				return
			}
			next(w, r)
			return
		}
		// 3. 校验 biz_user 仍启用且未锁定；基础设施错误不吊销会话
		if m.loader != nil {
			access, err := m.loader(r.Context(), info.UserId)
			if err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					_ = m.store.Delete(r.Context(), raw, info.UserId)
					httpx.ErrorCtx(r.Context(), w, errorx.New(401, "未登录或登录已失效"))
					return
				}
				httpx.ErrorCtx(r.Context(), w, errorx.New(503, "服务暂时不可用"))
				return
			}
			now := time.Now()
			locked := access.LockedUntil != nil && access.LockedUntil.After(now)
			if access.Status != 1 || locked || access.AuthVersion != info.AuthVersion {
				_ = m.store.Delete(r.Context(), raw, info.UserId)
				if required {
					httpx.ErrorCtx(r.Context(), w, errorx.New(401, "未登录或登录已失效"))
					return
				}
				next(w, r)
				return
			}
		}
		// 4. 会话 IP/UA 绑定
		if !m.checkBinding(r, info) {
			_ = m.store.Delete(r.Context(), raw, info.UserId)
			if required {
				httpx.ErrorCtx(r.Context(), w, errorx.New(401, "会话环境变更，请重新登录"))
				return
			}
			next(w, r)
			return
		}
		// 5. 强制改密：可选鉴权场景不拦公开读；强制鉴权仍走白名单
		if required && info.MustChangePassword && !session.AllowWhenMustChange(r.URL.Path) {
			httpx.ErrorCtx(r.Context(), w, errorx.New(403, "请先修改密码"))
			return
		}
		// 6. 写入 authctx
		ctx := authctx.WithSession(r.Context(), authctx.Session{
			UserId:             info.UserId,
			Username:           info.Username,
			OrgId:              info.OrgId,
			Token:              raw,
			MustChangePassword: info.MustChangePassword,
		})
		next(w, r.WithContext(ctx))
	}
}

func (m *AuthMiddleware) checkBinding(r *http.Request, info *session.Info) bool {
	if m.bindIPFn != nil && m.bindIPFn(r.Context()) {
		if reqIP := reqmeta.ClientIP(r.Context()); reqIP != "" && info.Ip != "" && reqIP != info.Ip {
			return false
		}
	}
	if m.bindUAFn != nil && m.bindUAFn(r.Context()) {
		if reqUA := reqmeta.UserAgent(r.Context()); reqUA != "" && info.UserAgent != "" && reqUA != info.UserAgent {
			return false
		}
	}
	return true
}
