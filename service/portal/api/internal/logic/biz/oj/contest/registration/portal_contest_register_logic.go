package registration

import (
	"context"
	"strings"
	"time"

	"github.com/jiangbyte/acoj/common/authctx"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/idconvert"
	ojmodel "github.com/jiangbyte/acoj/common/oj"
	"github.com/jiangbyte/acoj/service/portal/api/internal/svc"
	"github.com/jiangbyte/acoj/service/portal/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type PortalContestRegisterLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPortalContestRegisterLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PortalContestRegisterLogic {
	return &PortalContestRegisterLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

/**
 * 门户报名竞赛：私有赛禁止自助报名；公开+密码须校验竞赛密码。
 */
func (l *PortalContestRegisterLogic) PortalContestRegister(req *types.PortalContestRegisterReq) error {
	// 1. 登录与竞赛存在性
	uid, err := idconvert.ParseID(authctx.UserId(l.ctx))
	if err != nil || uid == 0 {
		return errorx.New(401, "请先登录")
	}
	cid, err := idconvert.ParseID(req.ContestId)
	if err != nil || cid == 0 {
		return errorx.New(400, "竞赛 ID 无效")
	}
	c, err := l.svcCtx.OjRepo.FindContestById(l.ctx, cid)
	if err != nil || c == nil || c.Status == ojmodel.ContestStatusDraft {
		return errorx.New(404, "竞赛不存在")
	}
	phase := ojmodel.ContestPhase(c, time.Now())
	if phase == "ended" {
		return errorx.New(400, "竞赛已结束，无法报名")
	}

	// 2. 私有赛仅邀请进入，禁止门户自助报名
	if c.Visibility == ojmodel.ContestVisibilityPrivate {
		return errorx.New(403, "私有竞赛仅限邀请")
	}

	// 3. 公开+密码：校验竞赛密码（与登录 token 无关）
	if c.RegisterType == ojmodel.ContestRegisterPassword {
		if strings.TrimSpace(req.Password) == "" {
			return errorx.New(400, "请输入竞赛密码")
		}
		if strings.TrimSpace(req.Password) != c.RegisterPassword {
			return errorx.New(400, "竞赛密码错误")
		}
	}

	// 4. 幂等报名
	exist, err := l.svcCtx.OjRepo.FindContestRegistration(l.ctx, cid, uid)
	if err != nil {
		return err
	}
	if exist != nil {
		return nil
	}
	return l.svcCtx.OjRepo.CreateContestRegistration(l.ctx, &ojmodel.ContestRegistration{
		ContestId: cid,
		UserId:    uid,
	})
}
