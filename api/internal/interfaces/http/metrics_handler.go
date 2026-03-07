package httpapi

import (
	"context"
	"net/http"
	"time"

	"finops-portal/api/internal/domain"

	"github.com/gin-gonic/gin"
)

type updateMetricCatalogRequest struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description" binding:"required"`
	Formula     string `json:"formula"`
	Unit        string `json:"unit"`
}

type importMetricsRequest struct {
	Rows []domain.MetricImportRow `json:"rows" binding:"required,min=1"`
}

func (h *Handler) listMetrics(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	items, err := h.deps.Metrics.ListMetricSnapshots(ctx)
	if err != nil {
		respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *Handler) listMetricCatalog(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	items, err := h.deps.Metrics.ListMetricCatalog(ctx)
	if err != nil {
		respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *Handler) updateMetricCatalog(c *gin.Context) {
	var req updateMetricCatalogRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	err := h.deps.Metrics.UpdateMetricCatalog(ctx, domain.UpdateMetricCatalog{
		Code:        c.Param("code"),
		Name:        req.Name,
		Description: req.Description,
		Formula:     req.Formula,
		Unit:        req.Unit,
	})
	if err != nil {
		respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"updated": true})
}

func (h *Handler) planFact(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	items, err := h.deps.Metrics.ListPlanFact(ctx)
	if err != nil {
		respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *Handler) importMetrics(c *gin.Context) {
	var req importMetricsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 15*time.Second)
	defer cancel()

	result, err := h.deps.Metrics.ImportMetrics(ctx, c.GetString(contextUserIDKey), req.Rows)
	if err != nil {
		respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, result)
}

func (h *Handler) listImports(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	items, err := h.deps.Metrics.ListImports(ctx)
	if err != nil {
		respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"items": items})
}
