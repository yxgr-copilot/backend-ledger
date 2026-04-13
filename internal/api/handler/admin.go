// internal/api/handler/admin.go
// 管理员接口处理器
package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/ledger-app/backend/internal/model"
	"github.com/ledger-app/backend/internal/pkg/response"
	"github.com/ledger-app/backend/internal/service"
)

type AdminHandler struct {
	adminService *service.AdminService
	roleService  *service.RoleService
	dashboardSvc *service.DashboardService
}

func NewAdminHandler() *AdminHandler {
	return &AdminHandler{
		adminService: service.NewAdminService(),
		roleService:  service.NewRoleService(),
		dashboardSvc: service.NewDashboardService(),
	}
}

// Login 管理员登录
// POST /api/v1/admin/login
func (h *AdminHandler) Login(c *gin.Context) {
	var req model.AdminLoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	result, err := h.adminService.Login(&req)
	if err != nil {
		response.Unauthorized(c, err.Error())
		return
	}

	response.Success(c, result)
}

// GetProfile 获取管理员信息
// GET /api/v1/admin/profile
func (h *AdminHandler) GetProfile(c *gin.Context) {
	adminID := c.GetUint("adminID")

	result, err := h.adminService.GetProfile(adminID)
	if err != nil {
		response.ServerError(c, err.Error())
		return
	}

	response.Success(c, result)
}

// GetDashboard 大盘概览
// GET /api/v1/admin/dashboard
func (h *AdminHandler) GetDashboard(c *gin.Context) {
	data, err := h.dashboardSvc.GetOverview()
	if err != nil {
		response.ServerError(c, "查询失败")
		return
	}
	response.Success(c, data)
}

// GetDashboardTrend 大盘趋势
// GET /api/v1/admin/dashboard/trend
func (h *AdminHandler) GetDashboardTrend(c *gin.Context) {
	data, err := h.dashboardSvc.GetTrend()
	if err != nil {
		response.ServerError(c, "查询失败")
		return
	}
	response.Success(c, data)
}

// GetDashboardCategory 分类占比
// GET /api/v1/admin/dashboard/category
func (h *AdminHandler) GetDashboardCategory(c *gin.Context) {
	recordType := c.DefaultQuery("type", "expense")
	data, err := h.dashboardSvc.GetCategoryBreakdown(recordType)
	if err != nil {
		response.ServerError(c, "查询失败")
		return
	}
	response.Success(c, data)
}

// GetDashboardDevice 设备平台分布
// GET /api/v1/admin/dashboard/device
func (h *AdminHandler) GetDashboardDevice(c *gin.Context) {
	data, err := h.dashboardSvc.GetDevicePlatform()
	if err != nil {
		response.ServerError(c, "查询失败")
		return
	}
	response.Success(c, data)
}

// GetDeviceModels 设备型号下钻
// GET /api/v1/admin/dashboard/device/models
func (h *AdminHandler) GetDeviceModels(c *gin.Context) {
	platform := c.Query("platform")
	data, err := h.dashboardSvc.GetDeviceModels(platform)
	if err != nil {
		response.ServerError(c, "查询失败")
		return
	}
	response.Success(c, data)
}

// ========== 管理员管理 ==========

// GetAdminList 管理员列表
// GET /api/v1/admin/admin/list
func (h *AdminHandler) GetAdminList(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "20"))

	items, total, err := h.adminService.List(page, size)
	if err != nil {
		response.ServerError(c, "查询失败")
		return
	}
	response.Success(c, gin.H{"list": items, "total": total})
}

// CreateAdmin 创建管理员
// POST /api/v1/admin/admin
func (h *AdminHandler) CreateAdmin(c *gin.Context) {
	var req model.AdminCreateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	if err := h.adminService.Create(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.SuccessWithMsg(c, "创建成功", nil)
}

// UpdateAdmin 编辑管理员
// PUT /api/v1/admin/admin/:id
func (h *AdminHandler) UpdateAdmin(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var req model.AdminUpdateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	if req.Roles != nil {
		h.adminService.UpdateRoles(uint(id), *req.Roles)
	}
	if req.Status != nil {
		h.adminService.UpdateStatus(uint(id), *req.Status)
	}

	response.SuccessWithMsg(c, "更新成功", nil)
}

// DeleteAdmin 删除管理员
// DELETE /api/v1/admin/admin/:id
func (h *AdminHandler) DeleteAdmin(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	if err := h.adminService.Delete(uint(id)); err != nil {
		response.ServerError(c, "删除失败")
		return
	}
	response.SuccessWithMsg(c, "删除成功", nil)
}

// ========== 角色和权限 ==========

// GetPermissionList 权限列表
// GET /api/v1/admin/permission/list
func (h *AdminHandler) GetPermissionList(c *gin.Context) {
	groups, err := h.roleService.ListPermissions()
	if err != nil {
		response.ServerError(c, "查询失败")
		return
	}
	response.Success(c, groups)
}

// GetRoleList 角色列表
// GET /api/v1/admin/role/list
func (h *AdminHandler) GetRoleList(c *gin.Context) {
	roles, err := h.roleService.ListRoles()
	if err != nil {
		response.ServerError(c, "查询失败")
		return
	}
	response.Success(c, roles)
}

// CreateRole 创建角色
// POST /api/v1/admin/role
func (h *AdminHandler) CreateRole(c *gin.Context) {
	var req model.RoleCreateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	if err := h.roleService.CreateRole(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.SuccessWithMsg(c, "创建成功", nil)
}

// UpdateRole 编辑角色
// PUT /api/v1/admin/role/:id
func (h *AdminHandler) UpdateRole(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var req model.RoleUpdateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	if err := h.roleService.UpdateRole(uint(id), &req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.SuccessWithMsg(c, "更新成功", nil)
}

// DeleteRole 删除角色
// DELETE /api/v1/admin/role/:id
func (h *AdminHandler) DeleteRole(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	if err := h.roleService.DeleteRole(uint(id)); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.SuccessWithMsg(c, "删除成功", nil)
}
