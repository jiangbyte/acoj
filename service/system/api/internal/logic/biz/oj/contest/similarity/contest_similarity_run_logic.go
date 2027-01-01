// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package similarity

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/google/uuid"
	"github.com/jiangbyte/acoj/common/audit"
	ojmodel "github.com/jiangbyte/acoj/common/biz/oj"
	"github.com/jiangbyte/acoj/common/convert"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/reqctx"
	"github.com/jiangbyte/acoj/service/system/api/internal/perm"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
	"github.com/jiangbyte/acoj/service/system/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

var similarityKey = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

type ContestSimilarityRunLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewContestSimilarityRunLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ContestSimilarityRunLogic {
	return &ContestSimilarityRunLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

/**
 * 一键开始竞赛查重：按题×语言拆内部任务投递 acoj-similarity。
 */
func (l *ContestSimilarityRunLogic) ContestSimilarityRun(req *types.OjContestSimilarityRunReq) (*types.OjContestSimilarityRunResp, error) {
	// 1. 权限与竞赛校验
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
	threshold, err := parseSimilarityThreshold(req.Threshold)
	if err != nil {
		return nil, errorx.New(400, "阈值无效，范围 (0,1]")
	}

	uid, err := convert.ParseID(reqctx.UserId(l.ctx))
	if err != nil || uid == 0 {
		return nil, errorx.New(401, "无效用户")
	}
	if req.RetryJobId != "" {
		if req.RequestId != "" || req.ProblemId != "" || req.Threshold != "" {
			return nil, errorx.New(400, "重试仅需竞赛和死信任务 ID")
		}
		id, err := l.svcCtx.OjRepo.RetrySimilarity(l.ctx, cid, req.RetryJobId)
		if err != nil {
			return nil, err
		}
		audit.SetSummary(l.ctx, fmt.Sprintf("重试查重死信 batch=%d job=%s", id, req.RetryJobId))
		return &types.OjContestSimilarityRunResp{BatchId: convert.FormatID(id), Status: ojmodel.SimilarityStatusRunning}, nil
	}
	var key *string
	var digest string
	if req.RequestId != "" {
		if !similarityKey.MatchString(req.RequestId) {
			return nil, errorx.New(400, "请求 ID 无效")
		}
		key = &req.RequestId
		data, _ := json.Marshal(req)
		digest = fmt.Sprintf("%x", sha256.Sum256(data))
		prev, err := l.svcCtx.OjRepo.SimilarityRequest(l.ctx, uid, *key, digest)
		if err != nil {
			return nil, err
		}
		if prev != nil {
			return &types.OjContestSimilarityRunResp{BatchId: convert.FormatID(prev.Id), Status: prev.Status}, nil
		}
	}
	if l.svcCtx.SimilarityClient == nil {
		return nil, errorx.New(503, "查重服务未配置")
	}
	// 2. 确定题目范围（单题或全部组题）
	probs, err := l.svcCtx.OjRepo.ListContestProblems(l.ctx, cid)
	if err != nil {
		return nil, err
	}
	if len(probs) == 0 {
		return nil, errorx.New(400, "竞赛尚未组题")
	}
	var filterProblemID uint64
	var problemIDs []uint64
	if strings.TrimSpace(req.ProblemId) != "" {
		pid, err := convert.ParseID(req.ProblemId)
		if err != nil || pid == 0 {
			return nil, errorx.New(400, "题目 ID 无效")
		}
		found := false
		for _, p := range probs {
			if p.ProblemId == pid {
				found = true
				break
			}
		}
		if !found {
			return nil, errorx.New(400, "题目不在本竞赛中")
		}
		filterProblemID = pid
		problemIDs = []uint64{pid}
	} else {
		problemIDs = make([]uint64, 0, len(probs))
		for _, p := range probs {
			problemIDs = append(problemIDs, p.ProblemId)
		}
	}

	// 3. 收集正式 AC，按题×语言分组，每用户保留最新
	rows, err := l.svcCtx.OjRepo.ListFormalACSourcesForSimilarity(l.ctx, cid, problemIDs)
	if err != nil {
		return nil, err
	}
	groups := pickLatestFormalAC(rows)
	type jobPlan struct {
		key  similarityGroupKey
		subs []ojmodel.FormalACSubmission
	}
	var plans []jobPlan
	var skipNotes []string
	for key, subs := range groups {
		if len(subs) < 2 {
			skipNotes = append(skipNotes, fmt.Sprintf("题%d/%s 可比对 AC 不足", key.ProblemId, key.Language))
			continue
		}
		plans = append(plans, jobPlan{key: key, subs: subs})
	}
	if len(plans) == 0 {
		return nil, errorx.New(400, "可比对 AC 不足（需同题同语言至少 2 份正式 AC）")
	}

	for _, plan := range plans {
		if err := l.svcCtx.SimilarityClient.CheckAvailable(l.ctx, plan.key.Language); err != nil {
			l.Errorf("similarity admission unavailable: %v", err)
			return nil, errorx.New(503, "查重暂不可用，请稍后重试")
		}
	}

	batch := &ojmodel.OjContestSimilarityBatch{
		RequestId:     key,
		RequestDigest: digest,
		ContestId:     cid,
		ProblemId:     filterProblemID,
		Status:        ojmodel.SimilarityStatusPending,
		Threshold:     threshold,
		RunTotal:      int64(len(plans)),
		CreatedBy:     uid,
		Message:       strings.Join(skipNotes, "；"),
	}
	// Stage an immutable snapshot before committing the outbox.
	root := l.svcCtx.SimilaritySubmissionRoot
	prefix := uuid.NewString()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.RemoveAll(filepath.Join(root, prefix))
		}
	}()
	useS3 := os.Getenv("ACOJ_WORK_S3_ENDPOINT") != ""
	runs := make([]ojmodel.OjContestSimilarityRun, 0, len(plans))
	for _, plan := range plans {
		dir := fmt.Sprintf("%s/p%d_%s", prefix, plan.key.ProblemId, plan.key.Language)
		filename := ojmodel.SimilaritySourceFilename(plan.key.Language)
		count := 0
		for _, sub := range plan.subs {
			if strings.TrimSpace(sub.SourceCode) == "" {
				continue
			}
			target := filepath.Join(root, dir, convert.FormatID(sub.Id))
			if err := os.MkdirAll(target, 0755); err != nil {
				return nil, err
			}
			if err := os.WriteFile(filepath.Join(target, filename), []byte(sub.SourceCode), 0644); err != nil {
				return nil, err
			}
			count++
		}
		if count < 2 {
			return nil, errorx.New(400, "有效源码不足")
		}
		if useS3 {
			key := "s3/input/" + dir + ".zip"
			if err := archiveInput(l.ctx, filepath.Join(root, dir), key); err != nil {
				return nil, err
			}
			dir = key
		}
		runs = append(runs, ojmodel.OjContestSimilarityRun{ContestId: cid, ProblemId: plan.key.ProblemId, Language: plan.key.Language, SourceDir: dir, Status: ojmodel.SimilarityStatusPending})
	}
	// A connection failure during COMMIT can leave the outcome unknown.
	cleanup = useS3
	created, err := l.svcCtx.OjRepo.EnqueueSimilarity(l.ctx, batch, runs)
	if err != nil {
		return nil, err
	}
	cleanup = !created || useS3
	audit.SetSummary(l.ctx, fmt.Sprintf("竞赛查重 batch=%d runs=%d", batch.Id, batch.RunTotal))
	return &types.OjContestSimilarityRunResp{BatchId: convert.FormatID(batch.Id), Status: batch.Status}, nil
}
