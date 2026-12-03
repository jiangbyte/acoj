package registration

import (
	"context"
	"fmt"
	"strconv"

	"github.com/jiangbyte/acoj/common/authctx"
	"github.com/jiangbyte/acoj/common/batchutil"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/idconvert"
	"github.com/jiangbyte/acoj/common/operlog"
	"github.com/jiangbyte/acoj/common/perm"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
	"github.com/jiangbyte/acoj/service/system/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ContestInviteLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewContestInviteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ContestInviteLogic {
	return &ContestInviteLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

/**
 * 管理端邀请门户用户参赛：邀请即报名，幂等写入。
 */
func (l *ContestInviteLogic) ContestInvite(req *types.ContestInviteReq) (*types.ContestInviteResp, error) {
	// 1. 权限与竞赛
	if err := l.svcCtx.RbacGuard.Require(l.ctx, authctx.UserId(l.ctx), perm.OjContestRegistration); err != nil {
		return nil, err
	}
	cid, err := idconvert.ParseID(req.ContestId)
	if err != nil || cid == 0 {
		return nil, errorx.New(400, "竞赛 ID 无效")
	}
	c, err := l.svcCtx.OjRepo.FindContestById(l.ctx, cid)
	if err != nil || c == nil {
		return nil, errorx.New(404, "竞赛不存在")
	}

	// 2. 解析用户 ID 并截断批量上限
	rawIDs, err := batchutil.CapRequestIDs(req.UserIds)
	if err != nil {
		return nil, err
	}
	if len(rawIDs) == 0 {
		return nil, errorx.New(400, "请选择用户")
	}
	uids := make([]uint64, 0, len(rawIDs))
	for _, sid := range rawIDs {
		id, e := idconvert.ParseID(sid)
		if e != nil || id == 0 {
			continue
		}
		uids = append(uids, id)
	}
	uids = batchutil.UniqueUint64s(uids)
	if len(uids) == 0 {
		return nil, errorx.New(400, "用户 ID 无效")
	}

	// 3. 校验均为存在的门户用户，禁止邀请幽灵 ID
	users, err := l.svcCtx.Repo.BizUser.ListByIds(l.ctx, uids)
	if err != nil {
		return nil, err
	}
	if len(users) != len(uids) {
		return nil, errorx.New(400, "存在无效门户用户")
	}

	// 4. 幂等批量报名
	n, err := l.svcCtx.OjRepo.CreateContestRegistrations(l.ctx, cid, uids)
	if err != nil {
		return nil, err
	}
	operlog.SetSummary(l.ctx, fmt.Sprintf("邀请参赛「%s」新增 %d 人", c.Title, n))
	return &types.ContestInviteResp{Invited: strconv.Itoa(n)}, nil
}
