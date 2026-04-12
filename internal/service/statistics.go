// internal/service/statistics.go
// 统计业务逻辑层
// 处理月度汇总、分类占比、趋势数据等统计功能
package service

import (
	"time"

	"github.com/ledger-app/backend/internal/repository"
)

// StatisticsService 统计服务
type StatisticsService struct {
	recordRepo *repository.RecordRepository
}

// NewStatisticsService 创建统计服务实例
func NewStatisticsService() *StatisticsService {
	return &StatisticsService{
		recordRepo: repository.NewRecordRepository(),
	}
}

// MonthlySummary 月度汇总数据
type MonthlySummary struct {
	Year              int     `json:"year"`                // 年份
	Month             int     `json:"month"`               // 月份
	TotalIncome       float64 `json:"total_income"`        // 总收入
	TotalExpense      float64 `json:"total_expense"`       // 总支出
	Balance           float64 `json:"balance"`             // 结余
	DailyAvgExpense   float64 `json:"daily_avg_expense"`   // 日均支出
	RecordCount       int64   `json:"record_count"`        // 记录数量
	TopExpenseCategory *CategoryStat `json:"top_expense_category"` // 最大支出分类
}

// CategoryStat 分类统计
type CategoryStat struct {
	Name   string  `json:"name"`   // 分类名称
	Amount float64 `json:"amount"` // 金额
}

// CategoryBreakdown 分类占比结果
type CategoryBreakdown struct {
	Total      float64                `json:"total"`      // 总金额
	Categories []CategoryDetailStat   `json:"categories"` // 分类详情列表
}

// CategoryDetailStat 分类详细统计
type CategoryDetailStat struct {
	ID         uint    `json:"id"`         // 分类ID
	Name       string  `json:"name"`       // 分类名称
	Icon       string  `json:"icon"`       // 分类图标
	Amount     float64 `json:"amount"`     // 金额
	Percentage float64 `json:"percentage"` // 占比百分比
}

// TrendData 趋势数据（用于折线图）
type TrendData struct {
	Labels   []string  `json:"labels"`   // 标签（月份或日期）
	Income   []float64 `json:"income"`   // 收入数据
	Expense  []float64 `json:"expense"`  // 支出数据
}

// GetMonthlySummary 获取月度汇总
func (s *StatisticsService) GetMonthlySummary(userID uint, year, month int) (*MonthlySummary, error) {
	income, expense, count, err := s.recordRepo.GetMonthlySummary(userID, year, month)
	if err != nil {
		return nil, err
	}

	// 计算日均支出
	daysInMonth := time.Date(year, time.Month(month)+1, 0, 0, 0, 0, 0, time.Local).Day()
	dailyAvg := 0.0
	if daysInMonth > 0 {
		dailyAvg = expense / float64(daysInMonth)
	}

	// 获取最大支出分类
	startDate := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.Local)
	endDate := startDate.AddDate(0, 1, -1)
	breakdown, _ := s.recordRepo.GetCategoryBreakdown(userID, "expense", startDate, endDate)

	var topCategory *CategoryStat
	if len(breakdown) > 0 {
		topCategory = &CategoryStat{
			Name:   breakdown[0]["name"].(string),
			Amount: breakdown[0]["amount"].(float64),
		}
	}

	return &MonthlySummary{
		Year:               year,
		Month:              month,
		TotalIncome:        income,
		TotalExpense:       expense,
		Balance:            income - expense,
		DailyAvgExpense:    dailyAvg,
		RecordCount:        count,
		TopExpenseCategory: topCategory,
	}, nil
}

// GetCategoryBreakdown 获取分类占比
func (s *StatisticsService) GetCategoryBreakdown(userID uint, year, month int, recordType string) (*CategoryBreakdown, error) {
	startDate := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.Local)
	endDate := startDate.AddDate(0, 1, -1)

	results, err := s.recordRepo.GetCategoryBreakdown(userID, recordType, startDate, endDate)
	if err != nil {
		return nil, err
	}

	var total float64
	var categories []CategoryDetailStat

	for _, r := range results {
		amount := r["amount"].(float64)
		total += amount

		categories = append(categories, CategoryDetailStat{
			ID:     r["id"].(uint),
			Name:   r["name"].(string),
			Icon:   r["icon"].(string),
			Amount: amount,
		})
	}

	// 计算占比
	for i := range categories {
		if total > 0 {
			categories[i].Percentage = (categories[i].Amount / total) * 100
		}
	}

	return &CategoryBreakdown{
		Total:      total,
		Categories: categories,
	}, nil
}

// GetTrendData 获取趋势数据
func (s *StatisticsService) GetTrendData(userID uint, year int, recordType string, monthly bool) (*TrendData, error) {
	// 获取指定类型的趋势数据
	labels, amounts, err := s.recordRepo.GetTrendData(userID, year, recordType, monthly)
	if err != nil {
		return nil, err
	}

	trend := &TrendData{
		Labels: labels,
	}

	if recordType == "income" {
		trend.Income = amounts
		// 同时获取支出数据
		_, expenseAmounts, _ := s.recordRepo.GetTrendData(userID, year, "expense", monthly)
		trend.Expense = expenseAmounts
	} else {
		trend.Expense = amounts
		// 同时获取收入数据
		_, incomeAmounts, _ := s.recordRepo.GetTrendData(userID, year, "income", monthly)
		trend.Income = incomeAmounts
	}

	return trend, nil
}
