package testcase

import (
	"context"
	"github.com/jiangbyte/acoj/common/convert"
	"strconv"

	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/paging"
	"github.com/jiangbyte/acoj/common/reqctx"
	"github.com/jiangbyte/acoj/service/system/api/internal/perm"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
	"github.com/jiangbyte/acoj/service/system/api/internal/types"
)

type TestcasePageLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewTestcasePageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *TestcasePageLogic {
	return &TestcasePageLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *TestcasePageLogic) TestcasePage(req *types.OjTestcasePageReq) (resp *types.OjTestcasePageResp, err error) {
	if err := l.svcCtx.RbacGuard.Require(l.ctx, reqctx.UserId(l.ctx), perm.OjTestcasePage); err != nil {
		return nil, err
	}
	pid, err := convert.ParseID(req.ProblemId)
	if err != nil || pid == 0 {
		return nil, errorx.New(400, "题目 ID 无效")
	}
	page, pageSize, err := paging.Resolve(req.Current, req.Size)
	if err != nil {
		return nil, err
	}
	rows, err := l.svcCtx.OjRepo.ListTestcases(l.ctx, pid, false)
	if err != nil {
		return nil, err
	}
	total := int64(len(rows))
	start := (page - 1) * pageSize
	if start > len(rows) {
		start = len(rows)
	}
	end := start + pageSize
	if end > len(rows) {
		end = len(rows)
	}
	slice := rows[start:end]
	items := make([]types.OjTestcaseInfo, 0, len(slice))
	for _, r := range slice {
		items = append(items, types.OjTestcaseInfo{
			Id: convert.FormatID(r.Id), ProblemId: convert.FormatID(r.ProblemId),
			CaseKey: r.CaseKey, Sort: strconv.FormatInt(r.Sort, 10), Score: strconv.FormatInt(r.Score, 10),
			Enabled:   strconv.FormatInt(r.Enabled, 10),
			InputSize: strconv.FormatUint(r.InputSize, 10), OutputSize: strconv.FormatUint(r.OutputSize, 10),
			InputSha256: r.InputSha256, OutputSha256: r.OutputSha256, UpdatedAt: convert.TimeToString(r.UpdatedAt),
		})
	}
	return &types.OjTestcasePageResp{
		Records: items, Current: int64(page), Size: int64(pageSize), Total: total, Pages: paging.Pages(total, pageSize),
	}, nil
}
