package session

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jiangbyte/light-gozero/common/authctx"
	"github.com/jiangbyte/light-gozero/common/convert"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/pageutil"
	"github.com/jiangbyte/light-gozero/common/perm"
	"github.com/jiangbyte/light-gozero/common/session"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"
)

type SessionPageLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSessionPageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SessionPageLogic {
	return &SessionPageLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

// SessionPage 按 realm 分页列出在线用户会话聚合。
func (l *SessionPageLogic) SessionPage(req *types.SessionPageReq) (resp *types.SessionPageResp, err error) {
	if err := l.svcCtx.RbacGuard.Require(l.ctx, authctx.UserId(l.ctx), perm.SystemSessionPage); err != nil {
		return nil, err
	}
	store, realm, err := pickStore(l.svcCtx, req.Realm)
	if err != nil {
		return nil, err
	}
	page, pageSize, err := pageutil.Parse(req.Page, req.PageSize)
	if err != nil {
		return nil, err
	}

	// 1. 扫描该端全部在线用户
	users, err := store.ScanOnlineUsers(l.ctx)
	if err != nil {
		return nil, err
	}
	// 2. 可选用户名过滤（包含匹配）
	kw := strings.TrimSpace(req.Username)
	if kw != "" {
		filtered := make([]session.OnlineUser, 0, len(users))
		for _, u := range users {
			if strings.Contains(u.Username, kw) || strings.Contains(u.Nickname, kw) {
				filtered = append(filtered, u)
			}
		}
		users = filtered
	}
	// 3. 按最近登录倒序
	sort.Slice(users, func(i, j int) bool {
		return users[i].LoginAt > users[j].LoginAt
	})

	total := int64(len(users))
	offset := pageutil.Offset(page, pageSize)
	if offset > len(users) {
		offset = len(users)
	}
	end := offset + pageSize
	if end > len(users) {
		end = len(users)
	}
	slice := users[offset:end]

	items := make([]types.SessionItem, 0, len(slice))
	for _, u := range slice {
		items = append(items, types.SessionItem{
			UserId:     u.UserId,
			Username:   u.Username,
			Nickname:   u.Nickname,
			Ip:         u.Ip,
			Location:   "-",
			LoginAt:    formatLoginAt(u.LoginAt),
			TokenCount: convert.Int64ToString(int64(u.TokenCount)),
			Realm:      realm,
		})
	}
	return &types.SessionPageResp{
		Items: items, Page: convert.Int64ToString(int64(page)), PageSize: convert.Int64ToString(int64(pageSize)),
		Total: convert.Int64ToString(total),
	}, nil
}

func pickStore(svcCtx *svc.ServiceContext, realm string) (*session.Store, string, error) {
	switch strings.TrimSpace(realm) {
	case session.RealmAdmin, "":
		return svcCtx.SessionStore, session.RealmAdmin, nil
	case session.RealmBiz:
		return svcCtx.PortalStore, session.RealmBiz, nil
	default:
		return nil, "", errorx.New(400, "realm 仅支持 admin 或 biz")
	}
}

func formatLoginAt(unix int64) string {
	if unix <= 0 {
		return ""
	}
	return time.Unix(unix, 0).Format("2006-01-02 15:04:05")
}
