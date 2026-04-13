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
// @Summary      月度汇总
// @Description  获取指定月份的收入、支出、结余等汇总数据
// @Tags         统计模块
// @Produce      json
// @Security     BearerAuth
// @Param        year query int true "年份" default(2025)
// @Param        month query int true "月份 (1-12)" default(1)
// @Success      200 {object} response.Response "月度汇总数据"
// @Failure      401 {object} response.Response "未登录"
// @Router       /statistics/monthly [get]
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
// @Summary      分类占比
// @Description  获取指定月份的分类支出/收入占比数据（用于饼图）
// @Tags         统计模块
// @Produce      json
// @Security     BearerAuth
// @Param        year query int true "年份" default(2025)
// @Param        month query int true "月份 (1-12)" default(1)
// @Param        type query string false "类型 (expense/income)" default(expense)
// @Success      200 {object} response.Response "分类占比数据"
// @Failure      401 {object} response.Response "未登录"
// @Router       /statistics/category [get]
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
// @Summary      趋势数据
// @Description  获取年度收入/支出趋势数据（用于折线图）
// @Tags         统计模块
// @Produce      json
// @Security     BearerAuth
// @Param        year query int true "年份" default(2025)
// @Param        type query string false "类型 (expense/income)" default(expense)
// @Param        granularity query string false "粒度 (monthly/daily)" default(monthly)
// @Success      200 {object} response.Response "趋势数据"
// @Failure      401 {object} response.Response "未登录"
// @Router       /statistics/trend [get]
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
