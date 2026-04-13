// internal/model/device.go
// 设备数据模型
// 记录客户端设备信息，支持匿名和已登录设备
package model

import "time"

// Device 设备模型
type Device struct {
	ID           uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	UUID         string    `gorm:"type:char(36);uniqueIndex;not null" json:"uuid"`
	UserID       *uint     `gorm:"index" json:"user_id"`
	Platform     string    `gorm:"type:varchar(20);index" json:"platform"`
	DeviceModel  string    `gorm:"type:varchar(100)" json:"device_model"`
	OSVersion    string    `gorm:"type:varchar(20)" json:"os_version"`
	AppVersion   string    `gorm:"type:varchar(20)" json:"app_version"`
	LastActiveAt time.Time `json:"last_active_at"`
	Status       int8      `gorm:"default:1" json:"status"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (Device) TableName() string { return "device" }

// DeviceInitReq 设备初始化请求
// 客户端App启动时上报
type DeviceInitReq struct {
	UUID        string `json:"uuid" binding:"required"`         // 设备唯一标识
	Platform    string `json:"platform" binding:"required"`     // ios/android/other
	DeviceModel string `json:"device_model"`                    // iPhone 15 Pro / Galaxy S24
	OSVersion   string `json:"os_version"`                      // iOS 18.2 / Android 14
	AppVersion  string `json:"app_version"`                     // 1.0.0
}

// DeviceHeartbeatReq 设备心跳请求
type DeviceHeartbeatReq struct {
	UUID string `json:"uuid" binding:"required"`
}
