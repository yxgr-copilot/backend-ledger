// internal/model/ledger.go
// 账本数据模型（预留扩展）
// 对应数据库ledger表，未来支持多账本功能
package model

import "time"

// Ledger 账本模型
// 目前每个用户创建时自动创建一个默认账本
type Ledger struct {
	ID          uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID      uint      `gorm:"index;not null" json:"user_id"`
	Name        string    `gorm:"type:varchar(50);default:'默认账本'" json:"name"`
	Description string    `gorm:"type:varchar(200);default:''" json:"description"`
	Icon        string    `gorm:"type:varchar(100);default:'book'" json:"icon"`
	IsDefault   bool      `gorm:"default:true" json:"is_default"`
	Status      int8      `gorm:"default:1" json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// TableName 指定表名
func (Ledger) TableName() string {
	return "ledger"
}

// UserToken 用户Token模型
// 用于管理用户的登录态，支持多设备登录
type UserToken struct {
	ID         uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID     uint      `gorm:"index;not null" json:"user_id"`
	Token      string    `gorm:"type:varchar(500);not null;index:idx_token,prefix:100" json:"token"`
	DeviceInfo string    `gorm:"type:varchar(200);default:''" json:"device_info"`
	ExpireAt   time.Time `json:"expire_at"`
	Status     int8      `gorm:"default:1" json:"status"`
	CreatedAt  time.Time `json:"created_at"`
}

// TableName 指定表名
func (UserToken) TableName() string {
	return "user_token"
}
