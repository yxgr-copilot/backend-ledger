// internal/api/handler/device.go
// 设备接口处理器
package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/ledger-app/backend/internal/model"
	"github.com/ledger-app/backend/internal/pkg/response"
	"github.com/ledger-app/backend/internal/service"
)

type DeviceHandler struct {
	deviceService *service.DeviceService
}

func NewDeviceHandler() *DeviceHandler {
	return &DeviceHandler{
		deviceService: service.NewDeviceService(),
	}
}

// Init 设备初始化
// @Summary      设备初始化
// @Description  客户端App启动时调用，上报设备信息创建或更新设备记录
// @Tags         设备管理
// @Accept       json
// @Produce      json
// @Param        body body model.DeviceInitReq true "设备信息"
// @Success      200 {object} response.Response "初始化成功"
// @Failure      400 {object} response.Response "参数错误"
// @Router       /device/init [post]
func (h *DeviceHandler) Init(c *gin.Context) {
	var req model.DeviceInitReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误: "+err.Error())
		return
	}
	if err := h.deviceService.Init(&req); err != nil {
		response.ServerError(c, "设备初始化失败")
		return
	}
	response.SuccessWithMsg(c, "ok", nil)
}

// Heartbeat 设备心跳
// @Summary      设备心跳上报
// @Description  客户端定期调用，更新设备最后活跃时间
// @Tags         设备管理
// @Accept       json
// @Produce      json
// @Param        body body model.DeviceHeartbeatReq true "设备UUID"
// @Success      200 {object} response.Response "心跳成功"
// @Failure      400 {object} response.Response "参数错误"
// @Router       /device/heartbeat [post]
func (h *DeviceHandler) Heartbeat(c *gin.Context) {
	var req model.DeviceHeartbeatReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误: "+err.Error())
		return
	}
	if err := h.deviceService.Heartbeat(req.UUID); err != nil {
		response.ServerError(c, "心跳更新失败")
		return
	}
	response.SuccessWithMsg(c, "ok", nil)
}
