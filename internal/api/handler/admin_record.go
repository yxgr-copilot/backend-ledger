// internal/api/handler/admin_record.go
// 管理后台 - 记录管理接口
package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/ledger-app/backend/internal/pkg/database"
	"github.com/ledger-app/backend/internal/pkg/response"
)

type AdminRecordHandler struct{}

func NewAdminRecordHandler() *AdminRecordHandler {
	return &AdminRecordHandler{}
}

// GetList 全局记录列表（分页+筛选）
// GET /api/v1/admin/record/list
func (h *AdminRecordHandler) GetList(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "20"))
	recordType := c.Query("type")
	categoryID := c.Query("category_id")
	startDate := c.Query("start_date")
	endDate := c.Query("end_date")
	keyword := c.Query("keyword")

	if page < 1 { page = 1 }
	if size < 1 || size > 100 { size = 20 }

	// 构建WHERE条件
	args := []interface{}{}
	where := "record.status = 1"

	if recordType != "" {
		where += " AND record.type = ?"
		args = append(args, recordType)
	}
	if categoryID != "" {
		where += " AND record.category_id = ?"
		args = append(args, categoryID)
	}
	if startDate != "" {
		where += " AND record.record_date >= ?"
		args = append(args, startDate)
	}
	if endDate != "" {
		where += " AND record.record_date <= ?"
		args = append(args, endDate)
	}
	if keyword != "" {
		where += " AND record.title LIKE ?"
		args = append(args, "%"+keyword+"%")
	}

	// 统计总数
	var total int64
	database.DB.Raw("SELECT COUNT(*) FROM record WHERE "+where, args...).Scan(&total)

	// 查询列表
	var records []map[string]interface{}
	database.DB.Table("record").
		Select("record.id, record.user_id, user.username, record.title, record.amount, record.type, record.note, record.record_date, category.name as category_name, category.icon as category_icon, DATE_FORMAT(record.created_at, '%Y-%m-%d %H:%i') as created_at").
		Joins("LEFT JOIN category ON record.category_id = category.id").
		Joins("LEFT JOIN user ON record.user_id = user.id").
		Where(where, args...).
		Order("record.record_date DESC, record.created_at DESC").
		Offset((page - 1) * size).Limit(size).
		Scan(&records)

	response.Success(c, gin.H{"list": records, "total": total})
}

// Delete 删除记录
// DELETE /api/v1/admin/record/:id
func (h *AdminRecordHandler) Delete(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	database.DB.Table("record").Where("id = ?", id).Update("status", 0)
	response.SuccessWithMsg(c, "删除成功", nil)
}
