// internal/service/user.go
// 用户业务逻辑层
// 处理用户注册、登录、信息管理等业务逻辑
package service

import (
	"errors"
	"time"

	"github.com/ledger-app/backend/internal/model"
	"github.com/ledger-app/backend/internal/pkg/jwt"
	"github.com/ledger-app/backend/internal/pkg/utils"
	"github.com/ledger-app/backend/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

// UserService 用户服务
type UserService struct {
	userRepo *repository.UserRepository
}

// NewUserService 创建用户服务实例
func NewUserService() *UserService {
	return &UserService{
		userRepo: repository.NewUserRepository(),
	}
}

// Register 用户注册
// 流程: 检查邮箱是否已注册 -> 哈希密码 -> 更新用户信息 -> 生成Token
func (s *UserService) Register(req *model.UserRegisterReq) (uint, string, error) {
	// 检查邮箱是否已注册
	existingUser, _ := s.userRepo.FindByEmail(req.Email)
	if existingUser != nil && existingUser.Email != nil {
		return 0, "", errors.New("该邮箱已注册")
	}

	// 哈希密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return 0, "", errors.New("密码加密失败")
	}

	passwordHash := string(hashedPassword)

	// 查找或创建用户（通过UUID）
	user, err := s.userRepo.FindByUUID(req.UUID)
	if err != nil {
		// 用户不存在，创建新用户，自动生成UID
		user = &model.User{
			UUID: req.UUID,
			UID:  utils.GenerateUID(),
		}
	} else if user.UID == "" {
		// 已有用户但没有UID（旧数据），补上
		user.UID = utils.GenerateUID()
	}

	// 更新用户信息
	user.Username = &req.Username
	user.Email = &req.Email
	user.PasswordHash = &passwordHash
	user.Status = 1

	if err := s.userRepo.Update(user); err != nil {
		return 0, "", errors.New("注册失败")
	}

	// 生成Token
	token, err := jwt.GenerateToken(user.ID, req.Email)
	if err != nil {
		return 0, "", errors.New("生成Token失败")
	}

	return user.ID, token, nil
}

// Login 用户登录
// 流程: 查找用户 -> 验证密码 -> 生成Token
func (s *UserService) Login(req *model.UserLoginReq) (uint, int8, string, error) {
	// 查找用户
	user, err := s.userRepo.FindByEmail(req.Email)
	if err != nil {
		return 0, 0, "", errors.New("邮箱或密码错误")
	}

	// 验证密码
	if user.PasswordHash == nil {
		return 0, 0, "", errors.New("该账号未设置密码，请使用注册功能")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(*user.PasswordHash), []byte(req.Password)); err != nil {
		return 0, 0, "", errors.New("邮箱或密码错误")
	}

	// 检查账号状态
	if user.Status != 1 {
		return 0, 0, "", errors.New("账号已被禁用")
	}

	// 生成Token
	token, err := jwt.GenerateToken(user.ID, *user.Email)
	if err != nil {
		return 0, 0, "", errors.New("生成Token失败")
	}

	return user.ID, user.VipLevel, token, nil
}

// GetProfile 获取用户信息
func (s *UserService) GetProfile(userID uint) (*model.User, error) {
	return s.userRepo.FindByID(userID)
}

// UpdateProfile 更新用户信息
func (s *UserService) UpdateProfile(userID uint, req *model.UserUpdateReq) error {
	fields := make(map[string]interface{})

	if req.Username != nil {
		fields["username"] = *req.Username
	}
	if req.AvatarURL != nil {
		fields["avatar_url"] = *req.AvatarURL
	}

	if len(fields) == 0 {
		return errors.New("没有需要更新的字段")
	}

	return s.userRepo.UpdateFields(userID, fields)
}

// GetOrCreateByUUID 通过UUID获取或创建用户（未注册场景）
func (s *UserService) GetOrCreateByUUID(uuid string) (*model.User, error) {
	user, err := s.userRepo.FindByUUID(uuid)
	if err != nil {
		// 用户不存在，创建新用户
		user, err = s.userRepo.CreateByUUID(uuid)
		if err != nil {
			return nil, errors.New("创建用户失败")
		}
	}
	return user, nil
}

// UserRegisterReq 用户注册请求（额外定义，避免循环引用）
type UserRegisterReq = model.UserRegisterReq
type UserLoginReq = model.UserLoginReq
type UserUpdateReq = model.UserUpdateReq

// 在model包中补充这些结构体
func init() {
	// 确保time包被使用（避免编译错误）
	_ = time.Now
}
