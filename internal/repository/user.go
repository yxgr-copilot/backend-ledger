// internal/repository/user.go
// 用户数据访问层
// 封装所有对user表的数据库操作
package repository

import (
	"github.com/ledger-app/backend/internal/model"
	"github.com/ledger-app/backend/internal/pkg/database"
)

// UserRepository 用户仓库
type UserRepository struct{}

// NewUserRepository 创建用户仓库实例
func NewUserRepository() *UserRepository {
	return &UserRepository{}
}

// CreateByUUID 通过UUID创建用户（未注册的设备首次使用）
func (r *UserRepository) CreateByUUID(uuid string) (*model.User, error) {
	user := &model.User{UUID: uuid}
	err := database.DB.Create(user).Error
	return user, err
}

// FindByUUID 通过UUID查找用户
func (r *UserRepository) FindByUUID(uuid string) (*model.User, error) {
	var user model.User
	err := database.DB.Where("uuid = ?", uuid).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// FindByEmail 通过邮箱查找用户（用于登录验证）
func (r *UserRepository) FindByEmail(email string) (*model.User, error) {
	var user model.User
	err := database.DB.Where("email = ?", email).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// FindByPhone 通过手机号查找用户
func (r *UserRepository) FindByPhone(phone string) (*model.User, error) {
	var user model.User
	err := database.DB.Where("phone = ?", phone).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// FindByID 通过ID查找用户
func (r *UserRepository) FindByID(id uint) (*model.User, error) {
	var user model.User
	err := database.DB.First(&user, id).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// Update 更新用户信息
func (r *UserRepository) Update(user *model.User) error {
	return database.DB.Save(user).Error
}

// UpdateFields 更新用户指定字段
func (r *UserRepository) UpdateFields(id uint, fields map[string]interface{}) error {
	return database.DB.Model(&model.User{}).Where("id = ?", id).Updates(fields).Error
}
