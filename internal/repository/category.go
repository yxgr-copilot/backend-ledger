// internal/repository/category.go
// 分类数据访问层
// 封装所有对category表的数据库操作
package repository

import (
	"github.com/ledger-app/backend/internal/model"
	"github.com/ledger-app/backend/internal/pkg/database"
)

// CategoryRepository 分类仓库
type CategoryRepository struct{}

// NewCategoryRepository 创建分类仓库实例
func NewCategoryRepository() *CategoryRepository {
	return &CategoryRepository{}
}

// GetDefaultCategories 获取系统预设分类列表
func (r *CategoryRepository) GetDefaultCategories(categoryType *string) ([]model.Category, error) {
	var categories []model.Category
	query := database.DB.Where("is_default = 1 AND status = 1")
	if categoryType != nil {
		query = query.Where("type = ?", *categoryType)
	}
	err := query.Order("sort_order ASC").Find(&categories).Error
	return categories, err
}

// GetUserCategories 获取用户的自定义分类列表
func (r *CategoryRepository) GetUserCategories(userID uint, categoryType *string) ([]model.Category, error) {
	var categories []model.Category
	query := database.DB.Where("user_id = ? AND status = 1", userID)
	if categoryType != nil {
		query = query.Where("type = ?", *categoryType)
	}
	err := query.Order("created_at ASC").Find(&categories).Error
	return categories, err
}

// GetAllCategories 获取用户可见的所有分类（预设+自定义）
func (r *CategoryRepository) GetAllCategories(userID uint, categoryType *string) ([]model.Category, []model.Category, error) {
	// 预设分类
	var defaultCats []model.Category
	queryDefault := database.DB.Where("is_default = 1 AND status = 1")
	if categoryType != nil {
		queryDefault = queryDefault.Where("type = ?", *categoryType)
	}
	if err := queryDefault.Order("sort_order ASC").Find(&defaultCats).Error; err != nil {
		return nil, nil, err
	}

	// 用户自定义分类
	var userCats []model.Category
	queryUser := database.DB.Where("user_id = ? AND status = 1", userID)
	if categoryType != nil {
		queryUser = queryUser.Where("type = ?", *categoryType)
	}
	if err := queryUser.Order("created_at ASC").Find(&userCats).Error; err != nil {
		return nil, nil, err
	}

	return defaultCats, userCats, nil
}

// FindByID 根据ID查找分类
func (r *CategoryRepository) FindByID(id uint) (*model.Category, error) {
	var category model.Category
	err := database.DB.First(&category, id).Error
	if err != nil {
		return nil, err
	}
	return &category, nil
}

// Create 创建自定义分类
func (r *CategoryRepository) Create(category *model.Category) error {
	return database.DB.Create(category).Error
}

// Update 更新自定义分类（只能更新自己的）
func (r *CategoryRepository) Update(userID, id uint, fields map[string]interface{}) error {
	return database.DB.Model(&model.Category{}).
		Where("id = ? AND user_id = ? AND is_default = 0", id, userID).
		Updates(fields).Error
}

// Delete 删除自定义分类（软删除）
func (r *CategoryRepository) Delete(userID, id uint) error {
	return database.DB.Model(&model.Category{}).
		Where("id = ? AND user_id = ? AND is_default = 0", id, userID).
		Update("status", 0).Error
}
