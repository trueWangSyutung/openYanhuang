package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/yanhuang/yanhuang/internal/service"
)

// AnalyticsHandler SQL and analytics endpoints.
type AnalyticsHandler interface {
	Query(c *gin.Context)
	Funnel(c *gin.Context)
	Retention(c *gin.Context)
	EventProperties(c *gin.Context)
	Export(c *gin.Context)
}

type analyticsHandler struct {
	svc *service.Service
}

func NewAnalyticsHandler(svc *service.Service) AnalyticsHandler {
	return &analyticsHandler{svc: svc}
}

type analyticsQueryRequest struct {
	SQL   string `json:"sql" binding:"required"`
	Limit int    `json:"limit"`
}

func (h *analyticsHandler) Query(c *gin.Context) {
	var req analyticsQueryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	result, err := h.svc.Analytics.Query(c.Request.Context(), service.SQLQueryRequest{
		SQL:   req.SQL,
		Limit: req.Limit,
	})
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": result})
}

func (h *analyticsHandler) Funnel(c *gin.Context) {
	var req service.FunnelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	result, err := h.svc.Analytics.Funnel(c.Request.Context(), req)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": result})
}

func (h *analyticsHandler) Retention(c *gin.Context) {
	var req service.RetentionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	result, err := h.svc.Analytics.Retention(c.Request.Context(), req)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": result})
}

func (h *analyticsHandler) EventProperties(c *gin.Context) {
	var req service.EventPropertyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	result, err := h.svc.Analytics.EventProperties(c.Request.Context(), req)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": result})
}

func (h *analyticsHandler) Export(c *gin.Context) {
	var req service.ExportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	result, err := h.svc.Analytics.Export(c.Request.Context(), req)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	if c.Query("format") == "csv" {
		content, csvErr := h.svc.Analytics.ExportCSV(result)
		if csvErr != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": csvErr.Error()})
			return
		}
		c.Header("Content-Disposition", `attachment; filename="`+result.Filename+`"`)
		c.Data(http.StatusOK, "text/csv; charset=utf-8", content)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": result})
}
