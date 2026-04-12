// internal/api/handler/statistics.go
// 统计接口处理器
// 处理月度汇总、分类占比、趋势数据的查询
package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/ledger-app/backend/internal/pkg/response"
	"github.com/ledger-app/backend/internal/service"
)

// StatisticsHandler 统计处理器
type StatisticsHandler struct {
	statsService *service.StatisticsService
}

// NewStatisticsHandler 创建统计处理器实例
func NewStatisticsHandler() *StatisticsHandler {
	return &StatisticsHandler{
		statsService: service.NewStatisticsService(),
	}
}

// MonthlySummary 月度汇总
// GET /api/v1/statistics/monthly
func (h *StatisticsHandler) MonthlySummary(c *gin.Context) {
	userID := c.GetUint("userID")

	year, _ := strconv.Atoi(c.DefaultQuery("year", "2025"))
	month, _ := strconv.Atoi(c.DefaultQuery("month", "1"))

	summary, err := h.statsService.GetMonthlySummary(userID, year, month)
	if err != nil {
		response.ServerError(c, "查询统计失败")
		return
	}

	response.Success(c, summary)
}

// CategoryBreakdown 分类占比
// GET /api/v1/statistics/category
func (h *StatisticsHandler) CategoryBreakdown(c *gin.Context) {
	userID := c.GetUint("userID")

	year, _ := strconv.Atoi(c.DefaultQuery("year", "2025"))
	month, _ := strconv.Atoi(c.DefaultQuery("month", "1"))
	recordType := c.DefaultQuery("type", "expense")

	breakdown, err := h.statsService.GetCategoryBreakdown(userID, year, month, recordType)
	if err != nil {
		response.ServerError(c, "查询统计失败")
		return
	}

	response.Success(c, breakdown)
}

// Trend 趋势数据
// GET /api/v1/statistics/trend
func (h *StatisticsHandler) Trend(c *gin.Context) {
	userID := c.GetUint("userID")

	year, _ := strconv.Atoi(c.DefaultQuery("year", "2025"))
	recordType := c.DefaultQuery("type", "expense")
	granularity := c.DefaultQuery("granularity", "monthly")
	monthly := (granularity == "monthly")

	trend, err := h.statsService.GetTrendData(userID, year, recordType, monthly)
	if err != nil {
		response.ServerError(c, "查询统计失败")
		return
	}

	response.Success(c, trend)
}
