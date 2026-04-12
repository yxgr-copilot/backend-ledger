// internal/repository/record.go
// 记录数据访问层
// 封装所有对record表的数据库操作
package repository

import (
	"time"

	"github.com/ledger-app/backend/internal/model"
	"github.com/ledger-app/backend/internal/pkg/database"
)

// RecordRepository 记录仓库
type RecordRepository struct{}

// NewRecordRepository 创建记录仓库实例
func NewRecordRepository() *RecordRepository {
	return &RecordRepository{}
}

// Create 创建记录
func (r *RecordRepository) Create(record *model.Record) error {
	return database.DB.Create(record).Error
}

// FindByID 根据ID查找记录（只返回正常状态的）
func (r *RecordRepository) FindByID(userID, id uint) (*model.Record, error) {
	var record model.Record
	err := database.DB.Where("id = ? AND user_id = ? AND status = 1", id, userID).
		Preload("Category").First(&record).Error
	if err != nil {
		return nil, err
	}
	return &record, nil
}

// FindByUUID 根据UUID查找记录（用于同步去重）
func (r *RecordRepository) FindByUUID(uuid string) (*model.Record, error) {
	var record model.Record
	err := database.DB.Where("uuid = ?", uuid).First(&record).Error
	if err != nil {
		return nil, err
	}
	return &record, nil
}

// List 获取记录列表（分页+筛选）
func (r *RecordRepository) List(userID uint, page, size int, recordType *string, categoryID *uint, startDate, endDate *time.Time) ([]model.Record, int64, error) {
	var records []model.Record
	var total int64

	// 构建查询条件
	query := database.DB.Model(&model.Record{}).Where("user_id = ? AND status = 1", userID)

	// 类型筛选
	if recordType != nil {
		query = query.Where("type = ?", *recordType)
	}

	// 分类筛选
	if categoryID != nil {
		query = query.Where("category_id = ?", *categoryID)
	}

	// 日期范围筛选
	if startDate != nil {
		query = query.Where("record_date >= ?", startDate.Format("2006-01-02"))
	}
	if endDate != nil {
		query = query.Where("record_date <= ?", endDate.Format("2006-01-02"))
	}

	// 获取总数
	query.Count(&total)

	// 分页查询，按日期倒序
	offset := (page - 1) * size
	err := query.Order("record_date DESC, created_at DESC").
		Offset(offset).Limit(size).
		Find(&records).Error

	return records, total, err
}

// Update 更新记录
func (r *RecordRepository) Update(record *model.Record) error {
	return database.DB.Save(record).Error
}

// SoftDelete 软删除记录（将status设为0）
func (r *RecordRepository) SoftDelete(userID, id uint) error {
	return database.DB.Model(&model.Record{}).
		Where("id = ? AND user_id = ?", id, userID).
		Update("status", 0).Error
}

// GetSpentByCategory 在指定日期范围内按分类统计支出
func (r *RecordRepository) GetSpentByCategory(userID uint, categoryID *uint, startDate, endDate time.Time) (float64, error) {
	var total float64
	query := database.DB.Model(&model.Record{}).
		Where("user_id = ? AND type = 'expense' AND status = 1", userID).
		Where("record_date >= ? AND record_date <= ?", startDate, endDate)

	if categoryID != nil {
		query = query.Where("category_id = ?", *categoryID)
	}

	err := query.Select("COALESCE(SUM(amount), 0)").Scan(&total).Error
	return total, err
}

// GetMonthlySummary 获取月度汇总数据
func (r *RecordRepository) GetMonthlySummary(userID uint, year, month int) (income, expense float64, count int64, err error) {
	// 计算月份范围
	startDate := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.Local)
	endDate := startDate.AddDate(0, 1, -1) // 月末

	baseQuery := database.DB.Model(&model.Record{}).
		Where("user_id = ? AND status = 1", userID).
		Where("record_date >= ? AND record_date <= ?", startDate, endDate)

	// 统计收入
	baseQuery.Where("type = 'income'").Select("COALESCE(SUM(amount), 0)").Scan(&income)

	// 统计支出
	baseQuery.Where("type = 'expense'").Select("COALESCE(SUM(amount), 0)").Scan(&expense)

	// 统计记录数
	baseQuery.Count(&count)

	return
}

// GetCategoryBreakdown 获取分类占比数据
func (r *RecordRepository) GetCategoryBreakdown(userID uint, recordType string, startDate, endDate time.Time) ([]map[string]interface{}, error) {
	var results []map[string]interface{}

	err := database.DB.Model(&model.Record{}).
		Select("category.id, category.name, category.icon, SUM(record.amount) as amount").
		Joins("LEFT JOIN category ON record.category_id = category.id").
		Where("record.user_id = ? AND record.type = ? AND record.status = 1", userID, recordType).
		Where("record.record_date >= ? AND record.record_date <= ?", startDate, endDate).
		Group("category.id, category.name, category.icon").
		Order("amount DESC").
		Scan(&results).Error

	return results, err
}

// GetTrendData 获取趋势数据（按月/日聚合）
func (r *RecordRepository) GetTrendData(userID uint, year int, recordType string, monthly bool) ([]string, []float64, error) {
	type TrendResult struct {
		Label string
		Total float64
	}

	var results []TrendResult
	var dateFormat string
	if monthly {
		dateFormat = "%Y-%m" // 按月聚合
	} else {
		dateFormat = "%Y-%m-%d" // 按日聚合
	}

	startDate := time.Date(year, 1, 1, 0, 0, 0, 0, time.Local)
	endDate := time.Date(year, 12, 31, 23, 59, 59, 0, time.Local)

	err := database.DB.Model(&model.Record{}).
		Select("DATE_FORMAT(record_date, ?) as label, SUM(amount) as total", dateFormat).
		Where("user_id = ? AND type = ? AND status = 1", userID, recordType).
		Where("record_date >= ? AND record_date <= ?", startDate, endDate).
		Group("label").
		Order("label").
		Scan(&results).Error

	labels := make([]string, len(results))
	totals := make([]float64, len(results))
	for i, r := range results {
		labels[i] = r.Label
		totals[i] = r.Total
	}

	return labels, totals, err
}
