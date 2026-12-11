// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package similarity

import (
	"context"
	"strconv"

	ojmodel "github.com/jiangbyte/acoj/common/biz/oj"
	"github.com/jiangbyte/acoj/common/convert"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/reqctx"
	"github.com/jiangbyte/acoj/service/system/api/internal/perm"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
	"github.com/jiangbyte/acoj/service/system/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ContestSimilarityPairDetailLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewContestSimilarityPairDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ContestSimilarityPairDetailLogic {
	return &ContestSimilarityPairDetailLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

/**
 * 可疑对详情：双方源码 + matches 行号，供双栏对比高亮。
 */
func (l *ContestSimilarityPairDetailLogic) ContestSimilarityPairDetail(req *types.OjContestSimilarityPairDetailReq) (*types.OjContestSimilarityPairDetailResp, error) {
	// 1. 权限与参数
	if err := l.svcCtx.RbacGuard.Require(l.ctx, reqctx.UserId(l.ctx), perm.OjContestUpdate); err != nil {
		return nil, err
	}
	cid, err := convert.ParseID(req.ContestId)
	if err != nil || cid == 0 {
		return nil, errorx.New(400, "竞赛 ID 无效")
	}
	bid, err := convert.ParseID(req.BatchId)
	if err != nil || bid == 0 {
		return nil, errorx.New(400, "批次 ID 无效")
	}
	pid, err := convert.ParseID(req.ProblemId)
	if err != nil || pid == 0 {
		return nil, errorx.New(400, "题目 ID 无效")
	}
	lang := ojmodel.MapSimilarityEngineLanguage(req.Language)
	if lang == "" {
		lang = req.Language
	}
	subA, err := convert.ParseID(req.SubmissionAId)
	if err != nil || subA == 0 {
		return nil, errorx.New(400, "提交 A 无效")
	}
	subB, err := convert.ParseID(req.SubmissionBId)
	if err != nil || subB == 0 {
		return nil, errorx.New(400, "提交 B 无效")
	}

	batch, err := l.svcCtx.OjRepo.FindSimilarityBatchById(l.ctx, bid)
	if err != nil {
		return nil, err
	}
	if batch == nil || batch.ContestId != cid {
		return nil, errorx.New(404, "批次不存在")
	}
	run, err := l.svcCtx.OjRepo.FindSimilarityRun(l.ctx, bid, pid, lang)
	if err != nil {
		return nil, err
	}
	if run == nil || run.Status != ojmodel.SimilarityStatusDone || run.ResultDir == "" {
		return nil, errorx.New(404, "比对结果不存在")
	}

	// 2. 读本地 pairs / manifest
	pairs, err := ojmodel.ReadSimilarityPairs(run.ResultDir)
	if err != nil {
		return nil, err
	}
	aStr := convert.FormatID(subA)
	bStr := convert.FormatID(subB)
	var hit *ojmodel.SimilarityPair
	for i := range pairs {
		p := &pairs[i]
		if (p.A == aStr && p.B == bStr) || (p.A == bStr && p.B == aStr) {
			hit = p
			break
		}
	}
	if hit == nil {
		return nil, errorx.New(404, "可疑对不存在")
	}
	manifest, err := ojmodel.ReadSimilarityManifest(run.ResultDir)
	if err != nil {
		return nil, err
	}
	sourceA := ojmodel.ManifestSource(manifest, aStr)
	sourceB := ojmodel.ManifestSource(manifest, bStr)
	// pairs 里 a/b 顺序可能与请求相反，高亮行号需对齐到请求的 A/B
	swapped := hit.A == bStr && hit.B == aStr

	// 3. 用户信息
	ownerMap, err := l.svcCtx.OjRepo.MapSubmissionUserIds(l.ctx, []uint64{subA, subB})
	if err != nil {
		return nil, err
	}
	ua, ub := ownerMap[subA], ownerMap[subB]
	users, err := l.svcCtx.Repo.BizUser.ListByIds(l.ctx, []uint64{ua, ub})
	if err != nil {
		return nil, err
	}
	umap := make(map[uint64]struct{ Username, Nickname string }, len(users))
	for _, u := range users {
		umap[u.Id] = struct{ Username, Nickname string }{u.Username, u.Nickname}
	}
	cp, _ := l.svcCtx.OjRepo.FindContestProblem(l.ctx, cid, pid)
	label := ""
	if cp != nil {
		label = cp.Label
	}

	matches := make([]types.OjContestSimilarityMatchSpan, 0, len(hit.Matches))
	for _, m := range hit.Matches {
		aStart, aEnd, bStart, bEnd := m.AStartLine, m.AEndLine, m.BStartLine, m.BEndLine
		if swapped {
			aStart, aEnd, bStart, bEnd = m.BStartLine, m.BEndLine, m.AStartLine, m.AEndLine
		}
		matches = append(matches, types.OjContestSimilarityMatchSpan{
			AStartLine: strconv.Itoa(aStart),
			AEndLine:   strconv.Itoa(aEnd),
			BStartLine: strconv.Itoa(bStart),
			BEndLine:   strconv.Itoa(bEnd),
			Length:     strconv.Itoa(m.Length),
		})
	}

	resp := &types.OjContestSimilarityPairDetailResp{
		ProblemId:  convert.FormatID(pid),
		Label:      label,
		Language:   run.Language,
		Similarity: formatSimilarity(hit.Similarity),
		UserAId:    convert.FormatID(ua),
		UserBId:    convert.FormatID(ub),
		SourceA:    sourceA,
		SourceB:    sourceB,
		Matches:    matches,
	}
	if u, ok := umap[ua]; ok {
		resp.UserAUsername = u.Username
		resp.UserANickname = u.Nickname
	}
	if u, ok := umap[ub]; ok {
		resp.UserBUsername = u.Username
		resp.UserBNickname = u.Nickname
	}
	return resp, nil
}
