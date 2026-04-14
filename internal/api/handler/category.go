// internal/api/handler/category.go
// 分类接口处理器
// 处理分类的查询、创建、更新、删除
package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/ledger-app/backend/internal/model"
	"github.com/ledger-app/backend/internal/pkg/response"
	"github.com/ledger-app/backend/internal/service"
)

// CategoryHandler 分类处理器
type CategoryHandler struct {
	categoryService *service.CategoryService
}

// NewCategoryHandler 创建分类处理器实例
func NewCategoryHandler() *CategoryHandler {
	return &CategoryHandler{
		categoryService: service.NewCategoryService(),
	}
}

// GetAll 获取所有分类
// @Summary      获取分类列表
// @Description  获取所有分类（预设+用户自定义），按收入/支出分组返回
// @Tags         分类模块
// @Produce      json
// @Security     BearerAuth
// @Param        type query string false "类型筛选 (expense/income)"
// @Success      200 {object} response.Response "分类列表"
// @Failure      401 {object} response.Response "未登录"
// @Router       /category [get]
func (h *CategoryHandler) GetAll(c *gin.Context) {
	// 获取当前登录用户ID（未登录时为0）
	userID, _ := c.Get("userID")
	uid, _ := userID.(uint)

	var categoryType *string
	if t := c.Query("type"); t != "" {
		categoryType = &t
	}

	result, err := h.categoryService.GetAll(uid, categoryType)
	if err != nil {
		response.ServerError(c, "查询分类失败")
		return
	}

	response.Success(c, result)
}

// Create 创建自定义分类
// @Summary      创建自定义分类
// @Description  创建用户自定义的收入或支出分类
// @Tags         分类模块
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body body model.CategoryCreateReq true "分类信息"
// @Success      200 {object} response.Response{data=model.Category} "创建成功"
// @Failure      400 {object} response.Response "参数错误或名称重复"
// @Router       /category [post]
func (h *CategoryHandler) Create(c *gin.Context) {
	userID := c.GetUint("userID")

	var req model.CategoryCreateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	category, err := h.categoryService.Create(userID, &req)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Success(c, category)
}

// Update 更新自定义分类
// @Summary      更新自定义分类
// @Description  更新用户自定义分类的名称和图标（只能更新自己的）
// @Tags         分类模块
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id path int true "分类ID"
// @Param        body body model.CategoryUpdateReq true "更新信息"
// @Success      200 {object} response.Response "更新成功"
// @Failure      400 {object} response.Response "参数错误"
// @Router       /category/{id} [put]
func (h *CategoryHandler) Update(c *gin.Context) {
	userID := c.GetUint("userID")

	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的分类ID")
		return
	}

	var req model.CategoryUpdateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	if err := h.categoryService.Update(userID, uint(id), &req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.SuccessWithMsg(c, "更新成功", nil)
}

// Delete 删除自定义分类
// @Summary      删除自定义分类
// @Description  删除用户自定义分类（只能删除自己的，预设分类不可删除）
// @Tags         分类模块
// @Produce      json
// @Security     BearerAuth
// @Param        id path int true "分类ID"
// @Success      200 {object} response.Response "删除成功"
// @Failure      400 {object} response.Response "删除失败"
// @Router       /category/{id} [delete]
func (h *CategoryHandler) Delete(c *gin.Context) {
	userID := c.GetUint("userID")

	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的分类ID")
		return
	}

	if err := h.categoryService.Delete(userID, uint(id)); err != nil {
		response.ServerError(c, "删除失败")
		return
	}

	response.SuccessWithMsg(c, "删除成功", nil)
}
