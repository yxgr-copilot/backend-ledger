// internal/repository/role.go
// 角色数据访问层
package repository

import (
	"github.com/ledger-app/backend/internal/model"
	"github.com/ledger-app/backend/internal/pkg/database"
)

type RoleRepository struct{}

func NewRoleRepository() *RoleRepository {
	return &RoleRepository{}
}

// ListAll 获取所有角色（含权限ID列表）
func (r *RoleRepository) ListAll() ([]model.RoleListItem, error) {
	var roles []model.Role
	err := database.DB.Preload("Permissions").Order("is_preset DESC, id ASC").Find(&roles).Error
	if err != nil {
		return nil, err
	}

	items := make([]model.RoleListItem, len(roles))
	for i, role := range roles {
		permIDs := make([]uint, len(role.Permissions))
		for j, p := range role.Permissions {
			permIDs[j] = p.ID
		}
		items[i] = model.RoleListItem{
			ID:            role.ID,
			Name:          role.Name,
			Code:          role.Code,
			Description:   role.Description,
			IsPreset:      role.IsPreset,
			PermissionIDs: permIDs,
			Status:        role.Status,
			CreatedAt:     role.CreatedAt,
		}
	}
	return items, nil
}

// FindByID 查找角色（含权限）
func (r *RoleRepository) FindByID(id uint) (*model.Role, error) {
	var role model.Role
	err := database.DB.Preload("Permissions").First(&role, id).Error
	if err != nil {
		return nil, err
	}
	return &role, nil
}

// Create 创建角色
func (r *RoleRepository) Create(role *model.Role) error {
	return database.DB.Create(role).Error
}

// Update 更新角色基本信息
func (r *RoleRepository) Update(role *model.Role) error {
	return database.DB.Save(role).Error
}

// UpdateStatus 更新角色状态
func (r *RoleRepository) UpdateStatus(id uint, status int8) error {
	return database.DB.Model(&model.Role{}).Where("id = ?", id).Update("status", status).Error
}

// Delete 删除角色（仅自定义角色）
func (r *RoleRepository) Delete(id uint) error {
	return database.DB.Where("id = ? AND is_preset = 0", id).Delete(&model.Role{}).Error
}

// SetPermissions 设置角色权限
func (r *RoleRepository) SetPermissions(roleID uint, permIDs []uint) error {
	// 先删除旧关联
	if err := database.DB.Where("role_id = ?", roleID).Delete(&model.RolePermission{}).Error; err != nil {
		return err
	}
	// 插入新关联
	for _, permID := range permIDs {
		rp := model.RolePermission{RoleID: roleID, PermissionID: permID}
		if err := database.DB.Create(&rp).Error; err != nil {
			return err
		}
	}
	return nil
}
