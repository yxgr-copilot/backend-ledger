// internal/api/handler/budget.go
// 预算接口处理器
// 处理预算的创建、查询、更新、删除
package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/ledger-app/backend/internal/model"
	"github.com/ledger-app/backend/internal/pkg/response"
	"github.com/ledger-app/backend/internal/service"
)

// BudgetHandler 预算处理器
type BudgetHandler struct {
	budgetService *service.BudgetService
}

// NewBudgetHandler 创建预算处理器实例
func NewBudgetHandler() *BudgetHandler {
	return &BudgetHandler{
		budgetService: service.NewBudgetService(),
	}
}

// Create 创建预算
// @Summary      创建预算
// @Description  创建按日/周/月的预算，支持总预算或按分类预算
// @Tags         预算模块
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body body model.BudgetCreateReq true "预算信息"
// @Success      200 {object} response.Response{data=model.Budget} "创建成功"
// @Failure      400 {object} response.Response "参数错误"
// @Router       /budget [post]
func (h *BudgetHandler) Create(c *gin.Context) {
	userID := c.GetUint("userID")

	var req model.BudgetCreateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	budget, err := h.budgetService.Create(userID, &req)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Success(c, budget)
}

// List 获取预算列表
// @Summary      获取预算列表
// @Description  获取用户的预算列表，包含已花费、剩余金额、预警状态
// @Tags         预算模块
// @Produce      json
// @Security     BearerAuth
// @Param        period_type query string false "周期类型 (daily/weekly/monthly)"
// @Success      200 {object} response.Response "预算列表"
// @Failure      401 {object} response.Response "未登录"
// @Router       /budget [get]
func (h *BudgetHandler) List(c *gin.Context) {
	userID := c.GetUint("userID")

	var periodType *string
	if pt := c.Query("period_type"); pt != "" {
		periodType = &pt
	}

	budgets, err := h.budgetService.List(userID, periodType)
	if err != nil {
		response.ServerError(c, "查询预算失败")
		return
	}

	response.Success(c, budgets)
}

// Update 更新预算
// @Summary      更新预算
// @Description  更新预算金额、预警阈值等
// @Tags         预算模块
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id path int true "预算ID"
// @Param        body body model.BudgetUpdateReq true "更新信息"
// @Success      200 {object} response.Response "更新成功"
// @Failure      400 {object} response.Response "参数错误"
// @Router       /budget/{id} [put]
func (h *BudgetHandler) Update(c *gin.Context) {
	userID := c.GetUint("userID")

	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的预算ID")
		return
	}

	var req model.BudgetUpdateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	if err := h.budgetService.Update(userID, uint(id), &req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.SuccessWithMsg(c, "更新成功", nil)
}

// Delete 删除预算
// @Summary      删除预算
// @Description  根据ID删除预算
// @Tags         预算模块
// @Produce      json
// @Security     BearerAuth
// @Param        id path int true "预算ID"
// @Success      200 {object} response.Response "删除成功"
// @Failure      400 {object} response.Response "删除失败"
// @Router       /budget/{id} [delete]
func (h *BudgetHandler) Delete(c *gin.Context) {
	userID := c.GetUint("userID")

	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的预算ID")
		return
	}

	if err := h.budgetService.Delete(userID, uint(id)); err != nil {
		response.ServerError(c, "删除失败")
		return
	}

	response.SuccessWithMsg(c, "删除成功", nil)
}
