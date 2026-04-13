// internal/repository/device.go
// 设备数据访问层
package repository

import (
	"time"

	"github.com/ledger-app/backend/internal/model"
	"github.com/ledger-app/backend/internal/pkg/database"
)

type DeviceRepository struct{}

func NewDeviceRepository() *DeviceRepository {
	return &DeviceRepository{}
}

// CreateOrUpdate 创建或更新设备记录
func (r *DeviceRepository) CreateOrUpdate(device *model.Device) error {
	existing, err := r.FindByUUID(device.UUID)
	if err != nil {
		// 不存在，创建新记录
		device.LastActiveAt = time.Now()
		return database.DB.Create(device).Error
	}

	// 已存在，更新字段
	existing.Platform = device.Platform
	existing.DeviceModel = device.DeviceModel
	existing.OSVersion = device.OSVersion
	existing.AppVersion = device.AppVersion
	existing.LastActiveAt = time.Now()

	// 如果传入了user_id且原记录没有，更新关联
	if device.UserID != nil && existing.UserID == nil {
		existing.UserID = device.UserID
	}

	return database.DB.Save(existing).Error
}

// FindByUUID 通过UUID查找设备
func (r *DeviceRepository) FindByUUID(uuid string) (*model.Device, error) {
	var device model.Device
	err := database.DB.Where("uuid = ?", uuid).First(&device).Error
	if err != nil {
		return nil, err
	}
	return &device, nil
}

// LinkUser 将设备关联到用户
func (r *DeviceRepository) LinkUser(uuid string, userID uint) error {
	return database.DB.Model(&model.Device{}).
		Where("uuid = ?", uuid).
		Update("user_id", userID).Error
}

// UpdateHeartbeat 更新设备活跃时间
func (r *DeviceRepository) UpdateHeartbeat(uuid string) error {
	return database.DB.Model(&model.Device{}).
		Where("uuid = ?", uuid).
		Update("last_active_at", time.Now()).Error
}

// GetByUserID 获取用户的所有设备
func (r *DeviceRepository) GetByUserID(userID uint) ([]model.Device, error) {
	var devices []model.Device
	err := database.DB.Where("user_id = ?", userID).
		Order("last_active_at DESC").
		Find(&devices).Error
	return devices, err
}
