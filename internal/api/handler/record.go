// internal/api/handler/record.go
// 记录接口处理器
// 处理记账记录的增删改查和批量同步
package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/ledger-app/backend/internal/model"
	"github.com/ledger-app/backend/internal/pkg/response"
	"github.com/ledger-app/backend/internal/service"
)

// RecordHandler 记录处理器
type RecordHandler struct {
	recordService *service.RecordService
}

// NewRecordHandler 创建记录处理器实例
func NewRecordHandler() *RecordHandler {
	return &RecordHandler{
		recordService: service.NewRecordService(),
	}
}

// Create 创建记录
// @Summary      创建记账记录
// @Description  创建一笔收入或支出记录
// @Tags         记录模块
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body body model.RecordCreateReq true "记录信息"
// @Success      200 {object} response.Response{data=model.Record} "创建成功"
// @Failure      400 {object} response.Response "参数错误"
// @Router       /record [post]
func (h *RecordHandler) Create(c *gin.Context) {
	userID := c.GetUint("userID")

	var req model.RecordCreateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	record, err := h.recordService.Create(userID, &req)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Success(c, record)
}

// Get 获取单条记录
// @Summary      获取单条记录
// @Description  根据ID获取记账记录详情
// @Tags         记录模块
// @Produce      json
// @Security     BearerAuth
// @Param        id path int true "记录ID"
// @Success      200 {object} response.Response{data=model.Record} "查询成功"
// @Failure      404 {object} response.Response "记录不存在"
// @Router       /record/{id} [get]
func (h *RecordHandler) Get(c *gin.Context) {
	userID := c.GetUint("userID")

	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的记录ID")
		return
	}

	record, err := h.recordService.Get(userID, uint(id))
	if err != nil {
		response.NotFound(c, err.Error())
		return
	}

	response.Success(c, record)
}

// List 获取记录列表
// @Summary      获取记录列表
// @Description  分页查询记账记录，支持按类型、分类、日期范围筛选
// @Tags         记录模块
// @Produce      json
// @Security     BearerAuth
// @Param        page query int false "页码" default(1)
// @Param        size query int false "每页数量" default(20)
// @Param        type query string false "类型 (expense/income)"
// @Param        category_id query int false "分类ID"
// @Param        start_date query string false "开始日期 (YYYY-MM-DD)"
// @Param        end_date query string false "结束日期 (YYYY-MM-DD)"
// @Success      200 {object} response.Response "记录列表"
// @Failure      401 {object} response.Response "未登录"
// @Router       /record [get]
func (h *RecordHandler) List(c *gin.Context) {
	userID := c.GetUint("userID")

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "20"))
	if page < 1 { page = 1 }
	if size < 1 || size > 100 { size = 20 }

	var recordType *string
	if t := c.Query("type"); t != "" { recordType = &t }

	var categoryID *uint
	if cid := c.Query("category_id"); cid != "" {
		id, err := strconv.ParseUint(cid, 10, 64)
		if err == nil { uid := uint(id); categoryID = &uid }
	}

	var startDate, endDate *string
	if sd := c.Query("start_date"); sd != "" { startDate = &sd }
	if ed := c.Query("end_date"); ed != "" { endDate = &ed }

	records, total, err := h.recordService.List(userID, page, size, recordType, categoryID, startDate, endDate)
	if err != nil {
		response.ServerError(c, "查询失败")
		return
	}

	response.Success(c, gin.H{
		"list":  records,
		"total": total,
		"page":  page,
		"size":  size,
	})
}

// Update 更新记录
// @Summary      更新记账记录
// @Description  根据ID更新记账记录的部分字段
// @Tags         记录模块
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id path int true "记录ID"
// @Param        body body model.RecordUpdateReq true "更新信息"
// @Success      200 {object} response.Response{data=model.Record} "更新成功"
// @Failure      400 {object} response.Response "参数错误"
// @Router       /record/{id} [put]
func (h *RecordHandler) Update(c *gin.Context) {
	userID := c.GetUint("userID")

	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的记录ID")
		return
	}

	var req model.RecordUpdateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	record, err := h.recordService.Update(userID, uint(id), &req)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Success(c, record)
}

// Delete 删除记录
// @Summary      删除记账记录
// @Description  根据ID软删除记账记录
// @Tags         记录模块
// @Produce      json
// @Security     BearerAuth
// @Param        id path int true "记录ID"
// @Success      200 {object} response.Response "删除成功"
// @Failure      400 {object} response.Response "删除失败"
// @Router       /record/{id} [delete]
func (h *RecordHandler) Delete(c *gin.Context) {
	userID := c.GetUint("userID")

	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的记录ID")
		return
	}

	if err := h.recordService.Delete(userID, uint(id)); err != nil {
		response.ServerError(c, "删除失败")
		return
	}

	response.SuccessWithMsg(c, "删除成功", nil)
}

// Sync 批量同步记录
// @Summary      批量同步记录
// @Description  将iOS本地记录批量上传同步到服务端，根据UUID去重
// @Tags         记录模块
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body body model.RecordSyncReq true "待同步的记录列表"
// @Success      200 {object} response.Response "同步结果"
// @Failure      400 {object} response.Response "参数错误"
// @Router       /record/sync [post]
func (h *RecordHandler) Sync(c *gin.Context) {
	userID := c.GetUint("userID")

	var req model.RecordSyncReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	synced, duplicates, failed, err := h.recordService.Sync(userID, &req)
	if err != nil {
		response.ServerError(c, "同步失败")
		return
	}

	response.Success(c, gin.H{
		"synced":     synced,
		"duplicates": duplicates,
		"failed":     failed,
	})
}
