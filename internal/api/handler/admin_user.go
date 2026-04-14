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
// GET /api/v1/admin/user/list
func (h *AdminUserHandler) GetList(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "20"))
	keyword := c.Query("keyword")

	if page < 1 { page = 1 }
	if size < 1 || size > 100 { size = 20 }

	// 统计总数
	var total int64
	whereClause := buildUserWhere(keyword)
	var countArgs []interface{}
	if keyword != "" {
		like := "%" + keyword + "%"
		countArgs = []interface{}{like, like, like, like}
	}
	database.DB.Raw("SELECT COUNT(*) FROM user u "+whereClause, countArgs...).Scan(&total)

	// 查询列表（关联设备获取平台）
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
// GET /api/v1/admin/user/:id
func (h *AdminUserHandler) GetDetail(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)

	var user map[string]interface{}
	database.DB.Table("user").Where("id = ?", id).Find(&user)
	if len(user) == 0 {
		response.NotFound(c, "用户不存在")
		return
	}

	devices, _ := h.deviceService.GetByUserID(uint(id))

	response.Success(c, gin.H{
		"user":    user,
		"devices": devices,
	})
}

// GetRecords 用户记录列表
// GET /api/v1/admin/user/:id/records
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

// UpdateStatus 禁用/启用用户
// PUT /api/v1/admin/user/:id/status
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
// DELETE /api/v1/admin/user/:id
func (h *AdminUserHandler) Delete(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)

	// 使用原生SQL批量删除（绕过外键顺序问题）
	database.DB.Exec("DELETE FROM record WHERE user_id = ?", id)
	database.DB.Exec("DELETE FROM budget WHERE user_id = ?", id)
	database.DB.Exec("DELETE FROM category WHERE user_id = ?", id)
	database.DB.Exec("DELETE FROM ledger WHERE user_id = ?", id)
	database.DB.Exec("DELETE FROM user_token WHERE user_id = ?", id)
	database.DB.Exec("UPDATE device SET user_id = NULL WHERE user_id = ?", id)
	database.DB.Exec("DELETE FROM user WHERE id = ?", id)

	response.SuccessWithMsg(c, "删除成功", nil)
}

// GetCustomCategories 用户自定义分类
// GET /api/v1/admin/user/:id/categories
func (h *AdminUserHandler) GetCustomCategories(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)

	var categories []map[string]interface{}
	database.DB.Table("category").
		Where("user_id = ? AND status = 1", id).
		Order("created_at ASC").
		Scan(&categories)

	response.Success(c, categories)
}
