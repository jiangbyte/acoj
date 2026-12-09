package org

import (
	"context"
	"errors"
	"sort"

	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"

	"github.com/jiangbyte/light-gozero/common/authctx"
	"github.com/jiangbyte/light-gozero/common/batchutil"
	"github.com/jiangbyte/light-gozero/common/convert"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/idconvert"
	"github.com/jiangbyte/light-gozero/common/operlog"
	"github.com/jiangbyte/light-gozero/common/perm"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/logic/datascope"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/model"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"
)

type OrgDeleteLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewOrgDeleteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *OrgDeleteLogic {
	return &OrgDeleteLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *OrgDeleteLogic) OrgDelete(req *types.IdsReq) error {
	uid := authctx.UserId(l.ctx)
	if err := l.svcCtx.RbacGuard.Require(l.ctx, uid, perm.SystemOrgDelete); err != nil {
		return err
	}
	ids, err := batchutil.CapRequestIDs(req.Ids)
	if err != nil {
		return err
	}
	idInts, err := idconvert.ParseIDs(ids)
	if err != nil {
		return errorx.New(400, "id 格式错误")
	}
	if len(idInts) == 0 {
		return errorx.New(400, "缺少 ids")
	}
	sort.Slice(idInts, func(i, j int) bool { return idInts[i] < idInts[j] })
	orgs, err := l.svcCtx.Repo.Org.ListByIds(l.ctx, idInts)
	if err != nil {
		return err
	}
	if len(orgs) != len(idInts) {
		return errorx.New(404, "组织不存在")
	}
	scope, err := l.svcCtx.RbacGuard.ResolveDataScope(l.ctx, uid)
	if err != nil {
		return err
	}
	sess, _ := authctx.SessionFrom(l.ctx)
	for i := range orgs {
		if err := datascope.AllowOrg(scope, sess.OrgId, idconvert.FormatID(orgs[i].Id)); err != nil {
			return err
		}
	}
	if err := l.svcCtx.Repo.Transaction(l.ctx, func(tx *model.Repo) error {
		for _, id := range idInts {
			if _, err := tx.Org.FindByIdForUpdate(l.ctx, id); err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return errorx.New(404, "组织不存在")
				}
				return err
			}
		}
		n, err := tx.Org.CountChildren(l.ctx, idInts)
		if err != nil {
			return err
		}
		if n > 0 {
			return errorx.New(400, "组织存在子节点，无法删除")
		}
		u, err := tx.User.CountByOrgIds(l.ctx, idInts)
		if err != nil {
			return err
		}
		if u > 0 {
			return errorx.New(400, "组织下仍有用户，无法删除")
		}
		return tx.Org.Delete(l.ctx, idInts)
	}); err != nil {
		return err
	}
	operlog.SetSummary(l.ctx, "删除组织 "+convert.Int64ToString(int64(len(idInts)))+" 个")
	return nil
}
