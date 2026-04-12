// internal/service/budget.go
// 预算业务逻辑层
// 处理预算的创建、查询、更新、删除
package service

import (
	"errors"
	"time"

	"github.com/ledger-app/backend/internal/model"
	"github.com/ledger-app/backend/internal/repository"
)

// BudgetService 预算服务
type BudgetService struct {
	budgetRepo   *repository.BudgetRepository
	recordRepo   *repository.RecordRepository
	categoryRepo *repository.CategoryRepository
}

// NewBudgetService 创建预算服务实例
func NewBudgetService() *BudgetService {
	return &BudgetService{
		budgetRepo:   repository.NewBudgetRepository(),
		recordRepo:   repository.NewRecordRepository(),
		categoryRepo: repository.NewCategoryRepository(),
	}
}

// Create 创建预算
func (s *BudgetService) Create(userID uint, req *model.BudgetCreateReq) (*model.Budget, error) {
	// 解析开始日期
	startDate, err := time.Parse("2006-01-02", req.StartDate)
	if err != nil {
		return nil, errors.New("开始日期格式错误，应为 YYYY-MM-DD")
	}

	budget := &model.Budget{
		UserID:         userID,
		CategoryID:     req.CategoryID,
		Amount:         req.Amount,
		PeriodType:     req.PeriodType,
		StartDate:      startDate,
		AlertThreshold: 80,
		Status:         1,
	}

	// 设置结束日期
	if req.EndDate != "" {
		endDate, err := time.Parse("2006-01-02", req.EndDate)
		if err != nil {
			return nil, errors.New("结束日期格式错误")
		}
		budget.EndDate = &endDate
	}

	// 设置预警阈值
	if req.AlertThreshold > 0 {
		budget.AlertThreshold = req.AlertThreshold
	}

	if err := s.budgetRepo.Create(budget); err != nil {
		return nil, errors.New("创建预算失败")
	}

	return budget, nil
}

// List 获取预算列表（带已花费统计）
func (s *BudgetService) List(userID uint, periodType *string) ([]model.Budget, error) {
	budgets, err := s.budgetRepo.List(userID, periodType)
	if err != nil {
		return nil, err
	}

	// 为每个预算计算已花费金额
	for i := range budgets {
		// 确定统计的时间范围
		startDate := budgets[i].StartDate
		endDate := time.Now()
		if budgets[i].EndDate != nil {
			endDate = *budgets[i].EndDate
		}

		// 查询已花费金额
		spent, _ := s.recordRepo.GetSpentByCategory(userID, budgets[i].CategoryID, startDate, endDate)

		budgets[i].Spent = spent
		budgets[i].Remaining = budgets[i].Amount - spent
		if budgets[i].Amount > 0 {
			budgets[i].Percentage = (spent / budgets[i].Amount) * 100
		}
		budgets[i].Alert = budgets[i].Percentage >= float64(budgets[i].AlertThreshold)

		// 填充分类名称
		if budgets[i].CategoryID != nil {
			cat, err := s.categoryRepo.FindByID(*budgets[i].CategoryID)
			if err == nil {
				budgets[i].CategoryName = &cat.Name
			}
		} else {
			name := "总预算"
			budgets[i].CategoryName = &name
		}
	}

	return budgets, nil
}

// Update 更新预算
func (s *BudgetService) Update(userID, id uint, req *model.BudgetUpdateReq) error {
	fields := make(map[string]interface{})

	if req.Amount != nil {
		fields["amount"] = *req.Amount
	}
	if req.AlertThreshold != nil {
		fields["alert_threshold"] = *req.AlertThreshold
	}
	if req.EndDate != nil {
		t, err := time.Parse("2006-01-02", *req.EndDate)
		if err != nil {
			return errors.New("日期格式错误")
		}
		fields["end_date"] = t
	}

	if len(fields) == 0 {
		return errors.New("没有需要更新的字段")
	}

	return s.budgetRepo.UpdateFields(userID, id, fields)
}

// Delete 删除预算
func (s *BudgetService) Delete(userID, id uint) error {
	return s.budgetRepo.SoftDelete(userID, id)
}
