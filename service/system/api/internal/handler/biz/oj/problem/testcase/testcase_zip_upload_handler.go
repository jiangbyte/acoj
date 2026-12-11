// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package testcase

import (
	"io"
	"net/http"
	"strconv"

	"github.com/jiangbyte/acoj/common/audit"
	"github.com/jiangbyte/acoj/common/convert"
	"github.com/jiangbyte/acoj/common/errorx"
	"github.com/jiangbyte/acoj/common/reqctx"
	ojlogic "github.com/jiangbyte/acoj/service/system/api/internal/logic/biz/oj/problem/testcase"
	"github.com/jiangbyte/acoj/service/system/api/internal/perm"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
	"github.com/jiangbyte/acoj/service/system/api/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

/** multipart zip 测例批量上传。 */
func TestcaseZipUploadHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		if err := svcCtx.RbacGuard.Require(ctx, reqctx.UserId(ctx), perm.OjTestcaseUpload); err != nil {
			httpx.ErrorCtx(ctx, w, err)
			return
		}
		if err := r.ParseMultipartForm(64 << 20); err != nil {
			httpx.ErrorCtx(ctx, w, errorx.New(400, "解析上传失败"))
			return
		}
		pid, err := convert.ParseID(r.FormValue("problem_id"))
		if err != nil || pid == 0 {
			httpx.ErrorCtx(ctx, w, errorx.New(400, "题目 ID 无效"))
			return
		}
		p, err := svcCtx.OjRepo.FindProblemById(ctx, pid)
		if err != nil || p == nil {
			httpx.ErrorCtx(ctx, w, errorx.New(404, "题目不存在"))
			return
		}
		file, _, err := r.FormFile("file")
		if err != nil {
			httpx.ErrorCtx(ctx, w, errorx.New(400, "请上传 zip 文件"))
			return
		}
		defer func() { _ = file.Close() }()
		data, err := io.ReadAll(file)
		if err != nil {
			httpx.ErrorCtx(ctx, w, errorx.New(400, "读取文件失败"))
			return
		}
		okN, skipN, msg, err := ojlogic.ImportTestcaseZip(ctx, svcCtx, pid, data)
		if err != nil {
			httpx.ErrorCtx(ctx, w, errorx.New(400, err.Error()))
			return
		}
		audit.SetSummary(ctx, "zip 导入测例："+msg)
		httpx.OkJsonCtx(ctx, w, types.OjTestcaseZipUploadResp{
			SuccessCount: strconv.Itoa(okN),
			SkipCount:    strconv.Itoa(skipN),
			Message:      msg,
		})
	}
}
