// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package problem

import (
	"io"
	"net/http"
	"strconv"

	"github.com/jiangbyte/acoj/common/convert"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/reqctx"
	ojlogic "github.com/jiangbyte/acoj/service/system/api/internal/logic/biz/oj/problem"
	"github.com/jiangbyte/acoj/service/system/api/internal/perm"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
	"github.com/jiangbyte/acoj/service/system/api/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// ProblemImportHandler multipart 导入 FPS/Hydro。
func ProblemImportHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		if err := svcCtx.RbacGuard.Require(ctx, reqctx.UserId(ctx), perm.OjProblemImport); err != nil {
			httpx.ErrorCtx(ctx, w, err)
			return
		}
		if err := r.ParseMultipartForm(64 << 20); err != nil {
			httpx.ErrorCtx(ctx, w, errorx.New(400, "解析上传失败"))
			return
		}
		format := r.FormValue("format")
		file, hdr, err := r.FormFile("file")
		if err != nil {
			httpx.ErrorCtx(ctx, w, errorx.New(400, "请上传文件"))
			return
		}
		defer func() { _ = file.Close() }()
		data, err := io.ReadAll(file)
		if err != nil {
			httpx.ErrorCtx(ctx, w, errorx.New(400, "读取文件失败"))
			return
		}
		problems, detected, err := ojlogic.DetectAndParse(format, hdr.Filename, data)
		if err != nil {
			httpx.ErrorCtx(ctx, w, errorx.New(400, err.Error()))
			return
		}
		jobID, okN, failN, msg, err := ojlogic.ImportParsed(ctx, svcCtx, detected, problems)
		if err != nil {
			httpx.ErrorCtx(ctx, w, err)
			return
		}
		httpx.OkJsonCtx(ctx, w, types.OjProblemImportResp{
			JobId:        convert.FormatID(jobID),
			SuccessCount: strconv.Itoa(okN), FailCount: strconv.Itoa(failN), Message: msg,
		})
	}
}
