// internal/repository/budget.go
// 预算数据访问层
// 封装所有对budget表的数据库操作
package repository

import (
	"github.com/ledger-app/backend/internal/model"
	"github.com/ledger-app/backend/internal/pkg/database"
)

// BudgetRepository 预算仓库
type BudgetRepository struct{}

// NewBudgetRepository 创建预算仓库实例
func NewBudgetRepository() *BudgetRepository {
	return &BudgetRepository{}
}

// Create 创建预算
func (r *BudgetRepository) Create(budget *model.Budget) error {
	return database.DB.Create(budget).Error
}

// FindByID 根据ID查找预算
func (r *BudgetRepository) FindByID(userID, id uint) (*model.Budget, error) {
	var budget model.Budget
	err := database.DB.Where("id = ? AND user_id = ? AND status = 1", id, userID).First(&budget).Error
	if err != nil {
		return nil, err
	}
	return &budget, nil
}

// List 获取用户的预算列表
func (r *BudgetRepository) List(userID uint, periodType *string) ([]model.Budget, error) {
	var budgets []model.Budget
	query := database.DB.Where("user_id = ? AND status = 1", userID)
	if periodType != nil {
		query = query.Where("period_type = ?", *periodType)
	}
	err := query.Order("created_at DESC").Find(&budgets).Error
	return budgets, err
}

// Update 更新预算
func (r *BudgetRepository) Update(budget *model.Budget) error {
	return database.DB.Save(budget).Error
}

// UpdateFields 更新指定字段
func (r *BudgetRepository) UpdateFields(userID, id uint, fields map[string]interface{}) error {
	return database.DB.Model(&model.Budget{}).
		Where("id = ? AND user_id = ?", id, userID).
		Updates(fields).Error
}

// SoftDelete 软删除预算
func (r *BudgetRepository) SoftDelete(userID, id uint) error {
	return database.DB.Model(&model.Budget{}).
		Where("id = ? AND user_id = ?", id, userID).
		Update("status", 0).Error
}
