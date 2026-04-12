// internal/model/category.go
// 分类数据模型
// 对应数据库category表，支持系统预设分类和用户自定义分类
package model

import "time"

// Category 分类模型
// is_default=1且user_id=NULL为系统预设分类
// is_default=0且user_id有值为用户自定义分类
type Category struct {
	ID        uint      `gorm:"primaryKey;autoIncrement" json:"id"`                  // 分类ID
	UserID    *uint     `gorm:"index" json:"user_id"`                                // 用户ID，NULL表示系统预设
	Name      string    `gorm:"type:varchar(50);not null" json:"name"`               // 分类名称
	Icon      string    `gorm:"type:varchar(100);default:default" json:"icon"`       // 图标标识(SF Symbols名称)
	Type      string    `gorm:"type:enum('income','expense');not null;index" json:"type"` // 类型: income=收入, expense=支出
	SortOrder int       `gorm:"default:0" json:"sort_order"`                         // 排序权重，越小越靠前
	IsDefault bool      `gorm:"default:false;index" json:"is_default"`               // 是否系统预设
	Status    int8      `gorm:"default:1" json:"status"`                             // 状态: 0=禁用, 1=正常
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName 指定表名
func (Category) TableName() string {
	return "category"
}

// CategoryCreateReq 创建自定义分类请求
type CategoryCreateReq struct {
	Name string `json:"name" binding:"required,max=50"`                    // 分类名称
	Icon string `json:"icon" binding:"required,max=100"`                   // 图标标识
	Type string `json:"type" binding:"required,oneof=income expense"`     // 类型
}

// CategoryUpdateReq 更新自定义分类请求
type CategoryUpdateReq struct {
	Name *string `json:"name" binding:"omitempty,max=50"`    // 分类名称
	Icon *string `json:"icon" binding:"omitempty,max=100"`   // 图标标识
}
