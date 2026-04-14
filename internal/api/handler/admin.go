// internal/api/handler/admin.go
// 管理员接口处理器
// 处理管理员登录、大盘数据、角色权限、管理员管理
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
// @Summary      管理员登录
// @Description  通过用户名和密码登录管理后台，返回JWT Token
// @Tags         管理员认证
// @Accept       json
// @Produce      json
// @Param        body body model.AdminLoginReq true "登录信息"
// @Success      200 {object} response.Response{data=model.AdminLoginResp} "登录成功"
// @Failure      401 {object} response.Response "用户名或密码错误"
// @Router       /admin/login [post]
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
// @Summary      获取管理员信息
// @Description  获取当前登录管理员的信息、角色和权限列表
// @Tags         管理员认证
// @Produce      json
// @Security     BearerAuth
// @Success      200 {object} response.Response{data=model.AdminLoginResp} "管理员信息"
// @Failure      401 {object} response.Response "未登录"
// @Router       /admin/profile [get]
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
// @Summary      数据大盘概览
// @Description  获取总用户数、总记录数、收支汇总、设备统计等概览数据
// @Tags         数据大盘
// @Produce      json
// @Security     BearerAuth
// @Success      200 {object} response.Response "概览数据"
// @Failure      401 {object} response.Response "未登录"
// @Router       /admin/dashboard [get]
func (h *AdminHandler) GetDashboard(c *gin.Context) {
	data, err := h.dashboardSvc.GetOverview()
	if err != nil {
		response.ServerError(c, "查询失败")
		return
	}
	response.Success(c, data)
}

// GetDashboardTrend 大盘趋势
// @Summary      趋势数据
// @Description  获取近30天用户注册、记录数量、收支趋势数据
// @Tags         数据大盘
// @Produce      json
// @Security     BearerAuth
// @Success      200 {object} response.Response "趋势数据"
// @Failure      401 {object} response.Response "未登录"
// @Router       /admin/dashboard/trend [get]
func (h *AdminHandler) GetDashboardTrend(c *gin.Context) {
	data, err := h.dashboardSvc.GetTrend()
	if err != nil {
		response.ServerError(c, "查询失败")
		return
	}
	response.Success(c, data)
}

// GetDashboardCategory 分类占比
// @Summary      分类占比
// @Description  获取全局收入/支出分类占比数据（用于饼图）
// @Tags         数据大盘
// @Produce      json
// @Security     BearerAuth
// @Param        type query string false "类型 (expense/income)" default(expense)
// @Success      200 {object} response.Response "分类占比数据"
// @Failure      401 {object} response.Response "未登录"
// @Router       /admin/dashboard/category [get]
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
// @Summary      设备平台分布
// @Description  获取iOS/Android/其他平台的设备数量统计
// @Tags         数据大盘
// @Produce      json
// @Security     BearerAuth
// @Success      200 {object} response.Response "设备平台数据"
// @Failure      401 {object} response.Response "未登录"
// @Router       /admin/dashboard/device [get]
func (h *AdminHandler) GetDashboardDevice(c *gin.Context) {
	data, err := h.dashboardSvc.GetDevicePlatform()
	if err != nil {
		response.ServerError(c, "查询失败")
		return
	}
	response.Success(c, data)
}

// GetDeviceModels 设备型号下钻
// @Summary      设备型号下钻
// @Description  按平台筛选获取具体设备型号及数量
// @Tags         数据大盘
// @Produce      json
// @Security     BearerAuth
// @Param        platform query string false "平台 (ios/android/other)"
// @Success      200 {object} response.Response "设备型号列表"
// @Failure      401 {object} response.Response "未登录"
// @Router       /admin/dashboard/device/models [get]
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
// @Summary      管理员列表
// @Description  分页获取管理员列表，包含角色信息
// @Tags         管理员管理
// @Produce      json
// @Security     BearerAuth
// @Param        page query int false "页码" default(1)
// @Param        size query int false "每页数量" default(20)
// @Success      200 {object} response.Response "管理员列表"
// @Failure      401 {object} response.Response "未登录"
// @Router       /admin/admin/list [get]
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
// @Summary      创建管理员
// @Description  创建新的管理员账号并分配角色
// @Tags         管理员管理
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body body model.AdminCreateReq true "管理员信息"
// @Success      200 {object} response.Response "创建成功"
// @Failure      400 {object} response.Response "参数错误或用户名已存在"
// @Router       /admin/admin [post]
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
// @Summary      编辑管理员
// @Description  修改管理员的角色分配或状态
// @Tags         管理员管理
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id path int true "管理员ID"
// @Param        body body model.AdminUpdateReq true "更新信息"
// @Success      200 {object} response.Response "更新成功"
// @Failure      400 {object} response.Response "参数错误"
// @Router       /admin/admin/{id} [put]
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
// @Summary      删除管理员
// @Description  删除指定管理员账号
// @Tags         管理员管理
// @Produce      json
// @Security     BearerAuth
// @Param        id path int true "管理员ID"
// @Success      200 {object} response.Response "删除成功"
// @Failure      400 {object} response.Response "删除失败"
// @Router       /admin/admin/{id} [delete]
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
// @Summary      权限列表
// @Description  获取所有权限，按模块分组
// @Tags         角色管理
// @Produce      json
// @Security     BearerAuth
// @Success      200 {object} response.Response "权限分组列表"
// @Failure      401 {object} response.Response "未登录"
// @Router       /admin/permission/list [get]
func (h *AdminHandler) GetPermissionList(c *gin.Context) {
	groups, err := h.roleService.ListPermissions()
	if err != nil {
		response.ServerError(c, "查询失败")
		return
	}
	response.Success(c, groups)
}

// GetRoleList 角色列表
// @Summary      角色列表
// @Description  获取所有角色，包含关联的权限ID
// @Tags         角色管理
// @Produce      json
// @Security     BearerAuth
// @Success      200 {object} response.Response "角色列表"
// @Failure      401 {object} response.Response "未登录"
// @Router       /admin/role/list [get]
func (h *AdminHandler) GetRoleList(c *gin.Context) {
	roles, err := h.roleService.ListRoles()
	if err != nil {
		response.ServerError(c, "查询失败")
		return
	}
	response.Success(c, roles)
}

// CreateRole 创建角色
// @Summary      创建角色
// @Description  创建自定义角色并分配权限
// @Tags         角色管理
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body body model.RoleCreateReq true "角色信息"
// @Success      200 {object} response.Response "创建成功"
// @Failure      400 {object} response.Response "参数错误"
// @Router       /admin/role [post]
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
// @Summary      编辑角色
// @Description  修改角色名称、描述、权限（仅自定义角色）
// @Tags         角色管理
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id path int true "角色ID"
// @Param        body body model.RoleUpdateReq true "更新信息"
// @Success      200 {object} response.Response "更新成功"
// @Failure      400 {object} response.Response "参数错误"
// @Router       /admin/role/{id} [put]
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
// @Summary      删除角色
// @Description  删除自定义角色（预设角色不可删除）
// @Tags         角色管理
// @Produce      json
// @Security     BearerAuth
// @Param        id path int true "角色ID"
// @Success      200 {object} response.Response "删除成功"
// @Failure      400 {object} response.Response "预设角色不可删除"
// @Router       /admin/role/{id} [delete]
func (h *AdminHandler) DeleteRole(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	if err := h.roleService.DeleteRole(uint(id)); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.SuccessWithMsg(c, "删除成功", nil)
}
