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
// GET /api/v1/category
func (h *CategoryHandler) GetAll(c *gin.Context) {
	userID := c.GetUint("userID")

	var categoryType *string
	if t := c.Query("type"); t != "" {
		categoryType = &t
	}

	result, err := h.categoryService.GetAll(userID, categoryType)
	if err != nil {
		response.ServerError(c, "查询分类失败")
		return
	}

	response.Success(c, result)
}

// Create 创建自定义分类
// POST /api/v1/category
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
// PUT /api/v1/category/:id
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
// DELETE /api/v1/category/:id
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
