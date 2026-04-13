// internal/model/role.go
// 角色数据模型
package model

import "time"

// Role 角色模型
type Role struct {
	ID          uint         `gorm:"primaryKey;autoIncrement" json:"id"`
	Name        string       `gorm:"type:varchar(50);not null" json:"name"`
	Code        string       `gorm:"type:varchar(50);uniqueIndex;not null" json:"code"`
	Description string       `gorm:"type:varchar(200)" json:"description"`
	IsPreset    bool         `gorm:"default:false" json:"is_preset"`
	Status      int8         `gorm:"default:1" json:"status"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
	Permissions []Permission `gorm:"many2many:role_permission" json:"permissions,omitempty"`
}

func (Role) TableName() string { return "role" }

// RolePermission 角色-权限关联
type RolePermission struct {
	RoleID       uint `gorm:"primaryKey"`
	PermissionID uint `gorm:"primaryKey"`
}

func (RolePermission) TableName() string { return "role_permission" }

// AdminRole 管理员-角色关联
type AdminRole struct {
	AdminID uint `gorm:"primaryKey"`
	RoleID  uint `gorm:"primaryKey"`
}

func (AdminRole) TableName() string { return "admin_role" }

// RoleCreateReq 创建角色请求
type RoleCreateReq struct {
	Name        string `json:"name" binding:"required,max=50"`
	Code        string `json:"code" binding:"required,max=50"`
	Description string `json:"description" binding:"max=200"`
	Permissions []uint `json:"permissions" binding:"required"`
}

// RoleUpdateReq 更新角色请求
type RoleUpdateReq struct {
	Name        *string `json:"name" binding:"omitempty,max=50"`
	Description *string `json:"description" binding:"omitempty,max=200"`
	Permissions *[]uint `json:"permissions"`
	Status      *int8   `json:"status"`
}

// RoleListItem 角色列表项（含权限数）
type RoleListItem struct {
	ID            uint      `json:"id"`
	Name          string    `json:"name"`
	Code          string    `json:"code"`
	Description   string    `json:"description"`
	IsPreset      bool      `json:"is_preset"`
	PermissionIDs []uint    `json:"permissions"`
	Status        int8      `json:"status"`
	CreatedAt     time.Time `json:"created_at"`
}
