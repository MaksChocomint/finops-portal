package httpapi

import (
	"net/http"
	"time"

	"finops-portal/api/internal/interfaces/http/middleware"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	deps Dependencies
}

func NewRouter(deps Dependencies) http.Handler {
	h := &Handler{deps: deps}

	r := gin.Default()
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PATCH", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Authorization", "Content-Type"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: false,
		MaxAge:           12 * time.Hour,
	}))

	r.GET("/health", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })
	r.POST("/auth/login", h.login)

	authenticated := r.Group("/")
	authenticated.Use(middleware.Auth(deps.Tokens))
	{
		authenticated.GET("/auth/me", h.me)
		authenticated.GET("/dashboard/my-day", h.myDay)

		authenticated.GET("/metrics", h.listMetrics)
		authenticated.POST("/metrics/import", h.importMetrics)
		authenticated.GET("/metrics/catalog", h.listMetricCatalog)
		authenticated.PATCH("/metrics/:code/catalog", h.updateMetricCatalog)
		authenticated.GET("/metrics/plan-fact", h.planFact)

		authenticated.GET("/imports", h.listImports)
		authenticated.GET("/alerts", h.listAlerts)
		authenticated.PATCH("/alerts/:id/read", h.markAlertRead)

		authenticated.GET("/process-tasks", h.listProcessTasks)
		authenticated.PATCH("/process-tasks/:id/status", h.updateTaskStatus)

		authenticated.GET("/tickets", h.listTickets)
		authenticated.POST("/tickets", h.createTicket)
		authenticated.PATCH("/tickets/:id/status", h.updateTicketStatus)
		authenticated.GET("/tickets/:id/comments", h.listTicketComments)
		authenticated.POST("/tickets/:id/comments", h.addTicketComment)

		authenticated.GET("/reports/metrics.csv", h.exportMetricsCSV)
	}

	return r
}
