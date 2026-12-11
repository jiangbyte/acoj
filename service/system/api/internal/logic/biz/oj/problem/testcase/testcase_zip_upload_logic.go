// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package testcase

import (
	"context"

	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
	"github.com/jiangbyte/acoj/service/system/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type TestcaseZipUploadLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewTestcaseZipUploadLogic(ctx context.Context, svcCtx *svc.ServiceContext) *TestcaseZipUploadLogic {
	return &TestcaseZipUploadLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *TestcaseZipUploadLogic) TestcaseZipUpload() (resp *types.OjTestcaseZipUploadResp, err error) {
	// todo: add your logic here and delete this line

	return
}
