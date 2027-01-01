// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package similarity

import (
	"context"

	"github.com/jiangbyte/acoj/common/convert"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/reqctx"
	"github.com/jiangbyte/acoj/service/system/api/internal/perm"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
	"github.com/jiangbyte/acoj/service/system/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ContestSimilarityStatusLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewContestSimilarityStatusLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ContestSimilarityStatusLogic {
	return &ContestSimilarityStatusLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

/**
 * 查询查重批次进度；默认最新批次，并返回近期历史列表。
 */
func (l *ContestSimilarityStatusLogic) ContestSimilarityStatus(req *types.OjContestSimilarityStatusReq) (*types.OjContestSimilarityStatusResp, error) {
	// 1. 权限与竞赛
	if err := l.svcCtx.RbacGuard.Require(l.ctx, reqctx.UserId(l.ctx), perm.OjContestUpdate); err != nil {
		return nil, err
	}
	cid, err := convert.ParseID(req.ContestId)
	if err != nil || cid == 0 {
		return nil, errorx.New(400, "竞赛 ID 无效")
	}
	c, err := l.svcCtx.OjRepo.FindContestById(l.ctx, cid)
	if err != nil || c == nil {
		return nil, errorx.New(404, "竞赛不存在")
	}

	// 2. 近期批次
	recent, err := l.svcCtx.OjRepo.ListRecentSimilarityBatches(l.ctx, cid, 20)
	if err != nil {
		return nil, err
	}
	briefs := make([]types.OjContestSimilarityBatchBrief, 0, len(recent))
	for i := range recent {
		briefs = append(briefs, mapBatchBrief(&recent[i]))
	}

	// 3. 定位目标批次（指定或最新）
	var batchID uint64
	if req.BatchId != "" {
		batchID, err = convert.ParseID(req.BatchId)
		if err != nil || batchID == 0 {
			return nil, errorx.New(400, "批次 ID 无效")
		}
	}
	var brief types.OjContestSimilarityBatchBrief
	if batchID > 0 {
		b, err := l.svcCtx.OjRepo.FindSimilarityBatchById(l.ctx, batchID)
		if err != nil {
			return nil, err
		}
		if b == nil || b.ContestId != cid {
			return nil, errorx.New(404, "批次不存在")
		}
		brief = mapBatchBrief(b)
	} else if len(recent) > 0 {
		brief = mapBatchBrief(&recent[0])
		batchID = recent[0].Id
	}

	letters := make([]types.OjContestSimilarityDeadLetter, 0)
	if brief.RunFailed != "" && brief.RunFailed != "0" {
		rows, err := l.svcCtx.OjRepo.SimilarityDeadLetters(l.ctx, batchID)
		if err != nil {
			return nil, err
		}
		for _, v := range rows {
			letters = append(letters, types.OjContestSimilarityDeadLetter{JobId: v.JobId, ProblemId: convert.FormatID(v.ProblemId), Language: v.Language, Attempts: v.Attempts})
		}
	}
	return &types.OjContestSimilarityStatusResp{DeadLetters: letters,
		Batch:   brief,
		Batches: briefs,
	}, nil
}
