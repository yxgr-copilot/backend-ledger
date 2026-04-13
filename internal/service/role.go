// internal/service/role.go
// 角色业务逻辑层
package service

import (
	"errors"

	"github.com/ledger-app/backend/internal/model"
	"github.com/ledger-app/backend/internal/repository"
)

type RoleService struct {
	roleRepo       *repository.RoleRepository
	permRepo       *repository.PermissionRepository
}

func NewRoleService() *RoleService {
	return &RoleService{
		roleRepo: repository.NewRoleRepository(),
		permRepo: repository.NewPermissionRepository(),
	}
}

// ListPermissions 获取所有权限（按模块分组）
func (s *RoleService) ListPermissions() ([]model.PermissionGroup, error) {
	return s.permRepo.ListByModule()
}

// ListRoles 获取所有角色
func (s *RoleService) ListRoles() ([]model.RoleListItem, error) {
	return s.roleRepo.ListAll()
}

// CreateRole 创建自定义角色
func (s *RoleService) CreateRole(req *model.RoleCreateReq) error {
	role := &model.Role{
		Name:        req.Name,
		Code:        req.Code,
		Description: req.Description,
		IsPreset:    false,
		Status:      1,
	}

	if err := s.roleRepo.Create(role); err != nil {
		return errors.New("创建角色失败")
	}

	// 设置权限
	if len(req.Permissions) > 0 {
		s.roleRepo.SetPermissions(role.ID, req.Permissions)
	}

	return nil
}

// UpdateRole 更新角色
func (s *RoleService) UpdateRole(id uint, req *model.RoleUpdateReq) error {
	role, err := s.roleRepo.FindByID(id)
	if err != nil {
		return errors.New("角色不存在")
	}

	// 更新字段
	if req.Name != nil {
		role.Name = *req.Name
	}
	if req.Description != nil {
		role.Description = *req.Description
	}
	if req.Status != nil {
		role.Status = *req.Status
	}

	if err := s.roleRepo.Update(role); err != nil {
		return errors.New("更新角色失败")
	}

	// 更新权限
	if req.Permissions != nil {
		s.roleRepo.SetPermissions(id, *req.Permissions)
	}

	return nil
}

// DeleteRole 删除角色（仅自定义角色）
func (s *RoleService) DeleteRole(id uint) error {
	role, err := s.roleRepo.FindByID(id)
	if err != nil {
		return errors.New("角色不存在")
	}
	if role.IsPreset {
		return errors.New("预设角色不可删除")
	}
	return s.roleRepo.Delete(id)
}
