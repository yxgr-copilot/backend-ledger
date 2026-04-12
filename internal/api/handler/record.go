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
// POST /api/v1/record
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
// GET /api/v1/record/:id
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
// GET /api/v1/record
func (h *RecordHandler) List(c *gin.Context) {
	userID := c.GetUint("userID")

	// 解析分页参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "20"))
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 20
	}

	// 解析筛选参数
	var recordType *string
	if t := c.Query("type"); t != "" {
		recordType = &t
	}

	var categoryID *uint
	if cid := c.Query("category_id"); cid != "" {
		id, err := strconv.ParseUint(cid, 10, 64)
		if err == nil {
			uid := uint(id)
			categoryID = &uid
		}
	}

	var startDate, endDate *string
	if sd := c.Query("start_date"); sd != "" {
		startDate = &sd
	}
	if ed := c.Query("end_date"); ed != "" {
		endDate = &ed
	}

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
// PUT /api/v1/record/:id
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

// Delete 删除记录（软删除）
// DELETE /api/v1/record/:id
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
// POST /api/v1/record/sync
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
