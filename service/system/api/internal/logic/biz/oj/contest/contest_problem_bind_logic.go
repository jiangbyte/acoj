package contest

import (
	"context"
	"github.com/jiangbyte/acoj/common/convert"
	"strconv"
	"strings"

	"github.com/jiangbyte/acoj/common/authctx"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/idconvert"
	ojmodel "github.com/jiangbyte/acoj/common/oj"
	"github.com/jiangbyte/acoj/common/operlog"
	"github.com/jiangbyte/acoj/common/perm"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
	"github.com/jiangbyte/acoj/service/system/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ContestProblemBindLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewContestProblemBindLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ContestProblemBindLogic {
	return &ContestProblemBindLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

/**
 * 全量绑定竞赛题目。
 */
func (l *ContestProblemBindLogic) ContestProblemBind(req *types.ContestProblemBindReq) error {
	// 1. 权限与竞赛
	if err := l.svcCtx.RbacGuard.Require(l.ctx, authctx.UserId(l.ctx), perm.OjContestProblemBind); err != nil {
		return err
	}
	cid, err := idconvert.ParseID(req.ContestId)
	if err != nil || cid == 0 {
		return errorx.New(400, "竞赛 ID 无效")
	}
	c, err := l.svcCtx.OjRepo.FindContestById(l.ctx, cid)
	if err != nil || c == nil {
		return errorx.New(404, "竞赛不存在")
	}
	if c.Status == ojmodel.ContestStatusEnded {
		return errorx.New(400, "已结束竞赛不可改题")
	}

	// 2. 校验题号唯一、题目存在
	seenLabel := map[string]struct{}{}
	seenPid := map[uint64]struct{}{}
	pids := make([]uint64, 0, len(req.Problems))
	rows := make([]ojmodel.ContestProblem, 0, len(req.Problems))
	for i, it := range req.Problems {
		pid, e := idconvert.ParseID(it.ProblemId)
		if e != nil || pid == 0 {
			return errorx.New(400, "题目 ID 无效")
		}
		label := strings.ToUpper(strings.TrimSpace(it.Label))
		if label == "" {
			return errorx.New(400, "题号字母不能为空")
		}
		if _, ok := seenLabel[label]; ok {
			return errorx.New(400, "题号重复："+label)
		}
		if _, ok := seenPid[pid]; ok {
			return errorx.New(400, "题目重复绑定")
		}
		seenLabel[label] = struct{}{}
		seenPid[pid] = struct{}{}
		pids = append(pids, pid)
		score, _ := convert.Int64FromStringDef(it.Score, 100)
		sort, _ := convert.Int64FromStringDef(it.Sort, int64(i))
		rows = append(rows, ojmodel.ContestProblem{
			ContestId: cid,
			ProblemId: pid,
			Label:     label,
			Score:     score,
			Sort:      sort,
		})
	}
	if len(pids) > 0 {
		brief, e := l.svcCtx.OjRepo.MapProblemsBriefByIds(l.ctx, pids)
		if e != nil {
			return e
		}
		for _, pid := range pids {
			if _, ok := brief[pid]; !ok {
				return errorx.New(400, "题目不存在："+idconvert.FormatID(pid))
			}
		}
	}

	// 3. 事务替换
	if err := l.svcCtx.OjRepo.ReplaceContestProblems(l.ctx, cid, rows); err != nil {
		return err
	}
	operlog.SetSummary(l.ctx, "竞赛组题「"+c.Title+"」共 "+strconv.Itoa(len(rows))+" 题")
	return nil
}
