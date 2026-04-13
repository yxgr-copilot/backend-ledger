// internal/repository/admin.go
// 管理员数据访问层
package repository

import (
	"github.com/ledger-app/backend/internal/model"
	"github.com/ledger-app/backend/internal/pkg/database"
)

type AdminRepository struct{}

func NewAdminRepository() *AdminRepository {
	return &AdminRepository{}
}

// FindByUsername 通过用户名查找管理员
func (r *AdminRepository) FindByUsername(username string) (*model.Admin, error) {
	var admin model.Admin
	err := database.DB.Where("username = ?", username).First(&admin).Error
	if err != nil {
		return nil, err
	}
	return &admin, nil
}

// FindByID 查找管理员（含角色）
func (r *AdminRepository) FindByID(id uint) (*model.Admin, error) {
	var admin model.Admin
	err := database.DB.Preload("Roles").First(&admin, id).Error
	if err != nil {
		return nil, err
	}
	return &admin, nil
}

// GetAdminPermissions 获取管理员的所有权限（所有角色权限的并集）
func (r *AdminRepository) GetAdminPermissions(adminID uint) ([]string, error) {
	var codes []string
	err := database.DB.Table("permission").
		Select("DISTINCT permission.code").
		Joins("JOIN role_permission rp ON rp.permission_id = permission.id").
		Joins("JOIN admin_role ar ON ar.role_id = rp.role_id").
		Where("ar.admin_id = ? AND permission.status = 1", adminID).
		Scan(&codes).Error
	return codes, err
}

// GetAdminRoleCodes 获取管理员的角色标识
func (r *AdminRepository) GetAdminRoleCodes(adminID uint) ([]string, error) {
	var codes []string
	err := database.DB.Table("role").
		Select("role.code").
		Joins("JOIN admin_role ar ON ar.role_id = role.id").
		Where("ar.admin_id = ? AND role.status = 1", adminID).
		Scan(&codes).Error
	return codes, err
}

// List 获取管理员列表（分页）
func (r *AdminRepository) List(page, size int) ([]model.AdminListItem, int64, error) {
	var total int64
	database.DB.Table("admin").Count(&total)

	type result struct {
		ID        uint
		Username  string
		Roles     string // GROUP_CONCAT
		Status    int8
		CreatedAt string
	}

	var rows []result
	err := database.DB.Table("admin").
		Select("admin.id, admin.username, GROUP_CONCAT(role.name) as roles, admin.status, admin.created_at").
		Joins("LEFT JOIN admin_role ar ON ar.admin_id = admin.id").
		Joins("LEFT JOIN role ON role.id = ar.role_id").
		Group("admin.id").
		Offset((page - 1) * size).Limit(size).
		Scan(&rows).Error

	items := make([]model.AdminListItem, len(rows))
	for i, row := range rows {
		items[i] = model.AdminListItem{
			ID:       row.ID,
			Username: row.Username,
			Status:   row.Status,
		}
	}

	return items, total, err
}

// Create 创建管理员
func (r *AdminRepository) Create(admin *model.Admin) error {
	return database.DB.Create(admin).Error
}

// Update 更新管理员
func (r *AdminRepository) Update(admin *model.Admin) error {
	return database.DB.Save(admin).Error
}

// UpdateStatus 更新管理员状态
func (r *AdminRepository) UpdateStatus(id uint, status int8) error {
	return database.DB.Model(&model.Admin{}).Where("id = ?", id).Update("status", status).Error
}

// Delete 删除管理员
func (r *AdminRepository) Delete(id uint) error {
	return database.DB.Delete(&model.Admin{}, id).Error
}

// SetRoles 设置管理员角色
func (r *AdminRepository) SetRoles(adminID uint, roleIDs []uint) error {
	// 先删除旧关联
	if err := database.DB.Where("admin_id = ?", adminID).Delete(&model.AdminRole{}).Error; err != nil {
		return err
	}
	// 插入新关联
	for _, roleID := range roleIDs {
		ar := model.AdminRole{AdminID: adminID, RoleID: roleID}
		if err := database.DB.Create(&ar).Error; err != nil {
			return err
		}
	}
	return nil
}
