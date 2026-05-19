package tenant

import (
	"context"
	"errors"

	"github.com/idrac/idrac-admin/internal/model"
	"gorm.io/gorm"
)

type Service struct {
	db *gorm.DB
}

func New(db *gorm.DB) *Service { return &Service{db: db} }

// List 列出全部租户
func (s *Service) List() ([]*model.Tenant, error) {
	var list []*model.Tenant
	err := s.db.Order("id ASC").Find(&list).Error
	return list, err
}

// Save 创建/更新
func (s *Service) Save(t *model.Tenant) error {
	if t.Name == "" {
		return errors.New("租户名不能为空")
	}
	if t.ID == 0 {
		return s.db.Create(t).Error
	}
	return s.db.Save(t).Error
}

func (s *Service) Delete(id uint64) error {
	if id == 0 {
		return errors.New("不能删除默认租户")
	}
	return s.db.Delete(&model.Tenant{}, id).Error
}

// AccessibleTenants 当前用户可见的租户列表
// - super_admin / auditor 可见所有 + 默认租户
// - 其他用户仅可见自己 tenant_id 所在的租户（如果 tenant_id=0 视为默认）
func (s *Service) AccessibleTenants(role string, userTenantID uint64) ([]*model.Tenant, error) {
	def := &model.Tenant{Name: "默认", Status: 1}
	def.ID = 0
	if role == model.RoleSuperAdmin || role == model.RoleAuditor {
		list, err := s.List()
		if err != nil {
			return nil, err
		}
		return append([]*model.Tenant{def}, list...), nil
	}
	if userTenantID == 0 {
		return []*model.Tenant{def}, nil
	}
	var t model.Tenant
	if err := s.db.First(&t, userTenantID).Error; err != nil {
		return []*model.Tenant{def}, nil
	}
	return []*model.Tenant{&t}, nil
}

// CanAccess 用户是否可访问目标租户
func (s *Service) CanAccess(role string, userTenantID, target uint64) bool {
	if role == model.RoleSuperAdmin || role == model.RoleAuditor {
		return true
	}
	return userTenantID == target
}

// FilterTenantScope GORM scope helper：注入 tenant_id 过滤
// 当 tenant != 0 时附加 where；tenant == 0 且 includeDefault 控制是否仅默认
func FilterTenantScope(role string, tenantID uint64) func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		// super_admin/auditor + tenant=0：表示「全部」
		if (role == model.RoleSuperAdmin || role == model.RoleAuditor) && tenantID == 0 {
			return db
		}
		return db.Where("tenant_id = ?", tenantID)
	}
}

// SetUserTenant 修改用户的默认租户（管理员或自己）
func (s *Service) SetUserTenant(_ context.Context, userID, tenantID uint64) error {
	return s.db.Model(&model.User{}).Where("id = ?", userID).
		Update("tenant_id", tenantID).Error
}
