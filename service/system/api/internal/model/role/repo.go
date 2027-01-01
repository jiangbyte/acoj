package role

import (
	"context"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/jiangbyte/acoj/common/paging"
)

// Repo 角色数据访问。
type Repo struct {
	db *gorm.DB
}

func NewRepo(db *gorm.DB) *Repo { return &Repo{db: db} }

func (r *Repo) withCtx(ctx context.Context) *gorm.DB { return r.db.WithContext(ctx) }

func (r *Repo) FindById(ctx context.Context, id uint64) (*SysRole, error) {
	var role SysRole
	err := r.withCtx(ctx).Where("id = ?", id).First(&role).Error
	if err != nil {
		return nil, err
	}
	return &role, nil
}

func (r *Repo) ListByIds(ctx context.Context, ids []uint64) ([]SysRole, error) {
	ids = paging.UniqueUint64s(ids)
	if len(ids) == 0 {
		return nil, nil
	}
	var list []SysRole
	if err := paging.SafeIn(ids, func(part []uint64) error {
		var chunk []SysRole
		if err := r.withCtx(ctx).Where("id IN ?", part).Find(&chunk).Error; err != nil {
			return err
		}
		list = append(list, chunk...)
		return nil
	}); err != nil {
		return nil, err
	}
	return list, nil
}

func (r *Repo) Page(ctx context.Context, name, code string, status int64, hasStatus bool, offset, limit int) ([]SysRole, int64, error) {
	q := r.withCtx(ctx).Model(&SysRole{})
	if name != "" {
		q = q.Where("name LIKE ?", "%"+name+"%")
	}
	if code != "" {
		q = q.Where("code = ?", code)
	}
	if hasStatus {
		q = q.Where("status = ?", status)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []SysRole
	err := q.Order("created_at desc").Offset(offset).Limit(limit).Find(&list).Error
	return list, total, err
}

func (r *Repo) Create(ctx context.Context, role *SysRole) error {
	return r.withCtx(ctx).Create(role).Error
}

func (r *Repo) Save(ctx context.Context, role *SysRole) error {
	return r.withCtx(ctx).Where("id = ?", role.Id).Save(role).Error
}

func (r *Repo) Delete(ctx context.Context, ids []uint64) error {
	ids = paging.UniqueUint64s(ids)
	if len(ids) == 0 {
		return nil
	}
	if err := paging.SafeIn(ids, func(part []uint64) error {
		if err := r.withCtx(ctx).Where("id IN ?", part).Delete(&SysRole{}).Error; err != nil {
			return err
		}
		return nil
	}); err != nil {
		return err
	}
	return nil
}

func (r *Repo) BindResources(ctx context.Context, rows []RelRoleResource) error {
	if len(rows) == 0 {
		return nil
	}
	return r.withCtx(ctx).Clauses(clause.OnConflict{DoNothing: true}).CreateInBatches(rows, paging.WriteSize).Error
}

func (r *Repo) UnbindResources(ctx context.Context, roleId uint64, resourceIds []uint64) error {
	resourceIds = paging.UniqueUint64s(resourceIds)
	if roleId == 0 || len(resourceIds) == 0 {
		return nil
	}
	if err := paging.SafeIn(resourceIds, func(part []uint64) error {
		if err := r.withCtx(ctx).Where("role_id = ? AND resource_id IN ?", roleId, part).Delete(&RelRoleResource{}).Error; err != nil {
			return err
		}
		return nil
	}); err != nil {
		return err
	}
	return nil
}

// DeleteRelationsByRoleIds 删除角色的资源关联。
func (r *Repo) DeleteRelationsByRoleIds(ctx context.Context, roleIds []uint64) error {
	roleIds = paging.UniqueUint64s(roleIds)
	if len(roleIds) == 0 {
		return nil
	}
	if err := paging.SafeIn(roleIds, func(part []uint64) error {
		if err := r.withCtx(ctx).Where("role_id IN ?", part).Delete(&RelRoleResource{}).Error; err != nil {
			return err
		}
		return nil
	}); err != nil {
		return err
	}
	return nil
}

// DeleteRelationsByResourceIds 删除资源侧的角色关联。
func (r *Repo) DeleteRelationsByResourceIds(ctx context.Context, resourceIds []uint64) error {
	resourceIds = paging.UniqueUint64s(resourceIds)
	if len(resourceIds) == 0 {
		return nil
	}
	if err := paging.SafeIn(resourceIds, func(part []uint64) error {
		if err := r.withCtx(ctx).Where("resource_id IN ?", part).Delete(&RelRoleResource{}).Error; err != nil {
			return err
		}
		return nil
	}); err != nil {
		return err
	}
	return nil
}

// ReplaceOrgs 全量替换角色指定部门（先删后插）。
func (r *Repo) ReplaceOrgs(ctx context.Context, roleId uint64, rows []RelRoleOrg) error {
	if roleId == 0 {
		return nil
	}
	if err := r.withCtx(ctx).Where("role_id = ?", roleId).Delete(&RelRoleOrg{}).Error; err != nil {
		return err
	}
	if len(rows) == 0 {
		return nil
	}
	return r.withCtx(ctx).CreateInBatches(rows, paging.WriteSize).Error
}

// DeleteOrgsByOrgIds 删除指向这些组织的角色部门关联。
func (r *Repo) DeleteOrgsByOrgIds(ctx context.Context, orgIds []uint64) error {
	orgIds = paging.UniqueUint64s(orgIds)
	if len(orgIds) == 0 {
		return nil
	}
	if err := paging.SafeIn(orgIds, func(part []uint64) error {
		if err := r.withCtx(ctx).Where("org_id IN ?", part).Delete(&RelRoleOrg{}).Error; err != nil {
			return err
		}
		return nil
	}); err != nil {
		return err
	}
	return nil
}

// DeleteOrgsByRoleIds 删除角色的指定部门关联。
func (r *Repo) DeleteOrgsByRoleIds(ctx context.Context, roleIds []uint64) error {
	roleIds = paging.UniqueUint64s(roleIds)
	if len(roleIds) == 0 {
		return nil
	}
	if err := paging.SafeIn(roleIds, func(part []uint64) error {
		if err := r.withCtx(ctx).Where("role_id IN ?", part).Delete(&RelRoleOrg{}).Error; err != nil {
			return err
		}
		return nil
	}); err != nil {
		return err
	}
	return nil
}

// ListOrgIdsByRoleId 列出角色指定部门。
func (r *Repo) ListOrgIdsByRoleId(ctx context.Context, roleId uint64) ([]uint64, error) {
	if roleId == 0 {
		return nil, nil
	}
	var ids []uint64
	err := r.withCtx(ctx).Model(&RelRoleOrg{}).Where("role_id = ?", roleId).Pluck("org_id", &ids).Error
	return ids, err
}

// ListResourceIdsByRoleId 列出角色已绑定资源 ID（详情回显勾选）。
func (r *Repo) ListResourceIdsByRoleId(ctx context.Context, roleId uint64) ([]uint64, error) {
	if roleId == 0 {
		return nil, nil
	}
	var ids []uint64
	err := r.withCtx(ctx).Model(&RelRoleResource{}).Where("role_id = ?", roleId).Pluck("resource_id", &ids).Error
	return ids, err
}

// ListOrgIdsByRoleIds 批量列出角色指定部门，返回 roleId -> orgIds。
func (r *Repo) ListOrgIdsByRoleIds(ctx context.Context, roleIds []uint64) (map[uint64][]uint64, error) {
	roleIds = paging.UniqueUint64s(roleIds)
	out := make(map[uint64][]uint64)
	if len(roleIds) == 0 {
		return out, nil
	}
	if err := paging.SafeIn(roleIds, func(part []uint64) error {
		var rows []RelRoleOrg
		if err := r.withCtx(ctx).Select("role_id", "org_id").Where("role_id IN ?", part).Find(&rows).Error; err != nil {
			return err
		}
		for _, row := range rows {
			out[row.RoleId] = append(out[row.RoleId], row.OrgId)
		}
		return nil
	}); err != nil {
		return nil, err
	}
	return out, nil
}

// ListEnabledByUserId 查出用户已启用角色（含 data_scope），禁止 N+1。
func (r *Repo) ListEnabledByUserId(ctx context.Context, userId uint64) ([]SysRole, error) {
	if userId == 0 {
		return nil, nil
	}
	m, err := r.ListEnabledByUserIds(ctx, []uint64{userId})
	if err != nil {
		return nil, err
	}
	return m[userId], nil
}

// userRoleRow JOIN 批量拉用户启用角色时的中间行。
type userRoleRow struct {
	UserId uint64 `gorm:"column:user_id"`
	SysRole
}

// ListEnabledByUserIds 按用户 ID 批量查出已启用角色；IN 超限分批，禁止循环单查。
func (r *Repo) ListEnabledByUserIds(ctx context.Context, userIds []uint64) (map[uint64][]SysRole, error) {
	userIds = paging.UniqueUint64s(userIds)
	out := make(map[uint64][]SysRole, len(userIds))
	if len(userIds) == 0 {
		return out, nil
	}
	// 1. 分批 IN + JOIN，一次取出多用户角色
	if err := paging.SafeIn(userIds, func(part []uint64) error {
		var rows []userRoleRow
		// 手写 JOIN：避免先查关联再按行查角色
		if err := r.withCtx(ctx).Raw(`
select ur.user_id,
       r.id, r.name, r.code, r.data_scope, r.remark, r.status, r.created_by, r.updated_by, r.created_at, r.updated_at
from sys_role r
inner join rel_user_role ur on ur.role_id = r.id
where ur.user_id in ? and r.status = 1
`, part).Scan(&rows).Error; err != nil {
			return err
		}
		for i := range rows {
			uid := rows[i].UserId
			out[uid] = append(out[uid], rows[i].SysRole)
		}
		return nil
	}); err != nil {
		return nil, err
	}
	// 2. 无角色的用户保留空切片，调用方可不区分缺省
	for _, id := range userIds {
		if _, ok := out[id]; !ok {
			out[id] = nil
		}
	}
	return out, nil
}
