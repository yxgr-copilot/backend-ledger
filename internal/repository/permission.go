// internal/repository/permission.go
// 权限数据访问层
package repository

import (
	"github.com/ledger-app/backend/internal/model"
	"github.com/ledger-app/backend/internal/pkg/database"
)

type PermissionRepository struct{}

func NewPermissionRepository() *PermissionRepository {
	return &PermissionRepository{}
}

// ListAll 获取所有权限列表
func (r *PermissionRepository) ListAll() ([]model.Permission, error) {
	var perms []model.Permission
	err := database.DB.Where("status = 1").Order("module ASC, id ASC").Find(&perms).Error
	return perms, err
}

// ListByModule 按模块分组获取权限
func (r *PermissionRepository) ListByModule() ([]model.PermissionGroup, error) {
	perms, err := r.ListAll()
	if err != nil {
		return nil, err
	}

	groupMap := make(map[string][]model.Permission)
	var order []string
	for _, p := range perms {
		if _, exists := groupMap[p.Module]; !exists {
			order = append(order, p.Module)
		}
		groupMap[p.Module] = append(groupMap[p.Module], p)
	}

	groups := make([]model.PermissionGroup, 0, len(order))
	for _, module := range order {
		groups = append(groups, model.PermissionGroup{
			Module:      module,
			Permissions: groupMap[module],
		})
	}
	return groups, nil
}
