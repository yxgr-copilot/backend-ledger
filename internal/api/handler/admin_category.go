// internal/api/handler/admin_category.go
// 管理后台 - 分类管理接口
package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/ledger-app/backend/internal/model"
	"github.com/ledger-app/backend/internal/pkg/database"
	"github.com/ledger-app/backend/internal/pkg/response"
)

type AdminCategoryHandler struct{}

func NewAdminCategoryHandler() *AdminCategoryHandler {
	return &AdminCategoryHandler{}
}

// GetList 分类列表
// @Summary      预设分类列表
// @Description  获取所有预设分类（按收入/支出筛选）
// @Tags         分类管理
// @Produce      json
// @Security     BearerAuth
// @Param        type query string false "类型筛选 (expense/income)"
// @Success      200 {object} response.Response "分类列表"
// @Failure      401 {object} response.Response "未登录"
// @Router       /admin/category/list [get]
func (h *AdminCategoryHandler) GetList(c *gin.Context) {
	recordType := c.Query("type")
	where := "is_default = 1"
	args := []interface{}{}
	if recordType != "" {
		where += " AND type = ?"
		args = append(args, recordType)
	}
	var categories []model.Category
	database.DB.Where(where, args...).Order("type ASC, sort_order ASC").Find(&categories)
	response.Success(c, categories)
}

// Create 创建预设分类
// @Summary      创建预设分类
// @Description  创建新的预设分类
// @Tags         分类管理
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body body object{name=string,icon=string,type=string} true "分类信息"
// @Success      200 {object} response.Response "创建成功"
// @Failure      400 {object} response.Response "参数错误"
// @Router       /admin/category [post]
func (h *AdminCategoryHandler) Create(c *gin.Context) {
	var req struct {
		Name      string `json:"name" binding:"required,max=50"`
		Icon      string `json:"icon" binding:"required,max=100"`
		Type      string `json:"type" binding:"required,oneof=income expense"`
		SortOrder int    `json:"sort_order"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误: "+err.Error())
		return
	}
	category := model.Category{
		Name: req.Name, Icon: req.Icon, Type: req.Type,
		SortOrder: req.SortOrder, IsDefault: true, Status: 1,
	}
	if err := database.DB.Create(&category).Error; err != nil {
		response.ServerError(c, "创建失败")
		return
	}
	response.Success(c, category)
}

// Update 编辑分类
// @Summary      编辑分类
// @Description  修改分类名称、图标、排序
// @Tags         分类管理
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id path int true "分类ID"
// @Param        body body object{name=string,icon=string} true "更新信息"
// @Success      200 {object} response.Response "更新成功"
// @Failure      400 {object} response.Response "参数错误"
// @Router       /admin/category/{id} [put]
func (h *AdminCategoryHandler) Update(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var req struct {
		Name      *string `json:"name"`
		Icon      *string `json:"icon"`
		SortOrder *int    `json:"sort_order"`
		Status    *int8   `json:"status"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误: "+err.Error())
		return
	}
	fields := make(map[string]interface{})
	if req.Name != nil { fields["name"] = *req.Name }
	if req.Icon != nil { fields["icon"] = *req.Icon }
	if req.SortOrder != nil { fields["sort_order"] = *req.SortOrder }
	if req.Status != nil { fields["status"] = *req.Status }
	if len(fields) == 0 {
		response.BadRequest(c, "没有需要更新的字段")
		return
	}
	database.DB.Table("category").Where("id = ?", id).Updates(fields)
	response.SuccessWithMsg(c, "更新成功", nil)
}

// Delete 删除分类
// @Summary      删除分类
// @Description  删除预设分类（如果有关联记录则禁止删除）
// @Tags         分类管理
// @Produce      json
// @Security     BearerAuth
// @Param        id path int true "分类ID"
// @Success      200 {object} response.Response "删除成功"
// @Failure      400 {object} response.Response "该分类下有记录，无法删除"
// @Router       /admin/category/{id} [delete]
func (h *AdminCategoryHandler) Delete(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var count int64
	database.DB.Table("record").Where("category_id = ?", id).Count(&count)
	if count > 0 {
		response.BadRequest(c, "该分类下有 "+strconv.FormatInt(count, 10)+" 条记录，无法删除")
		return
	}
	database.DB.Delete(&model.Category{}, id)
	response.SuccessWithMsg(c, "删除成功", nil)
}
