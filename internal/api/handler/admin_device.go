// internal/api/handler/admin_device.go
// 管理后台 - 设备管理接口
package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/ledger-app/backend/internal/pkg/database"
	"github.com/ledger-app/backend/internal/pkg/response"
)

type AdminDeviceHandler struct{}

func NewAdminDeviceHandler() *AdminDeviceHandler {
	return &AdminDeviceHandler{}
}

// GetList 设备列表
// @Summary      设备列表
// @Description  分页获取所有设备，支持平台/状态筛选和关键词搜索
// @Tags         设备管理
// @Produce      json
// @Security     BearerAuth
// @Param        page query int false "页码" default(1)
// @Param        size query int false "每页数量" default(20)
// @Param        platform query string false "平台 (ios/android/other)"
// @Param        keyword query string false "搜索关键词（设备型号/UUID/用户名）"
// @Success      200 {object} response.Response "设备列表"
// @Failure      401 {object} response.Response "未登录"
// @Router       /admin/device/list [get]
func (h *AdminDeviceHandler) GetList(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "20"))
	platform := c.Query("platform")
	keyword := c.Query("keyword")

	if page < 1 { page = 1 }
	if size < 1 || size > 100 { size = 20 }

	// 构建条件
	args := []interface{}{}
	where := "1=1"

	if platform != "" {
		where += " AND d.platform = ?"
		args = append(args, platform)
	}
	if keyword != "" {
		like := "%" + keyword + "%"
		where += " AND (d.device_model LIKE ? OR d.uuid LIKE ? OR u.username LIKE ? OR u.uid LIKE ?)"
		args = append(args, like, like, like, like)
	}

	// 统计总数
	var total int64
	database.DB.Raw("SELECT COUNT(*) FROM device d LEFT JOIN user u ON d.user_id = u.id WHERE "+where, args...).Scan(&total)

	// 查询列表
	var items []map[string]interface{}
	database.DB.Raw(`
		SELECT d.id, d.uuid, d.user_id, d.platform, d.device_model, d.os_version, d.app_version,
		       d.last_active_at, d.status,
		       u.uid as user_uid, u.username as user_username,
		       CASE WHEN d.user_id IS NULL THEN '匿名' ELSE '已登录' END as login_status,
		       DATE_FORMAT(d.created_at, '%Y-%m-%d %H:%i') as created_at
		FROM device d
		LEFT JOIN user u ON d.user_id = u.id
		WHERE `+where+`
		ORDER BY d.last_active_at DESC
		LIMIT ? OFFSET ?
	`, append(args, size, (page-1)*size)...).Scan(&items)

	response.Success(c, gin.H{"list": items, "total": total})
}
