// internal/model/record.go
// 记录数据模型
// 对应数据库record表，存储用户的每笔收支记录
package model

import "time"

// Record 记录模型
// 每条记录对应一笔收入或支出
// UUID字段用于客户端去重，确保同步时不重复插入
type Record struct {
	ID               uint      `gorm:"primaryKey;autoIncrement" json:"id"`                        // 记录ID
	UUID             string    `gorm:"type:char(36);uniqueIndex;not null" json:"uuid"`            // 客户端UUID，用于去重同步
	UserID           uint      `gorm:"index;not null" json:"user_id"`                             // 所属用户
	LedgerID         *uint     `gorm:"index" json:"ledger_id"`                                    // 所属账本(预留)
	CategoryID       uint      `gorm:"index;not null" json:"category_id"`                         // 分类ID
	Title            string    `gorm:"type:varchar(100);not null" json:"title"`                   // 标题
	Amount           float64   `gorm:"type:decimal(12,2);not null" json:"amount"`                 // 金额(正数)
	Type             string    `gorm:"type:enum('income','expense');not null" json:"type"`        // 类型: income=收入, expense=支出
	Note             string    `gorm:"type:varchar(500);default:''" json:"note"`                  // 备注
	RecordDate       time.Time `gorm:"type:date;not null;index" json:"record_date"`               // 记录日期
	ClientCreatedAt  *time.Time `json:"client_created_at"`                                        // 客户端创建时间(用于同步排序)
	Status           int8      `gorm:"default:1" json:"status"`                                   // 状态: 0=删除, 1=正常
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`

	// 关联查询时自动填充的字段（不存入record表）
	CategoryName string `gorm:"-" json:"category_name,omitempty"` // 分类名称（查询时填充）
	CategoryIcon string `gorm:"-" json:"category_icon,omitempty"` // 分类图标（查询时填充）
}

// TableName 指定表名
func (Record) TableName() string {
	return "record"
}

// RecordCreateReq 创建记录的请求结构
type RecordCreateReq struct {
	UUID        string  `json:"uuid" binding:"required"`                                  // 客户端UUID
	CategoryID  uint    `json:"category_id" binding:"required"`                           // 分类ID
	Title       string  `json:"title" binding:"required,max=100"`                         // 标题
	Amount      float64 `json:"amount" binding:"required,gt=0"`                           // 金额，必须大于0
	Type        string  `json:"type" binding:"required,oneof=income expense"`             // 类型
	Note        string  `json:"note" binding:"max=500"`                                   // 备注
	RecordDate  string  `json:"record_date" binding:"required"`                           // 记录日期 YYYY-MM-DD
}

// RecordUpdateReq 更新记录的请求结构
type RecordUpdateReq struct {
	CategoryID *uint    `json:"category_id"`                             // 分类ID
	Title      *string  `json:"title" binding:"omitempty,max=100"`       // 标题
	Amount     *float64 `json:"amount" binding:"omitempty,gt=0"`         // 金额
	Type       *string  `json:"type" binding:"omitempty,oneof=income expense"` // 类型
	Note       *string  `json:"note" binding:"omitempty,max=500"`       // 备注
	RecordDate *string  `json:"record_date"`                             // 记录日期
}

// RecordSyncReq 批量同步请求结构
type RecordSyncReq struct {
	Records []RecordCreateReq `json:"records" binding:"required,min=1,max=100"` // 待同步的记录列表，最多100条
}
