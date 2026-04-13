// internal/service/device.go
// 设备业务逻辑层
package service

import (
	"github.com/ledger-app/backend/internal/model"
	"github.com/ledger-app/backend/internal/repository"
)

type DeviceService struct {
	deviceRepo *repository.DeviceRepository
}

func NewDeviceService() *DeviceService {
	return &DeviceService{
		deviceRepo: repository.NewDeviceRepository(),
	}
}

// Init 设备初始化
// 客户端App启动时调用，创建或更新设备记录
func (s *DeviceService) Init(req *model.DeviceInitReq) error {
	device := &model.Device{
		UUID:        req.UUID,
		Platform:    req.Platform,
		DeviceModel: req.DeviceModel,
		OSVersion:   req.OSVersion,
		AppVersion:  req.AppVersion,
	}
	return s.deviceRepo.CreateOrUpdate(device)
}

// Heartbeat 设备心跳
// 更新设备最后活跃时间
func (s *DeviceService) Heartbeat(uuid string) error {
	return s.deviceRepo.UpdateHeartbeat(uuid)
}

// LinkUser 将设备关联到用户
// 用户登录/注册成功后调用
func (s *DeviceService) LinkUser(uuid string, userID uint) error {
	return s.deviceRepo.LinkUser(uuid, userID)
}

// GetByUserID 获取用户的所有设备
func (s *DeviceService) GetByUserID(userID uint) ([]model.Device, error) {
	return s.deviceRepo.GetByUserID(userID)
}
