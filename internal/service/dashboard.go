// internal/service/dashboard.go
// 数据大盘业务逻辑层
package service

import (
	"time"

	"github.com/ledger-app/backend/internal/pkg/database"
)

type DashboardService struct{}

func NewDashboardService() *DashboardService {
	return &DashboardService{}
}

// DashboardOverview 大盘概览数据
type DashboardOverview struct {
	TotalUsers       int64   `json:"total_users"`
	TodayNewUsers    int64   `json:"today_new_users"`
	TotalRecords     int64   `json:"total_records"`
	TodayNewRecords  int64   `json:"today_new_records"`
	TotalIncome      float64 `json:"total_income"`
	TotalExpense     float64 `json:"total_expense"`
	TotalBalance     float64 `json:"total_balance"`
	TotalDevices     int64   `json:"total_devices"`
	LoggedInDevices  int64   `json:"logged_in_devices"`
	AnonymousDevices int64   `json:"anonymous_devices"`
}

// GetOverview 获取大盘概览数据
func (s *DashboardService) GetOverview() (*DashboardOverview, error) {
	today := time.Now().Format("2006-01-02")
	data := &DashboardOverview{}

	// 用户数
	database.DB.Table("user").Count(&data.TotalUsers)
	database.DB.Table("user").Where("DATE(created_at) = ?", today).Count(&data.TodayNewUsers)

	// 记录数
	database.DB.Table("record").Where("status = 1").Count(&data.TotalRecords)
	database.DB.Table("record").Where("status = 1 AND DATE(created_at) = ?", today).Count(&data.TodayNewRecords)

	// 收支
	database.DB.Table("record").Where("status = 1 AND type = 'income'").Select("COALESCE(SUM(amount), 0)").Scan(&data.TotalIncome)
	database.DB.Table("record").Where("status = 1 AND type = 'expense'").Select("COALESCE(SUM(amount), 0)").Scan(&data.TotalExpense)
	data.TotalBalance = data.TotalIncome - data.TotalExpense

	// 设备
	database.DB.Table("device").Count(&data.TotalDevices)
	database.DB.Table("device").Where("user_id IS NOT NULL").Count(&data.LoggedInDevices)
	database.DB.Table("device").Where("user_id IS NULL").Count(&data.AnonymousDevices)

	return data, nil
}

// TrendPoint 趋势数据点
type TrendPoint struct {
	Label string  `json:"label"`
	Count int64   `json:"count"`
	Amount float64 `json:"amount"`
}

// TrendResult 趋势结果
type TrendResult struct {
	UserTrend   []TrendPoint `json:"user_trend"`
	RecordTrend []TrendPoint `json:"record_trend"`
	IncomeTrend []TrendPoint `json:"income_trend"`
	ExpenseTrend []TrendPoint `json:"expense_trend"`
}

// GetTrend 获取趋势数据（近30天）
func (s *DashboardService) GetTrend() (*TrendResult, error) {
	result := &TrendResult{}

	// 近30天用户注册趋势
	database.DB.Table("user").
		Select("DATE(created_at) as label, COUNT(*) as count").
		Where("created_at >= DATE_SUB(CURDATE(), INTERVAL 30 DAY)").
		Group("label").Order("label").
		Scan(&result.UserTrend)

	// 近30天记录数量趋势
	database.DB.Table("record").
		Select("DATE(created_at) as label, COUNT(*) as count").
		Where("status = 1 AND created_at >= DATE_SUB(CURDATE(), INTERVAL 30 DAY)").
		Group("label").Order("label").
		Scan(&result.RecordTrend)

	// 近30天收入趋势
	database.DB.Table("record").
		Select("DATE(record_date) as label, COALESCE(SUM(amount), 0) as amount").
		Where("status = 1 AND type = 'income' AND record_date >= DATE_SUB(CURDATE(), INTERVAL 30 DAY)").
		Group("label").Order("label").
		Scan(&result.IncomeTrend)

	// 近30天支出趋势
	database.DB.Table("record").
		Select("DATE(record_date) as label, COALESCE(SUM(amount), 0) as amount").
		Where("status = 1 AND type = 'expense' AND record_date >= DATE_SUB(CURDATE(), INTERVAL 30 DAY)").
		Group("label").Order("label").
		Scan(&result.ExpenseTrend)

	return result, nil
}

// CategoryStatItem 分类统计项
type CategoryStatItem struct {
	Name       string  `json:"name"`
	Icon       string  `json:"icon"`
	Amount     float64 `json:"amount"`
	Percentage float64 `json:"percentage"`
}

// GetCategoryBreakdown 获取分类占比
func (s *DashboardService) GetCategoryBreakdown(recordType string) ([]CategoryStatItem, error) {
	var total float64
	database.DB.Table("record").
		Where("status = 1 AND type = ?", recordType).
		Select("COALESCE(SUM(amount), 0)").Scan(&total)

	var items []CategoryStatItem
	database.DB.Table("record").
		Select("category.name, category.icon, SUM(record.amount) as amount").
		Joins("JOIN category ON record.category_id = category.id").
		Where("record.status = 1 AND record.type = ?", recordType).
		Group("category.id, category.name, category.icon").
		Order("amount DESC").
		Scan(&items)

	for i := range items {
		if total > 0 {
			items[i].Percentage = (items[i].Amount / total) * 100
		}
	}

	return items, nil
}

// DevicePlatform 设备平台统计
type DevicePlatform struct {
	Platform string `json:"platform"`
	Count    int64  `json:"count"`
}

// DeviceModel 设备型号统计
type DeviceModel struct {
	Model string `json:"model"`
	Count int64  `json:"count"`
}

// GetDevicePlatform 获取设备平台分布
func (s *DashboardService) GetDevicePlatform() ([]DevicePlatform, error) {
	var items []DevicePlatform
	database.DB.Table("device").
		Select("COALESCE(platform, 'unknown') as platform, COUNT(*) as count").
		Group("platform").
		Order("count DESC").
		Scan(&items)
	return items, nil
}

// GetDeviceModels 获取设备型号列表（按平台筛选）
func (s *DashboardService) GetDeviceModels(platform string) ([]DeviceModel, error) {
	var items []DeviceModel
	query := database.DB.Table("device").
		Select("COALESCE(device_model, 'unknown') as model, COUNT(*) as count").
		Where("device_model IS NOT NULL AND device_model != ''")

	if platform != "" {
		query = query.Where("platform = ?", platform)
	}

	query.Group("device_model").Order("count DESC").Scan(&items)
	return items, nil
}
