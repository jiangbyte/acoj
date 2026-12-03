// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package similarity

import (
	"context"
	"sort"
	"strconv"

	"github.com/jiangbyte/acoj/common/authctx"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/idconvert"
	ojmodel "github.com/jiangbyte/acoj/common/oj"
	"github.com/jiangbyte/acoj/common/pageutil"
	"github.com/jiangbyte/acoj/common/perm"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
	"github.com/jiangbyte/acoj/service/system/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ContestSimilarityReportPageLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewContestSimilarityReportPageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ContestSimilarityReportPageLogic {
	return &ContestSimilarityReportPageLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

/**
 * 可疑对报告分页：合并本地 pairs，按相似度降序。
 */
func (l *ContestSimilarityReportPageLogic) ContestSimilarityReportPage(req *types.ContestSimilarityReportPageReq) (*types.ContestSimilarityReportPageResp, error) {
	// 1. 权限与分页
	if err := l.svcCtx.RbacGuard.Require(l.ctx, authctx.UserId(l.ctx), perm.OjContestUpdate); err != nil {
		return nil, err
	}
	page, pageSize, err := pageutil.Parse(req.Page, req.PageSize)
	if err != nil {
		return nil, errorx.New(400, "分页参数无效")
	}
	cid, err := idconvert.ParseID(req.ContestId)
	if err != nil || cid == 0 {
		return nil, errorx.New(400, "竞赛 ID 无效")
	}
	c, err := l.svcCtx.OjRepo.FindContestById(l.ctx, cid)
	if err != nil || c == nil {
		return nil, errorx.New(404, "竞赛不存在")
	}

	// 2. 定位批次
	batch, err := resolveSimilarityBatch(l.ctx, l.svcCtx, cid, req.BatchId)
	if err != nil {
		return nil, err
	}
	empty := &types.ContestSimilarityReportPageResp{
		Items:    []types.ContestSimilarityReportItem{},
		Page:     strconv.Itoa(page),
		PageSize: strconv.Itoa(pageSize),
		Total:    "0",
	}
	if batch == nil {
		return empty, nil
	}

	var problemFilter uint64
	if req.ProblemId != "" {
		problemFilter, err = idconvert.ParseID(req.ProblemId)
		if err != nil {
			return nil, errorx.New(400, "题目 ID 无效")
		}
	}
	minSim := 0.0
	if req.MinSimilarity != "" {
		minSim, err = strconv.ParseFloat(req.MinSimilarity, 64)
		if err != nil || minSim < 0 {
			return nil, errorx.New(400, "最低相似度无效")
		}
	}

	// 3. 合并本地 pairs
	pairs, err := loadBatchReportPairs(l.ctx, l.svcCtx, batch, problemFilter, minSim)
	if err != nil {
		return nil, err
	}
	sort.Slice(pairs, func(i, j int) bool {
		if pairs[i].Similarity == pairs[j].Similarity {
			if pairs[i].ProblemId == pairs[j].ProblemId {
				return pairs[i].SubmissionAId < pairs[j].SubmissionAId
			}
			return pairs[i].ProblemId < pairs[j].ProblemId
		}
		return pairs[i].Similarity > pairs[j].Similarity
	})

	total := len(pairs)
	start := (page - 1) * pageSize
	if start > total {
		start = total
	}
	end := start + pageSize
	if end > total {
		end = total
	}
	slice := pairs[start:end]

	// 4. 批量补用户信息
	subIDs := make([]uint64, 0, len(slice)*2)
	for _, p := range slice {
		subIDs = append(subIDs, p.SubmissionAId, p.SubmissionBId)
	}
	ownerMap, err := l.svcCtx.OjRepo.MapSubmissionUserIds(l.ctx, subIDs)
	if err != nil {
		return nil, err
	}
	uids := make([]uint64, 0, len(ownerMap))
	for _, uid := range ownerMap {
		uids = append(uids, uid)
	}
	users, err := l.svcCtx.Repo.BizUser.ListByIds(l.ctx, uids)
	if err != nil {
		return nil, err
	}
	umap := make(map[uint64]struct{ Username, Nickname string }, len(users))
	for _, u := range users {
		umap[u.Id] = struct{ Username, Nickname string }{u.Username, u.Nickname}
	}

	items := make([]types.ContestSimilarityReportItem, 0, len(slice))
	for _, p := range slice {
		ua := ownerMap[p.SubmissionAId]
		ub := ownerMap[p.SubmissionBId]
		it := types.ContestSimilarityReportItem{
			ProblemId:     idconvert.FormatID(p.ProblemId),
			Label:         p.Label,
			Language:      p.Language,
			Similarity:    formatSimilarity(p.Similarity),
			UserAId:       idconvert.FormatID(ua),
			UserBId:       idconvert.FormatID(ub),
			SubmissionAId: idconvert.FormatID(p.SubmissionAId),
			SubmissionBId: idconvert.FormatID(p.SubmissionBId),
		}
		if u, ok := umap[ua]; ok {
			it.UserAUsername = u.Username
			it.UserANickname = u.Nickname
		}
		if u, ok := umap[ub]; ok {
			it.UserBUsername = u.Username
			it.UserBNickname = u.Nickname
		}
		items = append(items, it)
	}
	return &types.ContestSimilarityReportPageResp{
		Items:    items,
		Page:     strconv.Itoa(page),
		PageSize: strconv.Itoa(pageSize),
		Total:    strconv.Itoa(total),
	}, nil
}

func resolveSimilarityBatch(ctx context.Context, svcCtx *svc.ServiceContext, contestID uint64, batchIDStr string) (*ojmodel.ContestSimilarityBatch, error) {
	if batchIDStr != "" {
		bid, err := idconvert.ParseID(batchIDStr)
		if err != nil || bid == 0 {
			return nil, errorx.New(400, "批次 ID 无效")
		}
		b, err := svcCtx.OjRepo.FindSimilarityBatchById(ctx, bid)
		if err != nil {
			return nil, err
		}
		if b == nil || b.ContestId != contestID {
			return nil, errorx.New(404, "批次不存在")
		}
		return b, nil
	}
	return svcCtx.OjRepo.FindLatestSimilarityBatch(ctx, contestID)
}
