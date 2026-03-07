package httpapi

import (
	"context"
	"time"

	"github.com/gin-gonic/gin"
)

func (h *Handler) myDay(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	result, err := h.deps.Dashboard.GetMyDay(ctx, c.GetString(contextUserRoleKey))
	if err != nil {
		respondError(c, err)
		return
	}

	c.JSON(200, result)
}
