// internal/model/budget.go
// 预算数据模型
// 对应数据库budget表，支持按日/周/月设置预算
package model

import "time"

// Budget 预算模型
// category_id=NULL表示总预算，有值表示按分类预算
type Budget struct {
	ID             uint      `gorm:"primaryKey;autoIncrement" json:"id"`                                  // 预算ID
	UserID         uint      `gorm:"index;not null" json:"user_id"`                                       // 所属用户
	CategoryID     *uint     `gorm:"index" json:"category_id"`                                            // 分类ID，NULL=总预算
	Amount         float64   `gorm:"type:decimal(12,2);not null" json:"amount"`                           // 预算金额
	PeriodType     string    `gorm:"type:enum('daily','weekly','monthly');not null;index" json:"period_type"` // 周期类型
	StartDate      time.Time `gorm:"type:date;not null" json:"start_date"`                                // 开始日期
	EndDate        *time.Time `gorm:"type:date" json:"end_date"`                                          // 结束日期，NULL=永久
	AlertThreshold int8      `gorm:"default:80" json:"alert_threshold"`                                   // 预警阈值百分比
	Status         int8      `gorm:"default:1" json:"status"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`

	// 关联查询时填充的字段
	CategoryName *string `gorm:"-" json:"category_name,omitempty"` // 分类名称
	Spent        float64 `gorm:"-" json:"spent,omitempty"`         // 已花费金额
	Remaining    float64 `gorm:"-" json:"remaining,omitempty"`     // 剩余金额
	Percentage   float64 `gorm:"-" json:"percentage,omitempty"`    // 已用百分比
	Alert        bool    `gorm:"-" json:"alert,omitempty"`         // 是否触发预警
}

// TableName 指定表名
func (Budget) TableName() string {
	return "budget"
}

// BudgetCreateReq 创建预算的请求结构
type BudgetCreateReq struct {
	CategoryID     *uint   `json:"category_id"`                                                // 分类ID，NULL=总预算
	Amount         float64 `json:"amount" binding:"required,gt=0"`                             // 预算金额
	PeriodType     string  `json:"period_type" binding:"required,oneof=daily weekly monthly"`  // 周期类型
	StartDate      string  `json:"start_date" binding:"required"`                              // 开始日期
	EndDate        string  `json:"end_date"`                                                    // 结束日期
	AlertThreshold int8    `json:"alert_threshold" binding:"omitempty,min=1,max=100"`          // 预警阈值
}

// BudgetUpdateReq 更新预算的请求结构
type BudgetUpdateReq struct {
	Amount         *float64 `json:"amount" binding:"omitempty,gt=0"`
	AlertThreshold *int8    `json:"alert_threshold" binding:"omitempty,min=1,max=100"`
	EndDate        *string  `json:"end_date"`
}
