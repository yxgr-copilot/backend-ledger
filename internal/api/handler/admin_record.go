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

// GetList 全局记录列表
// @Summary      全局记录列表
// @Description  分页获取所有用户的记账记录，支持类型/分类/日期/关键词筛选
// @Tags         记录管理
// @Produce      json
// @Security     BearerAuth
// @Param        page query int false "页码" default(1)
// @Param        size query int false "每页数量" default(20)
// @Param        type query string false "类型 (expense/income)"
// @Param        keyword query string false "标题关键词"
// @Param        start_date query string false "开始日期 (YYYY-MM-DD)"
// @Param        end_date query string false "结束日期 (YYYY-MM-DD)"
// @Success      200 {object} response.Response "记录列表"
// @Failure      401 {object} response.Response "未登录"
// @Router       /admin/record/list [get]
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

	var total int64
	database.DB.Raw("SELECT COUNT(*) FROM record WHERE "+where, args...).Scan(&total)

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
// @Summary      删除记录
// @Description  软删除记账记录（将status设为0）
// @Tags         记录管理
// @Produce      json
// @Security     BearerAuth
// @Param        id path int true "记录ID"
// @Success      200 {object} response.Response "删除成功"
// @Failure      400 {object} response.Response "删除失败"
// @Router       /admin/record/{id} [delete]
func (h *AdminRecordHandler) Delete(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	database.DB.Table("record").Where("id = ?", id).Update("status", 0)
	response.SuccessWithMsg(c, "删除成功", nil)
}
