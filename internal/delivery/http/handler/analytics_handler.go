package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/libio/internal/delivery/http/middleware"
	"github.com/libio/internal/delivery/http/response"
	analyticsusecase "github.com/libio/internal/usecase/analytics"
)

type AnalyticsHandler struct {
	uc *analyticsusecase.Usecase
}

func NewAnalyticsHandler(uc *analyticsusecase.Usecase) *AnalyticsHandler {
	return &AnalyticsHandler{uc: uc}
}

// POST /api/v1/analytics/pageview
func (h *AnalyticsHandler) RecordPageView(c *gin.Context) {
	var in analyticsusecase.RecordPageViewInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	in.UserAgent = c.GetHeader("User-Agent")
	if err := h.uc.RecordPageView(c.Request.Context(), in); err != nil {
		// Non-critical: swallow not-found silently
		response.Error(c, appErrorStatus(err), err.Error())
		return
	}
	response.NoContent(c)
}

// POST /api/v1/analytics/click
func (h *AnalyticsHandler) RecordLinkClick(c *gin.Context) {
	var in analyticsusecase.RecordClickInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	in.UserAgent = c.GetHeader("User-Agent")
	if err := h.uc.RecordLinkClick(c.Request.Context(), in); err != nil {
		response.Error(c, appErrorStatus(err), err.Error())
		return
	}
	response.NoContent(c)
}

// GET /api/v1/analytics/stats?period=7d
func (h *AnalyticsHandler) GetStats(c *gin.Context) {
	userID := c.GetString(middleware.UserIDKey)
	period := c.DefaultQuery("period", "7d")
	stats, err := h.uc.GetStats(c.Request.Context(), userID, period)
	if err != nil {
		response.Error(c, appErrorStatus(err), err.Error())
		return
	}
	response.Success(c, stats)
}

// GET /api/v1/analytics/links?period=7d
func (h *AnalyticsHandler) GetLinkStats(c *gin.Context) {
	userID := c.GetString(middleware.UserIDKey)
	period := c.DefaultQuery("period", "7d")
	stats, err := h.uc.GetLinkStats(c.Request.Context(), userID, period)
	if err != nil {
		response.Error(c, appErrorStatus(err), err.Error())
		return
	}
	response.Success(c, stats)
}
