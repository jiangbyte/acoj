// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package similarity

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/jiangbyte/acoj/common/audit"
	ojmodel "github.com/jiangbyte/acoj/common/biz/oj"
	"github.com/jiangbyte/acoj/common/biz/similarity/pb"
	"github.com/jiangbyte/acoj/common/convert"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/reqctx"
	"github.com/jiangbyte/acoj/service/system/api/internal/perm"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
	"github.com/jiangbyte/acoj/service/system/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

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
 * 一键开始竞赛查重：按题×语言拆内部任务投递 light-similarity。
 */
func (l *ContestSimilarityRunLogic) ContestSimilarityRun(req *types.OjContestSimilarityRunReq) (*types.OjContestSimilarityRunResp, error) {
	// 1. 权限与竞赛校验
	if err := l.svcCtx.RbacGuard.Require(l.ctx, reqctx.UserId(l.ctx), perm.OjContestUpdate); err != nil {
		return nil, err
	}
	if l.svcCtx.SimilarityClient == nil {
		return nil, errorx.New(500, "相似检测服务未配置")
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

	uid, _ := convert.ParseID(reqctx.UserId(l.ctx))
	batch := &ojmodel.OjContestSimilarityBatch{
		ContestId: cid,
		ProblemId: filterProblemID,
		Status:    ojmodel.SimilarityStatusPending,
		Threshold: threshold,
		RunTotal:  int64(len(plans)),
		CreatedBy: uid,
		Message:   strings.Join(skipNotes, "；"),
	}
	if err := l.svcCtx.OjRepo.CreateSimilarityBatch(l.ctx, batch); err != nil {
		return nil, err
	}

	// 4. 对每组创建 run 并投递 jobs（远程 IO 在事务外；429 退避）
	omitFalse := false
	runs := make([]ojmodel.OjContestSimilarityRun, 0, len(plans))
	for _, plan := range plans {
		run := ojmodel.OjContestSimilarityRun{
			BatchId:   batch.Id,
			ContestId: cid,
			ProblemId: plan.key.ProblemId,
			Language:  plan.key.Language,
			Status:    ojmodel.SimilarityStatusPending,
		}
		// 写源码到 SubmissionRoot/<source_dir>/<提交ID>/<文件名>：子目录名即引擎侧提交 ID（十进制）
		filename := ojmodel.SimilaritySourceFilename(plan.key.Language)
		sourceDir := ojmodel.SimilaritySourceDir(batch.Id, plan.key.ProblemId, plan.key.Language)
		sourceRoot := l.svcCtx.SimilaritySubmissionRoot
		if sourceRoot == "" {
			sourceRoot = "./data/acoj/similarity-submissions"
		}
		written := 0
		var writeErr error
		for _, s := range plan.subs {
			src := strings.TrimSpace(s.SourceCode)
			if src == "" {
				continue
			}
			dir := filepath.Join(sourceRoot, filepath.FromSlash(sourceDir), convert.FormatID(s.Id))
			if err := os.MkdirAll(dir, 0o755); err != nil {
				writeErr = err
				break
			}
			if err := os.WriteFile(filepath.Join(dir, filename), []byte(src), 0o644); err != nil {
				writeErr = err
				break
			}
			written++
		}
		if writeErr != nil {
			run.Status = ojmodel.SimilarityStatusFailed
			run.ErrorMessage = truncateMsg("写源码失败: "+writeErr.Error(), 900)
			runs = append(runs, run)
			continue
		}
		if written < 2 {
			run.Status = ojmodel.SimilarityStatusFailed
			run.ErrorMessage = "有效源码不足"
			runs = append(runs, run)
			continue
		}
		jobReq := &pb.CompareRequest{
			Language:    plan.key.Language,
			Threshold:   threshold,
			OmitMatches: &omitFalse,
			SourceDir:   sourceDir,
		}
		resp, err := submitSimilarityJobWithRetry(l.ctx, l.svcCtx.SimilarityClient, jobReq)
		if err != nil {
			run.Status = ojmodel.SimilarityStatusFailed
			run.ErrorMessage = truncateMsg(err.Error(), 900)
			runs = append(runs, run)
			continue
		}
		run.JobId = resp.Id
		run.Status = ojmodel.SimilarityStatusPending
		runs = append(runs, run)
	}
	if err := l.svcCtx.OjRepo.CreateSimilarityRuns(l.ctx, runs); err != nil {
		return nil, err
	}

	submitted := 0
	for _, r := range runs {
		if r.JobId != "" {
			submitted++
		}
	}
	if submitted == 0 {
		batch.Status = ojmodel.SimilarityStatusFailed
		batch.RunFailed = int64(len(runs))
		batch.Message = "全部子任务投递失败"
		_ = l.svcCtx.OjRepo.SaveSimilarityBatch(l.ctx, batch)
		return nil, errorx.New(500, "查重任务投递失败")
	}

	// 5. 返回 batch_id，后台轮询落盘
	startSimilarityBatchWorker(l.svcCtx, batch.Id)
	audit.SetSummary(l.ctx, fmt.Sprintf("竞赛查重 batch=%d runs=%d", batch.Id, submitted))
	return &types.OjContestSimilarityRunResp{
		BatchId: convert.FormatID(batch.Id),
		Status:  ojmodel.SimilarityStatusPending,
	}, nil
}
