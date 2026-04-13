// internal/service/admin.go
// 管理员业务逻辑层
package service

import (
	"errors"

	"github.com/ledger-app/backend/internal/model"
	"github.com/ledger-app/backend/internal/pkg/jwt"
	"github.com/ledger-app/backend/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

type AdminService struct {
	adminRepo *repository.AdminRepository
}

func NewAdminService() *AdminService {
	return &AdminService{
		adminRepo: repository.NewAdminRepository(),
	}
}

// Login 管理员登录
// 验证密码 → 查询角色和权限 → 生成Token
func (s *AdminService) Login(req *model.AdminLoginReq) (*model.AdminLoginResp, error) {
	// 查找管理员
	admin, err := s.adminRepo.FindByUsername(req.Username)
	if err != nil {
		return nil, errors.New("用户名或密码错误")
	}

	// 检查状态
	if admin.Status != 1 {
		return nil, errors.New("账号已被禁用")
	}

	// 验证密码
	if err := bcrypt.CompareHashAndPassword([]byte(admin.PasswordHash), []byte(req.Password)); err != nil {
		return nil, errors.New("用户名或密码错误")
	}

	// 查询角色标识
	roleCodes, _ := s.adminRepo.GetAdminRoleCodes(admin.ID)

	// 查询权限标识
	permCodes, _ := s.adminRepo.GetAdminPermissions(admin.ID)

	// 生成Token
	token, err := jwt.GenerateToken(admin.ID, admin.Username)
	if err != nil {
		return nil, errors.New("生成Token失败")
	}

	return &model.AdminLoginResp{
		Token:       token,
		AdminID:     admin.ID,
		Username:    admin.Username,
		Roles:       roleCodes,
		Permissions: permCodes,
	}, nil
}

// GetProfile 获取管理员信息（含角色和权限）
func (s *AdminService) GetProfile(adminID uint) (*model.AdminLoginResp, error) {
	admin, err := s.adminRepo.FindByID(adminID)
	if err != nil {
		return nil, errors.New("管理员不存在")
	}

	roleCodes, _ := s.adminRepo.GetAdminRoleCodes(adminID)
	permCodes, _ := s.adminRepo.GetAdminPermissions(adminID)

	return &model.AdminLoginResp{
		AdminID:     admin.ID,
		Username:    admin.Username,
		Roles:       roleCodes,
		Permissions: permCodes,
	}, nil
}

// List 获取管理员列表
func (s *AdminService) List(page, size int) ([]model.AdminListItem, int64, error) {
	return s.adminRepo.List(page, size)
}

// Create 创建管理员
func (s *AdminService) Create(req *model.AdminCreateReq) error {
	// 检查用户名是否已存在
	existing, _ := s.adminRepo.FindByUsername(req.Username)
	if existing != nil {
		return errors.New("用户名已存在")
	}

	// 哈希密码
	hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return errors.New("密码加密失败")
	}

	admin := &model.Admin{
		Username:     req.Username,
		PasswordHash: string(hashed),
		Status:       1,
	}

	if err := s.adminRepo.Create(admin); err != nil {
		return errors.New("创建管理员失败")
	}

	// 分配角色
	if len(req.Roles) > 0 {
		s.adminRepo.SetRoles(admin.ID, req.Roles)
	}

	return nil
}

// UpdateRoles 更新管理员角色
func (s *AdminService) UpdateRoles(adminID uint, roleIDs []uint) error {
	return s.adminRepo.SetRoles(adminID, roleIDs)
}

// UpdateStatus 更新管理员状态
func (s *AdminService) UpdateStatus(adminID uint, status int8) error {
	return s.adminRepo.UpdateStatus(adminID, status)
}

// Delete 删除管理员
func (s *AdminService) Delete(adminID uint) error {
	return s.adminRepo.Delete(adminID)
}
