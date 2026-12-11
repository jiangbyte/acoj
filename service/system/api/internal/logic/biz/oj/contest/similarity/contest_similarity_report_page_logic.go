// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package similarity

import (
	"context"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"

	ojmodel "github.com/jiangbyte/acoj/common/biz/oj"
	"github.com/jiangbyte/acoj/common/convert"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/paging"
	"github.com/jiangbyte/acoj/common/reqctx"
	"github.com/jiangbyte/acoj/service/system/api/internal/perm"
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
 * 可疑对报告：group_by=pair|cluster|cluster_pairs|stats。
 * pair/cluster/cluster_pairs 强制分页（page_size 上限 100）；stats 流式聚合，不走分页参数。
 */
func (l *ContestSimilarityReportPageLogic) ContestSimilarityReportPage(req *types.OjContestSimilarityReportPageReq) (*types.OjContestSimilarityReportPageResp, error) {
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

	groupBy := strings.ToLower(strings.TrimSpace(req.GroupBy))
	if groupBy == "" {
		groupBy = "pair"
	}
	if groupBy != "pair" && groupBy != "cluster" && groupBy != "cluster_pairs" && groupBy != "stats" {
		return nil, errorx.New(400, "group_by 仅支持 pair|cluster|cluster_pairs|stats")
	}

	// 2. pair/cluster/cluster_pairs 必须分页；stats 禁止用大 page 当 list，忽略分页参数
	page, pageSize := 1, 0
	if groupBy != "stats" {
		page, pageSize, err = paging.Parse(
			fallbackPage(req.Page, "1"),
			fallbackPage(req.PageSize, "20"),
		)
		if err != nil {
			return nil, errorx.New(400, "分页参数无效")
		}
	}

	// 3. 定位批次
	batch, err := resolveSimilarityBatch(l.ctx, l.svcCtx, cid, req.BatchId)
	if err != nil {
		return nil, err
	}
	empty := &types.OjContestSimilarityReportPageResp{
		Items:    []types.OjContestSimilarityReportItem{},
		Clusters: []types.OjContestSimilarityClusterItem{},
		Page:     strconv.Itoa(page),
		PageSize: strconv.Itoa(pageSize),
		Total:    "0",
		Stats:    emptySimilarityStats(),
	}
	if batch == nil {
		return empty, nil
	}

	var problemFilter uint64
	if req.ProblemId != "" {
		problemFilter, err = convert.ParseID(req.ProblemId)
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

	search := pairSearchFilter{
		UserA:    strings.TrimSpace(req.UserA),
		UserB:    strings.TrimSpace(req.UserB),
		Language: strings.TrimSpace(req.Language),
		SimOrder: parseSimOrder(req.SimOrder),
	}

	switch groupBy {
	case "stats":
		// 4a. 流式聚合：不缓存全量边、不要求分页
		stats, err := l.scanSimilarityStats(batch, problemFilter, minSim)
		if err != nil {
			return nil, err
		}
		return &types.OjContestSimilarityReportPageResp{
			Items:    []types.OjContestSimilarityReportItem{},
			Clusters: []types.OjContestSimilarityClusterItem{},
			Stats:    stats,
			Page:     "1",
			PageSize: "0",
			Total:    stats.PairCount,
		}, nil
	case "cluster":
		// 4b. 按团分页；列表不带对明细
		return l.pageSimilarityClusters(batch, problemFilter, minSim, page, pageSize)
	case "cluster_pairs":
		// 4c. 指定团内对分页（支持用户检索）
		return l.pageSimilarityClusterPairs(batch, problemFilter, minSim, req.ClusterKey, search, page, pageSize)
	default:
		// 4d. 对明细分页（支持用户/语言检索）
		return l.pageSimilarityPairs(batch, problemFilter, minSim, search, page, pageSize)
	}
}

// pairSearchFilter 明细检索：用户 A/B 模糊、语言精确、相似度全序方向。
type pairSearchFilter struct {
	UserA    string
	UserB    string
	Language string
	SimOrder string // asc|desc
}

func (f pairSearchFilter) isEmpty() bool {
	return f.UserA == "" && f.UserB == "" && f.Language == ""
}

func parseSimOrder(raw string) string {
	if strings.EqualFold(strings.TrimSpace(raw), "asc") {
		return "asc"
	}
	return "desc"
}

// matchUserKeyword 用户关键字匹配 ID / 用户名 / 昵称（大小写不敏感包含）。
func matchUserKeyword(keyword string, userID uint64, umap map[uint64]struct{ Username, Nickname string }) bool {
	kw := strings.TrimSpace(strings.ToLower(keyword))
	if kw == "" {
		return true
	}
	if convert.FormatID(userID) == kw {
		return true
	}
	u, ok := umap[userID]
	if !ok {
		return false
	}
	if strings.Contains(strings.ToLower(u.Username), kw) {
		return true
	}
	return strings.Contains(strings.ToLower(u.Nickname), kw)
}

func filterReportPairs(pairs []reportPairRow, umap map[uint64]struct{ Username, Nickname string }, f pairSearchFilter) []reportPairRow {
	if f.isEmpty() {
		return pairs
	}
	out := make([]reportPairRow, 0, len(pairs))
	lang := strings.ToLower(f.Language)
	for _, p := range pairs {
		if lang != "" && strings.ToLower(p.Language) != lang {
			continue
		}
		if !matchUserKeyword(f.UserA, p.UserAId, umap) {
			continue
		}
		if !matchUserKeyword(f.UserB, p.UserBId, umap) {
			continue
		}
		out = append(out, p)
	}
	return out
}

func paginatePairs(pairs []reportPairRow, page, pageSize int) (pageRows []reportPairRow, total int) {
	total = len(pairs)
	start := (page - 1) * pageSize
	if start > total {
		start = total
	}
	end := start + pageSize
	if end > total {
		end = total
	}
	return pairs[start:end], total
}

func fallbackPage(raw, def string) string {
	if strings.TrimSpace(raw) == "" {
		return def
	}
	return raw
}

func emptySimilarityStats() types.OjContestSimilarityStats {
	return types.OjContestSimilarityStats{
		PairCount:     "0",
		ClusterCount:  "0",
		MaxSimilarity: "0",
		HistBuckets:   []types.OjContestSimilarityHistBucket{},
		ProblemStats:  []types.OjContestSimilarityProblemStat{},
		SizeBuckets:   []types.OjContestSimilaritySizeBucket{},
	}
}

/**
 * 可疑对全序（对过滤后的全集排序，再分页）：
 * 相似度按 simOrder（desc|asc），其余键升序保证跨请求稳定。
 */
func sortReportPairs(pairs []reportPairRow, simOrder string) {
	asc := strings.EqualFold(simOrder, "asc")
	sort.SliceStable(pairs, func(i, j int) bool {
		a, b := pairs[i], pairs[j]
		if a.Similarity != b.Similarity {
			if asc {
				return a.Similarity < b.Similarity
			}
			return a.Similarity > b.Similarity
		}
		if a.ProblemId != b.ProblemId {
			return a.ProblemId < b.ProblemId
		}
		if a.Language != b.Language {
			return a.Language < b.Language
		}
		if a.SubmissionAId != b.SubmissionAId {
			return a.SubmissionAId < b.SubmissionAId
		}
		return a.SubmissionBId < b.SubmissionBId
	})
}

// 对视图分页：扫边 → 补用户 → 按检索过滤 → 排序分页（page_size≤100）。
func (l *ContestSimilarityReportPageLogic) pageSimilarityPairs(
	batch *ojmodel.OjContestSimilarityBatch,
	problemFilter uint64,
	minSim float64,
	search pairSearchFilter,
	page, pageSize int,
) (*types.OjContestSimilarityReportPageResp, error) {
	// 1. 流式收集轻量边
	var pairs []reportPairRow
	err := forEachBatchReportPair(l.ctx, l.svcCtx, batch, problemFilter, minSim, func(p reportPairRow) error {
		pairs = append(pairs, p)
		return nil
	})
	if err != nil {
		return nil, err
	}

	// 2. 先补归属再过滤（用户检索依赖 username/nickname），再稳定排序分页
	if err := enrichReportPairUsers(l.ctx, l.svcCtx, pairs); err != nil {
		return nil, err
	}
	umapAll, err := loadUserBriefMap(l.ctx, l.svcCtx, pairs)
	if err != nil {
		return nil, err
	}
	pairs = filterReportPairs(pairs, umapAll, search)
	sortReportPairs(pairs, search.SimOrder)
	pageRows, total := paginatePairs(pairs, page, pageSize)

	items := make([]types.OjContestSimilarityReportItem, 0, len(pageRows))
	for _, p := range pageRows {
		items = append(items, toReportItem(p, umapAll))
	}
	return &types.OjContestSimilarityReportPageResp{
		Items:    items,
		Clusters: []types.OjContestSimilarityClusterItem{},
		Page:     strconv.Itoa(page),
		PageSize: strconv.Itoa(pageSize),
		Total:    strconv.Itoa(total),
	}, nil
}

// 团列表分页：只返回团摘要与成员，不带对明细（明细走 cluster_pairs）。
func (l *ContestSimilarityReportPageLogic) pageSimilarityClusters(
	batch *ojmodel.OjContestSimilarityBatch,
	problemFilter uint64,
	minSim float64,
	page, pageSize int,
) (*types.OjContestSimilarityReportPageResp, error) {
	// 1. 流式收集轻量边并建团
	raw, err := l.loadRawClusters(batch, problemFilter, minSim)
	if err != nil {
		return nil, err
	}
	total := len(raw)
	start := (page - 1) * pageSize
	if start > total {
		start = total
	}
	end := start + pageSize
	if end > total {
		end = total
	}
	pageRaw := raw[start:end]

	// 2. 仅补当前页团成员用户名；pairs 留空
	memberIDs := make([]reportPairRow, 0)
	for _, cl := range pageRaw {
		for id := range cl.members {
			memberIDs = append(memberIDs, reportPairRow{UserAId: id})
		}
	}
	umap, err := loadUserBriefMap(l.ctx, l.svcCtx, memberIDs)
	if err != nil {
		return nil, err
	}
	clusters := make([]types.OjContestSimilarityClusterItem, 0, len(pageRaw))
	for _, cl := range pageRaw {
		clusters = append(clusters, toClusterItemSummary(cl, umap))
	}
	return &types.OjContestSimilarityReportPageResp{
		Items:    []types.OjContestSimilarityReportItem{},
		Clusters: clusters,
		Page:     strconv.Itoa(page),
		PageSize: strconv.Itoa(pageSize),
		Total:    strconv.Itoa(total),
	}, nil
}

// 团内对分页：按 cluster_key 定位团，支持用户检索后再分页。
func (l *ContestSimilarityReportPageLogic) pageSimilarityClusterPairs(
	batch *ojmodel.OjContestSimilarityBatch,
	problemFilter uint64,
	minSim float64,
	clusterKey string,
	search pairSearchFilter,
	page, pageSize int,
) (*types.OjContestSimilarityReportPageResp, error) {
	// 1. 解析 cluster_key = problem_id:language:min_member_id
	pid, lang, minMember, err := parseClusterKey(clusterKey)
	if err != nil {
		return nil, err
	}
	if problemFilter > 0 && problemFilter != pid {
		return nil, errorx.New(400, "筛题与团不一致")
	}

	// 2. 只扫该题建团，定位目标团
	raw, err := l.loadRawClusters(batch, pid, minSim)
	if err != nil {
		return nil, err
	}
	var target *rawCluster
	for _, cl := range raw {
		if cl.key.ProblemId == pid && cl.key.Language == lang && clusterMinMember(cl) == minMember {
			target = cl
			break
		}
	}
	if target == nil {
		return &types.OjContestSimilarityReportPageResp{
			Items:    []types.OjContestSimilarityReportItem{},
			Clusters: []types.OjContestSimilarityClusterItem{},
			Page:     strconv.Itoa(page),
			PageSize: strconv.Itoa(pageSize),
			Total:    "0",
		}, nil
	}

	// 3. 补用户映射 → 检索过滤 → 稳定排序分页
	pairs := append([]reportPairRow(nil), target.pairs...)
	umap, err := loadUserBriefMap(l.ctx, l.svcCtx, pairs)
	if err != nil {
		return nil, err
	}
	// 团内语言已定；忽略 language 条件以免误空
	search.Language = ""
	pairs = filterReportPairs(pairs, umap, search)
	sortReportPairs(pairs, search.SimOrder)
	pageRows, total := paginatePairs(pairs, page, pageSize)

	items := make([]types.OjContestSimilarityReportItem, 0, len(pageRows))
	for _, p := range pageRows {
		items = append(items, toReportItem(p, umap))
	}
	return &types.OjContestSimilarityReportPageResp{
		Items:    items,
		Clusters: []types.OjContestSimilarityClusterItem{},
		Page:     strconv.Itoa(page),
		PageSize: strconv.Itoa(pageSize),
		Total:    strconv.Itoa(total),
	}, nil
}

// 流式扫边 → 补 userId → 并查集建团（团内边按相似度降序）。
func (l *ContestSimilarityReportPageLogic) loadRawClusters(
	batch *ojmodel.OjContestSimilarityBatch,
	problemFilter uint64,
	minSim float64,
) ([]*rawCluster, error) {
	var pairs []reportPairRow
	err := forEachBatchReportPair(l.ctx, l.svcCtx, batch, problemFilter, minSim, func(p reportPairRow) error {
		pairs = append(pairs, p)
		return nil
	})
	if err != nil {
		return nil, err
	}
	if err := enrichReportPairUsers(l.ctx, l.svcCtx, pairs); err != nil {
		return nil, err
	}
	return buildRawClusters(pairs), nil
}

// 分析汇总：流式扫轻量边后一次聚合；不返回明细 list，不用分页参数冒充全量。
func (l *ContestSimilarityReportPageLogic) scanSimilarityStats(
	batch *ojmodel.OjContestSimilarityBatch,
	problemFilter uint64,
	minSim float64,
) (types.OjContestSimilarityStats, error) {
	// 1. 流式收集轻量边并批量补 userId（团规模 / 按题用户数依赖归属）
	var briefs []reportPairRow
	err := forEachBatchReportPair(l.ctx, l.svcCtx, batch, problemFilter, minSim, func(p reportPairRow) error {
		briefs = append(briefs, p)
		return nil
	})
	if err != nil {
		return emptySimilarityStats(), err
	}
	if err := enrichReportPairUsers(l.ctx, l.svcCtx, briefs); err != nil {
		return emptySimilarityStats(), err
	}

	// 2. 直方图桶边界：从 minSim 起按 0.1 到 1.0
	start := math.Floor(minSim*10) / 10
	if start < 0 {
		start = 0
	}
	if start > 0.9 {
		start = 0.9
	}
	type histBound struct{ from, to float64 }
	var bounds []histBound
	for from := start; from < 1.0-1e-9; from += 0.1 {
		to := from + 0.1
		if to > 1.0 {
			to = 1.0
		}
		bounds = append(bounds, histBound{from, to})
	}
	histCnt := make([]int, len(bounds))

	type pAgg struct {
		label  string
		pairs  int
		users  map[uint64]struct{}
		maxSim float64
		pid    uint64
	}
	byProb := make(map[uint64]*pAgg)
	parts := make(map[simClusterKey]*partState)
	maxSim := 0.0

	// 3. 一遍聚合：直方图、按题、并查集（只留成员集合，不保留团内边列表）
	for _, p := range briefs {
		if p.Similarity > maxSim {
			maxSim = p.Similarity
		}
		for i, b := range bounds {
			if p.Similarity >= b.from && (p.Similarity < b.to || (b.to >= 1.0-1e-9 && p.Similarity <= 1.0+1e-9)) {
				histCnt[i]++
				break
			}
		}
		a, ok := byProb[p.ProblemId]
		if !ok {
			a = &pAgg{label: p.Label, users: make(map[uint64]struct{}), pid: p.ProblemId}
			byProb[p.ProblemId] = a
		}
		a.pairs++
		if p.UserAId > 0 {
			a.users[p.UserAId] = struct{}{}
		}
		if p.UserBId > 0 {
			a.users[p.UserBId] = struct{}{}
		}
		if p.Similarity > a.maxSim {
			a.maxSim = p.Similarity
		}
		if p.UserAId == 0 || p.UserBId == 0 {
			continue
		}
		k := simClusterKey{ProblemId: p.ProblemId, Language: p.Language}
		st, ok := parts[k]
		if !ok {
			st = &partState{uf: newSimUF(), members: make(map[uint64]struct{})}
			parts[k] = st
		}
		st.uf.union(p.UserAId, p.UserBId)
		st.members[p.UserAId] = struct{}{}
		st.members[p.UserBId] = struct{}{}
	}

	size2, size35, size6 := 0, 0, 0
	clusterCount := 0
	for _, st := range parts {
		group := make(map[uint64]map[uint64]struct{})
		for uid := range st.members {
			root := st.uf.find(uid)
			if group[root] == nil {
				group[root] = make(map[uint64]struct{})
			}
			group[root][uid] = struct{}{}
		}
		for _, mems := range group {
			clusterCount++
			n := len(mems)
			switch {
			case n <= 2:
				size2++
			case n <= 5:
				size35++
			default:
				size6++
			}
		}
	}

	buckets := make([]types.OjContestSimilarityHistBucket, 0, len(bounds))
	for i, b := range bounds {
		buckets = append(buckets, types.OjContestSimilarityHistBucket{
			From:  formatSimilarity(b.from),
			To:    formatSimilarity(b.to),
			Count: strconv.Itoa(histCnt[i]),
		})
	}
	probStats := make([]types.OjContestSimilarityProblemStat, 0, len(byProb))
	for _, a := range byProb {
		probStats = append(probStats, types.OjContestSimilarityProblemStat{
			ProblemId:     convert.FormatID(a.pid),
			Label:         a.label,
			PairCount:     strconv.Itoa(a.pairs),
			UserCount:     strconv.Itoa(len(a.users)),
			MaxSimilarity: formatSimilarity(a.maxSim),
		})
	}
	sort.Slice(probStats, func(i, j int) bool {
		return probStats[i].Label < probStats[j].Label
	})

	return types.OjContestSimilarityStats{
		PairCount:     strconv.Itoa(len(briefs)),
		ClusterCount:  strconv.Itoa(clusterCount),
		MaxSimilarity: formatSimilarity(maxSim),
		HistBuckets:   buckets,
		ProblemStats:  probStats,
		SizeBuckets: []types.OjContestSimilaritySizeBucket{
			{Label: "2", Count: strconv.Itoa(size2)},
			{Label: "3-5", Count: strconv.Itoa(size35)},
			{Label: "6+", Count: strconv.Itoa(size6)},
		},
	}, nil
}

func enrichReportPairUsers(ctx context.Context, svcCtx *svc.ServiceContext, pairs []reportPairRow) error {
	if len(pairs) == 0 {
		return nil
	}
	subIDs := make([]uint64, 0, len(pairs)*2)
	for _, p := range pairs {
		if p.SubmissionAId > 0 {
			subIDs = append(subIDs, p.SubmissionAId)
		}
		if p.SubmissionBId > 0 {
			subIDs = append(subIDs, p.SubmissionBId)
		}
	}
	ownerMap, err := svcCtx.OjRepo.MapSubmissionUserIds(ctx, subIDs)
	if err != nil {
		return err
	}
	for i := range pairs {
		pairs[i].UserAId = ownerMap[pairs[i].SubmissionAId]
		pairs[i].UserBId = ownerMap[pairs[i].SubmissionBId]
	}
	return nil
}

func loadUserBriefMap(ctx context.Context, svcCtx *svc.ServiceContext, pairs []reportPairRow) (map[uint64]struct{ Username, Nickname string }, error) {
	uidSet := make(map[uint64]struct{}, len(pairs)*2)
	for _, p := range pairs {
		if p.UserAId > 0 {
			uidSet[p.UserAId] = struct{}{}
		}
		if p.UserBId > 0 {
			uidSet[p.UserBId] = struct{}{}
		}
	}
	uids := make([]uint64, 0, len(uidSet))
	for id := range uidSet {
		uids = append(uids, id)
	}
	umap := make(map[uint64]struct{ Username, Nickname string }, len(uids))
	if len(uids) == 0 {
		return umap, nil
	}
	users, err := svcCtx.Repo.BizUser.ListByIds(ctx, uids)
	if err != nil {
		return nil, err
	}
	for _, u := range users {
		umap[u.Id] = struct{ Username, Nickname string }{u.Username, u.Nickname}
	}
	return umap, nil
}

func toReportItem(p reportPairRow, umap map[uint64]struct{ Username, Nickname string }) types.OjContestSimilarityReportItem {
	it := types.OjContestSimilarityReportItem{
		ProblemId:     convert.FormatID(p.ProblemId),
		Label:         p.Label,
		Language:      p.Language,
		Similarity:    formatSimilarity(p.Similarity),
		UserAId:       convert.FormatID(p.UserAId),
		UserBId:       convert.FormatID(p.UserBId),
		SubmissionAId: convert.FormatID(p.SubmissionAId),
		SubmissionBId: convert.FormatID(p.SubmissionBId),
	}
	if u, ok := umap[p.UserAId]; ok {
		it.UserAUsername = u.Username
		it.UserANickname = u.Nickname
	}
	if u, ok := umap[p.UserBId]; ok {
		it.UserBUsername = u.Username
		it.UserBNickname = u.Nickname
	}
	return it
}

type simClusterKey struct {
	ProblemId uint64
	Language  string
}

type simUF struct {
	parent map[uint64]uint64
}

func newSimUF() *simUF {
	return &simUF{parent: make(map[uint64]uint64)}
}

func (u *simUF) find(x uint64) uint64 {
	p, ok := u.parent[x]
	if !ok {
		u.parent[x] = x
		return x
	}
	if p != x {
		u.parent[x] = u.find(p)
		return u.parent[x]
	}
	return x
}

func (u *simUF) union(a, b uint64) {
	ra, rb := u.find(a), u.find(b)
	if ra != rb {
		u.parent[rb] = ra
	}
}

type rawCluster struct {
	key     simClusterKey
	label   string
	members map[uint64]struct{}
	pairs   []reportPairRow
	maxSim  float64
}

type partState struct {
	uf      *simUF
	label   string
	edges   []reportPairRow
	members map[uint64]struct{}
}

func buildRawClusters(pairs []reportPairRow) []*rawCluster {
	parts := make(map[simClusterKey]*partState)
	for _, p := range pairs {
		if p.UserAId == 0 || p.UserBId == 0 {
			continue
		}
		k := simClusterKey{ProblemId: p.ProblemId, Language: p.Language}
		st, ok := parts[k]
		if !ok {
			st = &partState{uf: newSimUF(), label: p.Label}
			parts[k] = st
		}
		st.uf.union(p.UserAId, p.UserBId)
		st.edges = append(st.edges, p)
	}

	clusters := make([]*rawCluster, 0)
	for k, st := range parts {
		group := make(map[uint64]*rawCluster)
		for _, e := range st.edges {
			root := st.uf.find(e.UserAId)
			cl, ok := group[root]
			if !ok {
				cl = &rawCluster{
					key:     k,
					label:   st.label,
					members: make(map[uint64]struct{}),
				}
				group[root] = cl
				clusters = append(clusters, cl)
			}
			cl.members[e.UserAId] = struct{}{}
			cl.members[e.UserBId] = struct{}{}
			cl.pairs = append(cl.pairs, e)
			if e.Similarity > cl.maxSim {
				cl.maxSim = e.Similarity
			}
		}
	}
	for _, cl := range clusters {
		sortReportPairs(cl.pairs, "desc")
	}
	// 团全序：规模降序 → 最高相似度降序 → 题/语言/最小成员升序，避免同分团翻页抖动
	sort.SliceStable(clusters, func(i, j int) bool {
		a, b := clusters[i], clusters[j]
		if len(a.members) != len(b.members) {
			return len(a.members) > len(b.members)
		}
		if a.maxSim != b.maxSim {
			return a.maxSim > b.maxSim
		}
		if a.key.ProblemId != b.key.ProblemId {
			return a.key.ProblemId < b.key.ProblemId
		}
		if a.key.Language != b.key.Language {
			return a.key.Language < b.key.Language
		}
		return clusterMinMember(a) < clusterMinMember(b)
	})
	return clusters
}

func clusterMinMember(cl *rawCluster) uint64 {
	var minID uint64
	first := true
	for id := range cl.members {
		if first || id < minID {
			minID = id
			first = false
		}
	}
	return minID
}

func formatClusterKey(problemID uint64, language string, minMember uint64) string {
	return fmt.Sprintf("%s:%s:%s", convert.FormatID(problemID), language, convert.FormatID(minMember))
}

func parseClusterKey(raw string) (problemID uint64, language string, minMember uint64, err error) {
	parts := strings.Split(strings.TrimSpace(raw), ":")
	if len(parts) != 3 || parts[0] == "" || parts[1] == "" || parts[2] == "" {
		return 0, "", 0, errorx.New(400, "cluster_key 无效")
	}
	problemID, err = convert.ParseID(parts[0])
	if err != nil || problemID == 0 {
		return 0, "", 0, errorx.New(400, "cluster_key 无效")
	}
	minMember, err = convert.ParseID(parts[2])
	if err != nil || minMember == 0 {
		return 0, "", 0, errorx.New(400, "cluster_key 无效")
	}
	return problemID, parts[1], minMember, nil
}

// 团摘要（不含对明细）。
func toClusterItemSummary(cl *rawCluster, umap map[uint64]struct{ Username, Nickname string }) types.OjContestSimilarityClusterItem {
	memberIDs := make([]uint64, 0, len(cl.members))
	for id := range cl.members {
		memberIDs = append(memberIDs, id)
	}
	sort.Slice(memberIDs, func(i, j int) bool { return memberIDs[i] < memberIDs[j] })
	members := make([]types.OjContestSimilarityClusterMember, 0, len(memberIDs))
	for _, id := range memberIDs {
		m := types.OjContestSimilarityClusterMember{UserId: convert.FormatID(id)}
		if u, ok := umap[id]; ok {
			m.Username = u.Username
			m.Nickname = u.Nickname
		}
		members = append(members, m)
	}
	return types.OjContestSimilarityClusterItem{
		ProblemId:     convert.FormatID(cl.key.ProblemId),
		Label:         cl.label,
		Language:      cl.key.Language,
		ClusterKey:    formatClusterKey(cl.key.ProblemId, cl.key.Language, clusterMinMember(cl)),
		MemberCount:   strconv.Itoa(len(cl.members)),
		PairCount:     strconv.Itoa(len(cl.pairs)),
		MaxSimilarity: formatSimilarity(cl.maxSim),
		Members:       members,
		Pairs:         []types.OjContestSimilarityReportItem{},
	}
}

func resolveSimilarityBatch(ctx context.Context, svcCtx *svc.ServiceContext, contestID uint64, batchIDStr string) (*ojmodel.OjContestSimilarityBatch, error) {
	if batchIDStr != "" {
		bid, err := convert.ParseID(batchIDStr)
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
