package session

import (
	"context"
	"strings"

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

	// 1. Redis 索引分页（禁止全量 Peek token 后再内存截断）
	offset := pageutil.Offset(page, pageSize)
	users, total, err := store.PageOnlineUsers(l.ctx, offset, pageSize, strings.TrimSpace(req.Username))
	if err != nil {
		return nil, err
	}

	// 2. 组装当前页
	items := make([]types.SessionItem, 0, len(users))
	for _, u := range users {
		items = append(items, types.SessionItem{
			UserId:     u.UserId,
			Username:   u.Username,
			Nickname:   u.Nickname,
			Ip:         u.Ip,
			Location:   "-",
			LoginAt:    convert.UnixToString(u.LoginAt),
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
