// internal/model/admin.go
// 管理员数据模型
// 与用户表完全独立的管理员认证体系
package model

import "time"

// Admin 管理员模型
type Admin struct {
	ID           uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	Username     string    `gorm:"type:varchar(50);uniqueIndex;not null" json:"username"`
	PasswordHash string    `gorm:"type:varchar(255);not null" json:"-"` // 不序列化到JSON
	Status       int8      `gorm:"default:1" json:"status"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`

	// 关联查询时填充
	Roles       []Role       `gorm:"many2many:admin_role" json:"roles,omitempty"`
	Permissions []Permission `gorm:"-" json:"permissions,omitempty"` // 通过角色计算得出
}

func (Admin) TableName() string { return "admin" }

// AdminLoginReq 管理员登录请求
type AdminLoginReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// AdminCreateReq 创建管理员请求
type AdminCreateReq struct {
	Username string `json:"username" binding:"required,min=3,max=50"`
	Password string `json:"password" binding:"required,min=6,max=32"`
	Roles    []uint `json:"roles" binding:"required"`
}

// AdminUpdateReq 更新管理员请求
type AdminUpdateReq struct {
	Roles  *[]uint `json:"roles"`
	Status *int8   `json:"status"`
}

// AdminLoginResp 管理员登录响应
type AdminLoginResp struct {
	Token       string   `json:"token"`
	AdminID     uint     `json:"admin_id"`
	Username    string   `json:"username"`
	Roles       []string `json:"roles"`
	Permissions []string `json:"permissions"`
}

// AdminListItem 管理员列表项
type AdminListItem struct {
	ID        uint      `json:"id"`
	Username  string    `json:"username"`
	Roles     []string  `json:"roles"`
	Status    int8      `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}
