// internal/api/handler/admin_user.go
// 管理后台 - 用户管理接口
package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/ledger-app/backend/internal/pkg/database"
	"github.com/ledger-app/backend/internal/pkg/response"
	"github.com/ledger-app/backend/internal/service"
)

type AdminUserHandler struct {
	deviceService *service.DeviceService
}

func NewAdminUserHandler() *AdminUserHandler {
	return &AdminUserHandler{
		deviceService: service.NewDeviceService(),
	}
}

// GetList 用户列表（分页+搜索）
// @Summary      用户列表
// @Description  分页获取用户列表，支持关键词搜索，关联设备平台信息
// @Tags         用户管理
// @Produce      json
// @Security     BearerAuth
// @Param        page query int false "页码" default(1)
// @Param        size query int false "每页数量" default(20)
// @Param        keyword query string false "搜索关键词（用户名/邮箱/手机号）"
// @Success      200 {object} response.Response "用户列表"
// @Failure      401 {object} response.Response "未登录"
// @Router       /admin/user/list [get]
func (h *AdminUserHandler) GetList(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "20"))
	keyword := c.Query("keyword")

	if page < 1 { page = 1 }
	if size < 1 || size > 100 { size = 20 }

	var total int64
	whereClause := buildUserWhere(keyword)
	var countArgs []interface{}
	if keyword != "" {
		like := "%" + keyword + "%"
		countArgs = []interface{}{like, like, like, like}
	}
	database.DB.Raw("SELECT COUNT(*) FROM user u "+whereClause, countArgs...).Scan(&total)

	var items []map[string]interface{}
	database.DB.Raw(`
		SELECT u.id, u.uid, u.username, u.email, u.phone, u.vip_level, u.status,
		       COALESCE(GROUP_CONCAT(DISTINCT d.platform), '-') as device_platform,
		       DATE_FORMAT(u.created_at, '%Y-%m-%d %H:%i') as created_at
		FROM user u
		LEFT JOIN device d ON d.user_id = u.id
		`+buildUserWhere(keyword)+`
		GROUP BY u.id
		ORDER BY u.created_at DESC
		LIMIT ? OFFSET ?
	`, buildUserParams(keyword, size, (page-1)*size)...).Scan(&items)

	response.Success(c, gin.H{"list": items, "total": total})
}

func buildUserWhere(keyword string) string {
	if keyword == "" {
		return "WHERE 1=1"
	}
	return "WHERE (u.username LIKE ? OR u.email LIKE ? OR u.phone LIKE ? OR u.uuid LIKE ?)"
}

func buildUserParams(keyword string, size, offset int) []interface{} {
	params := []interface{}{}
	if keyword != "" {
		like := "%" + keyword + "%"
		params = append(params, like, like, like, like)
	}
	params = append(params, size, offset)
	return params
}

// GetDetail 用户详情
// @Summary      用户详情
// @Description  获取用户详细信息和设备列表
// @Tags         用户管理
// @Produce      json
// @Security     BearerAuth
// @Param        id path int true "用户ID"
// @Success      200 {object} response.Response "用户详情"
// @Failure      404 {object} response.Response "用户不存在"
// @Router       /admin/user/{id} [get]
func (h *AdminUserHandler) GetDetail(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var user map[string]interface{}
	database.DB.Table("user").Where("id = ?", id).Find(&user)
	if len(user) == 0 {
		response.NotFound(c, "用户不存在")
		return
	}
	devices, _ := h.deviceService.GetByUserID(uint(id))
	response.Success(c, gin.H{"user": user, "devices": devices})
}

// GetRecords 用户记录列表
// @Summary      用户记录列表
// @Description  获取指定用户的记账记录
// @Tags         用户管理
// @Produce      json
// @Security     BearerAuth
// @Param        id path int true "用户ID"
// @Param        page query int false "页码" default(1)
// @Param        size query int false "每页数量" default(20)
// @Success      200 {object} response.Response "记录列表"
// @Failure      401 {object} response.Response "未登录"
// @Router       /admin/user/{id}/records [get]
func (h *AdminUserHandler) GetRecords(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "20"))
	if page < 1 { page = 1 }
	if size < 1 || size > 100 { size = 20 }

	var total int64
	database.DB.Table("record").Where("user_id = ? AND status = 1", id).Count(&total)

	var records []map[string]interface{}
	database.DB.Table("record").
		Select("record.*, category.name as category_name, category.icon as category_icon").
		Joins("LEFT JOIN category ON record.category_id = category.id").
		Where("record.user_id = ? AND record.status = 1", id).
		Order("record.record_date DESC, record.created_at DESC").
		Offset((page - 1) * size).Limit(size).
		Scan(&records)

	response.Success(c, gin.H{"list": records, "total": total})
}

// GetCustomCategories 用户自定义分类
// @Summary      用户自定义分类
// @Description  获取指定用户的自定义分类列表
// @Tags         用户管理
// @Produce      json
// @Security     BearerAuth
// @Param        id path int true "用户ID"
// @Success      200 {object} response.Response "分类列表"
// @Failure      401 {object} response.Response "未登录"
// @Router       /admin/user/{id}/categories [get]
func (h *AdminUserHandler) GetCustomCategories(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var categories []map[string]interface{}
	database.DB.Table("category").
		Where("user_id = ? AND status = 1", id).
		Order("created_at ASC").
		Scan(&categories)
	response.Success(c, categories)
}

// UpdateStatus 禁用/启用用户
// @Summary      禁用/启用用户
// @Description  修改用户状态（0=禁用, 1=正常）
// @Tags         用户管理
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id path int true "用户ID"
// @Param        body body object{status=int} true "状态"
// @Success      200 {object} response.Response "操作成功"
// @Failure      400 {object} response.Response "参数错误"
// @Router       /admin/user/{id}/status [put]
func (h *AdminUserHandler) UpdateStatus(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var req struct {
		Status int8 `json:"status" binding:"required,oneof=0 1"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	database.DB.Table("user").Where("id = ?", id).Update("status", req.Status)
	response.SuccessWithMsg(c, "操作成功", nil)
}

// Delete 删除用户及其所有数据
// @Summary      删除用户
// @Description  删除用户及其所有关联数据（记录、预算、分类、设备等）
// @Tags         用户管理
// @Produce      json
// @Security     BearerAuth
// @Param        id path int true "用户ID"
// @Success      200 {object} response.Response "删除成功"
// @Failure      400 {object} response.Response "删除失败"
// @Router       /admin/user/{id} [delete]
func (h *AdminUserHandler) Delete(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	database.DB.Exec("DELETE FROM record WHERE user_id = ?", id)
	database.DB.Exec("DELETE FROM budget WHERE user_id = ?", id)
	database.DB.Exec("DELETE FROM category WHERE user_id = ?", id)
	database.DB.Exec("DELETE FROM ledger WHERE user_id = ?", id)
	database.DB.Exec("DELETE FROM user_token WHERE user_id = ?", id)
	database.DB.Exec("UPDATE device SET user_id = NULL WHERE user_id = ?", id)
	database.DB.Exec("DELETE FROM user WHERE id = ?", id)
	response.SuccessWithMsg(c, "删除成功", nil)
}
