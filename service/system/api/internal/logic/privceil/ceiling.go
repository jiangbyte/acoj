package privceil

import (
	"context"

	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/idconvert"
	"github.com/jiangbyte/light-gozero/common/rbac"
	rolemodel "github.com/jiangbyte/light-gozero/service/system/api/internal/model/role"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
)

// 受保护角色编码：禁止非超管分配/删除/抽空。
const (
	CodeSuperAdmin = "super_admin"
)

// IsProtectedRoleCode 是否内置保护角色。
func IsProtectedRoleCode(code string) bool {
	return code == CodeSuperAdmin
}

// OperatorHasSuperAdmin 操作者是否持有超管角色。
func OperatorHasSuperAdmin(ctx context.Context, svcCtx *svc.ServiceContext, operatorUserId string) (bool, error) {
	uid, err := idconvert.ParseID(operatorUserId)
	if err != nil || uid == 0 {
		return false, errorx.New(401, "未登录")
	}
	roles, err := svcCtx.Repo.Role.ListEnabledByUserId(ctx, uid)
	if err != nil {
		return false, err
	}
	for i := range roles {
		if IsProtectedRoleCode(roles[i].Code) {
			return true, nil
		}
	}
	return false, nil
}

// AssertCanAssignRoles 校验可分配角色：权限 ⊆ 操作者；保护角色仅超管可赋。
func AssertCanAssignRoles(ctx context.Context, svcCtx *svc.ServiceContext, operatorUserId string, roles []rolemodel.SysRole) error {
	if len(roles) == 0 {
		return nil
	}
	isSuper, err := OperatorHasSuperAdmin(ctx, svcCtx, operatorUserId)
	if err != nil {
		return err
	}
	opPerms, err := svcCtx.RbacGuard.ListPerms(ctx, operatorUserId)
	if err != nil {
		return err
	}
	opSet := make(map[string]struct{}, len(opPerms))
	for _, p := range opPerms {
		opSet[p] = struct{}{}
	}

	roleIDs := make([]uint64, 0, len(roles))
	for i := range roles {
		if IsProtectedRoleCode(roles[i].Code) && !isSuper {
			return errorx.New(403, "无权分配保护角色")
		}
		roleIDs = append(roleIDs, roles[i].Id)
	}
	if isSuper {
		return nil
	}
	permByRole, err := svcCtx.Repo.Resource.ListPermCodesByRoleIds(ctx, roleIDs)
	if err != nil {
		return err
	}
	for _, role := range roles {
		for _, code := range permByRole[role.Id] {
			if code == "" {
				continue
			}
			if _, ok := opSet[code]; !ok {
				return errorx.New(403, "不能分配超出自身权限的角色")
			}
		}
	}
	return nil
}

// AssertCanBindResources 校验可绑资源 ⊆ 操作者资源（超管豁免）。
func AssertCanBindResources(ctx context.Context, svcCtx *svc.ServiceContext, operatorUserId string, resourceIds []uint64) error {
	isSuper, err := OperatorHasSuperAdmin(ctx, svcCtx, operatorUserId)
	if err != nil {
		return err
	}
	if isSuper {
		return nil
	}
	uid, err := idconvert.ParseID(operatorUserId)
	if err != nil || uid == 0 {
		return errorx.New(401, "未登录")
	}
	owned, err := svcCtx.Repo.Resource.ListByUser(ctx, uid)
	if err != nil {
		return err
	}
	set := make(map[uint64]struct{}, len(owned))
	for i := range owned {
		set[owned[i].Id] = struct{}{}
	}
	for _, rid := range resourceIds {
		if _, ok := set[rid]; !ok {
			return errorx.New(403, "不能绑定超出自身资源的权限")
		}
	}
	return nil
}

// AssertCanGrantDataScope 授予的数据范围不得严于操作者（无全局则不可授全局）。
func AssertCanGrantDataScope(opScope *rbac.DataScopeResult, grant int64) error {
	if grant == rolemodel.DataScopeAll {
		if opScope == nil || !opScope.All {
			return errorx.New(403, "无权授予全局数据范围")
		}
	}
	return nil
}

// AssertCanMutateRole 非超管不可删改保护角色；不可改保护角色编码。
func AssertCanMutateRole(ctx context.Context, svcCtx *svc.ServiceContext, operatorUserId string, role *rolemodel.SysRole, newCode string) error {
	if role == nil {
		return errorx.New(404, "角色不存在")
	}
	if !IsProtectedRoleCode(role.Code) && (newCode == "" || !IsProtectedRoleCode(newCode)) {
		return nil
	}
	isSuper, err := OperatorHasSuperAdmin(ctx, svcCtx, operatorUserId)
	if err != nil {
		return err
	}
	return assertMutateProtectedRole(isSuper, role, newCode)
}

// AssertCanMutateRoles 批量删改角色前校验；操作者超管身份只查一次。
func AssertCanMutateRoles(ctx context.Context, svcCtx *svc.ServiceContext, operatorUserId string, roles []rolemodel.SysRole) error {
	if len(roles) == 0 {
		return nil
	}
	needSuper := false
	for i := range roles {
		if IsProtectedRoleCode(roles[i].Code) {
			needSuper = true
			break
		}
	}
	var isSuper bool
	if needSuper {
		var err error
		isSuper, err = OperatorHasSuperAdmin(ctx, svcCtx, operatorUserId)
		if err != nil {
			return err
		}
	}
	for i := range roles {
		if err := assertMutateProtectedRole(isSuper, &roles[i], ""); err != nil {
			return err
		}
	}
	return nil
}

func assertMutateProtectedRole(isSuper bool, role *rolemodel.SysRole, newCode string) error {
	if role == nil {
		return errorx.New(404, "角色不存在")
	}
	if !IsProtectedRoleCode(role.Code) && (newCode == "" || !IsProtectedRoleCode(newCode)) {
		return nil
	}
	if !isSuper {
		return errorx.New(403, "无权变更保护角色")
	}
	if newCode != "" && newCode != role.Code && IsProtectedRoleCode(role.Code) {
		return errorx.New(403, "保护角色编码不可修改")
	}
	return nil
}

// AssertCanMutateUser 禁止自删；目标持保护角色时仅超管可删改。
func AssertCanMutateUser(ctx context.Context, svcCtx *svc.ServiceContext, operatorUserId string, targetUserId uint64, allowSelf bool) error {
	return AssertCanMutateUsers(ctx, svcCtx, operatorUserId, []uint64{targetUserId}, allowSelf)
}

// AssertCanMutateUsers 批量校验可删改用户：角色一次 IN 查出，操作者超管只解析一次。
func AssertCanMutateUsers(ctx context.Context, svcCtx *svc.ServiceContext, operatorUserId string, targetUserIds []uint64, allowSelf bool) error {
	// 1. 解析操作者并拦截自删
	opID, err := idconvert.ParseID(operatorUserId)
	if err != nil || opID == 0 {
		return errorx.New(401, "未登录")
	}
	if len(targetUserIds) == 0 {
		return nil
	}
	for _, tid := range targetUserIds {
		if !allowSelf && opID == tid {
			return errorx.New(403, "不能操作自己的账号")
		}
	}
	// 2. 批量加载目标用户启用角色，禁止循环单查
	rolesByUser, err := svcCtx.Repo.Role.ListEnabledByUserIds(ctx, targetUserIds)
	if err != nil {
		return err
	}
	needSuper := false
	for _, tid := range targetUserIds {
		for _, role := range rolesByUser[tid] {
			if IsProtectedRoleCode(role.Code) {
				needSuper = true
				break
			}
		}
		if needSuper {
			break
		}
	}
	if !needSuper {
		return nil
	}
	// 3. 存在保护账号时，操作者超管身份只查一次
	isSuper, err := OperatorHasSuperAdmin(ctx, svcCtx, operatorUserId)
	if err != nil {
		return err
	}
	if isSuper {
		return nil
	}
	return errorx.New(403, "无权操作保护账号")
}
