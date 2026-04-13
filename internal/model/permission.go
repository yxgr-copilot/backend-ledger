// internal/model/permission.go
// 权限数据模型
package model

// Permission 权限模型
type Permission struct {
	ID          uint   `gorm:"primaryKey;autoIncrement" json:"id"`
	Name        string `gorm:"type:varchar(50);not null" json:"name"`
	Code        string `gorm:"type:varchar(50);uniqueIndex;not null" json:"code"`
	Module      string `gorm:"type:varchar(30);not null;index" json:"module"`
	Description string `gorm:"type:varchar(200)" json:"description"`
	Status      int8   `gorm:"default:1" json:"status"`
}

func (Permission) TableName() string { return "permission" }

// PermissionGroup 按模块分组的权限
type PermissionGroup struct {
	Module      string       `json:"module"`
	Permissions []Permission `json:"permissions"`
}
