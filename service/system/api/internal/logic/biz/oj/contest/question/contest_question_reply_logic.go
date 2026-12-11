package question

import (
	"context"
	"strings"
	"time"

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

type ContestQuestionReplyLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewContestQuestionReplyLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ContestQuestionReplyLogic {
	return &ContestQuestionReplyLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

/**
 * 回复竞赛提问，可选公开答疑。
 */
func (l *ContestQuestionReplyLogic) ContestQuestionReply(req *types.OjContestQuestionReplyReq) error {
	// 1. 权限与提问
	if err := l.svcCtx.RbacGuard.Require(l.ctx, reqctx.UserId(l.ctx), perm.OjContestUpdate); err != nil {
		return err
	}
	id, err := convert.ParseID(req.Id)
	if err != nil || id == 0 {
		return errorx.New(400, "提问 ID 无效")
	}
	row, err := l.svcCtx.OjRepo.FindContestQuestionById(l.ctx, id)
	if err != nil || row == nil {
		return errorx.New(404, "提问不存在")
	}
	reply := strings.TrimSpace(req.ReplyContent)
	if reply == "" {
		return errorx.New(400, "回复内容不能为空")
	}
	isPublic, _ := convert.Int64FromStringDef(req.IsPublic, row.IsPublic)
	if isPublic != 1 {
		isPublic = 0
	}

	// 2. 落库回复
	uid, _ := convert.ParseID(reqctx.UserId(l.ctx))
	now := time.Now()
	if err := l.svcCtx.OjRepo.UpdateContestQuestion(l.ctx, id, map[string]any{
		"reply_content": reply,
		"replied_by":    uid,
		"replied_at":    now,
		"status":        ojmodel.QuestionStatusReplied,
		"is_public":     isPublic,
	}); err != nil {
		return err
	}
	audit.SetSummary(l.ctx, "回复竞赛提问「"+row.Title+"」")
	return nil
}
