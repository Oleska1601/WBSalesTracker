package v1

import (
	"fmt"
	"net/http"

	"github.com/Oleska1601/WBSalesTracker/internal/controller/api/v1/request"
	"github.com/gin-gonic/gin"
	"github.com/wb-go/wbf/zlog"
)

const (
	analyticsGroupURI = "/analytics"
)

const (
	getAnalyticsURI = ""
)

func (v1 *APIV1) RegisterAnalyticsHandlers(group *gin.RouterGroup) {
	analyticsGroup := group.Group(analyticsGroupURI)
	analyticsGroup.GET(getAnalyticsURI, v1.getAnalytics)
}

// @Summary	Получение аналитики
// @Description	Получение аналитики по существующим операциям
// @Tags ANALYTICS API
// @Produce	json
// @Param from query string true "Фильтр по дате начала (RFC3339)"
// @Param to query string true "Фильтр по дате окончания (RFC3339)"
// @Param group_by query string false "Группировка по указанному параметру" Enums(day, week, month, year, category, type)
// @Success	200	{array} models.Analytics
// @Failure	400 {object} map[string]string	"Ошибка валидации"
// @Failure	500 {object} map[string]string	"Ошибка сервера"
// @Router /api/v1/analytics [get]
func (v1 *APIV1) getAnalytics(c *gin.Context) {
	ctx := c.Request.Context()
	var req request.GetAnalyticsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		zlog.Logger.Error().
			Err(err).
			Int("status", http.StatusBadRequest).
			Str("path", "getAnalytics c.ShouldBindQuery").
			Msg("impossible to get analytics")
		c.JSON(http.StatusBadRequest, gin.H{"error": "impossible to get analytics"})
		return
	}

	if err := validate.StructCtx(ctx, req); err != nil {
		zlog.Logger.Error().
			Err(err).
			Int("status", http.StatusBadRequest).
			Str("path", "getAnalytics validate.StructCtx").
			Msg("impossible to get analytics: validator error")
		c.JSON(http.StatusBadRequest, gin.H{"error": "impossible to get analytics: validator error"})
		return
	}

	filter, err := req.ToModel()
	if err != nil {
		zlog.Logger.Error().
			Err(err).
			Int("status", http.StatusBadRequest).
			Str("path", "getAnalytics req.ToModel").
			Msg("impossible to get analytics")
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("impossible to get analytics: %v", err.Error())})
		return
	}

	analytics, err := v1.service.GetAnalytics(ctx, filter)
	if err != nil {
		zlog.Logger.Error().
			Err(err).
			Int("status", http.StatusInternalServerError).
			Str("path", "getAnalytics v1.service.GetAnalytics").
			Msg("failed to get analytics")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get analytics"})
		return
	}

	zlog.Logger.Info().
		Int("status", http.StatusOK).
		Str("path", "getAnalytics").
		Msg("get analytics successful")
	c.JSON(http.StatusOK, analytics)
}
