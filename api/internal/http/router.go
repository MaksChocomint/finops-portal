package http

import (
	"context"
	"encoding/csv"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"finops-portal/api/internal/config"
	"finops-portal/api/internal/http/middleware"
	"finops-portal/api/internal/models"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

type handler struct {
	cfg config.Config
	db  *pgxpool.Pool
}

func NewRouter(cfg config.Config, pool *pgxpool.Pool) http.Handler {
	h := &handler{cfg: cfg, db: pool}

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

	auth := r.Group("/")
	auth.Use(middleware.Auth(cfg.JWTSecret))
	{
		auth.GET("/auth/me", h.me)
		auth.GET("/dashboard/my-day", h.myDay)

		auth.GET("/metrics", h.getMetrics)
		auth.POST("/metrics/import", h.importMetrics)
		auth.GET("/metrics/catalog", h.metricsCatalog)
		auth.PATCH("/metrics/:code/catalog", h.updateMetricCatalog)
		auth.GET("/metrics/plan-fact", h.planFact)

		auth.GET("/imports", h.listImports)
		auth.GET("/alerts", h.listAlerts)
		auth.PATCH("/alerts/:id/read", h.readAlert)

		auth.GET("/process-tasks", h.listProcessTasks)
		auth.PATCH("/process-tasks/:id/status", h.updateTaskStatus)

		auth.GET("/tickets", h.listTickets)
		auth.POST("/tickets", h.createTicket)
		auth.PATCH("/tickets/:id/status", h.updateTicketStatus)
		auth.GET("/tickets/:id/comments", h.listTicketComments)
		auth.POST("/tickets/:id/comments", h.addTicketComment)

		auth.GET("/reports/metrics.csv", h.exportMetricsCSV)
	}

	return r
}

func (h *handler) login(c *gin.Context) {
	var req models.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	var user models.User
	var hash string
	err := h.db.QueryRow(ctx, `SELECT id, email, full_name, role, password_hash FROM users WHERE lower(email)=lower($1)`, req.Email).
		Scan(&user.ID, &user.Email, &user.FullName, &user.Role, &hash)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(req.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}

	claims := middleware.Claims{
		UserID: user.ID,
		Role:   user.Role,
		Email:  user.Email,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(h.cfg.JWTSecret))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "token sign error"})
		return
	}

	c.JSON(http.StatusOK, models.LoginResponse{AccessToken: tokenString, User: user})
}

func (h *handler) me(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"id":       c.GetString("userId"),
		"email":    c.GetString("email"),
		"role":     c.GetString("role"),
		"fullName": "",
	})
}

func (h *handler) myDay(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	role := c.GetString("role")
	var tasksToday, overdueTasks, openTickets, unreadAlerts int

	if err := h.db.QueryRow(ctx, `SELECT COUNT(*) FROM process_tasks WHERE owner_role=$1 AND status!='done'`, role).Scan(&tasksToday); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if err := h.db.QueryRow(ctx, `SELECT COUNT(*) FROM process_tasks WHERE owner_role=$1 AND status!='done' AND due_at < now()`, role).Scan(&overdueTasks); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if err := h.db.QueryRow(ctx, `SELECT COUNT(*) FROM tickets WHERE status!='done'`).Scan(&openTickets); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if err := h.db.QueryRow(ctx, `SELECT COUNT(*) FROM alerts WHERE is_read=false`).Scan(&unreadAlerts); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"tasksToday":   tasksToday,
		"overdueTasks": overdueTasks,
		"openTickets":  openTickets,
		"unreadAlerts": unreadAlerts,
	})
}

func (h *handler) getMetrics(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	rows, err := h.db.Query(ctx, `
		SELECT p.name, m.code, m.name, mv.value::float8, mv.date::text
		FROM metric_values mv
		JOIN products p ON p.id = mv.product_id
		JOIN metrics m ON m.id = mv.metric_id
		ORDER BY mv.date DESC, p.name, m.code`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	items := make([]models.MetricSnapshot, 0)
	for rows.Next() {
		var item models.MetricSnapshot
		if err := rows.Scan(&item.ProductName, &item.MetricCode, &item.MetricName, &item.Value, &item.Date); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		items = append(items, item)
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *handler) metricsCatalog(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	rows, err := h.db.Query(ctx, `SELECT code, name, description, formula, unit FROM metrics ORDER BY code`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	items := make([]gin.H, 0)
	for rows.Next() {
		var code, name, desc, formula, unit string
		if err := rows.Scan(&code, &name, &desc, &formula, &unit); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		items = append(items, gin.H{"code": code, "name": name, "description": desc, "formula": formula, "unit": unit})
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *handler) updateMetricCatalog(c *gin.Context) {
	var req models.UpdateMetricCatalogRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	cmd, err := h.db.Exec(ctx, `UPDATE metrics SET name=$1, description=$2, formula=$3, unit=$4 WHERE code=$5`,
		req.Name, req.Description, req.Formula, req.Unit, strings.ToLower(c.Param("code")))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if cmd.RowsAffected() == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "metric not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"updated": true})
}

func (h *handler) planFact(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	rows, err := h.db.Query(ctx, `
		SELECT p.name, m.code, m.name,
			COALESCE(MAX(CASE WHEN mt.scenario='plan' THEN mt.value END),0)::float8 AS plan,
			COALESCE(MAX(CASE WHEN mt.scenario='fact' THEN mt.value END),0)::float8 AS fact,
			MAX(mt.date)::text AS date
		FROM metric_targets mt
		JOIN products p ON p.id = mt.product_id
		JOIN metrics m ON m.id = mt.metric_id
		GROUP BY p.name, m.code, m.name
		ORDER BY p.name, m.code`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	items := make([]gin.H, 0)
	for rows.Next() {
		var product, code, name, date string
		var plan, fact float64
		if err := rows.Scan(&product, &code, &name, &plan, &fact, &date); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		items = append(items, gin.H{"productName": product, "metricCode": code, "metricName": name, "plan": plan, "fact": fact, "date": date})
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *handler) importMetrics(c *gin.Context) {
	var req struct {
		Rows []models.MetricImportRow `json:"rows" binding:"required,min=1"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 15*time.Second)
	defer cancel()

	importID := uuid.NewString()
	userID, _ := uuid.Parse(c.GetString("userId"))
	_, _ = h.db.Exec(ctx, `INSERT INTO import_jobs(id,source,status,rows_total,rows_loaded,error_message,created_by) VALUES($1,$2,'running',$3,0,'',$4)`,
		importID, "manual-json", len(req.Rows), userID)

	tx, err := h.db.Begin(ctx)
	if err != nil {
		h.failImport(ctx, importID, err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer tx.Rollback(ctx)

	inserted := 0
	for _, row := range req.Rows {
		var productID, metricID string
		err := tx.QueryRow(ctx, `SELECT id FROM products WHERE name ILIKE $1 OR replace(lower(name),' ','-')=$2 LIMIT 1`, row.ProductCode, strings.ToLower(row.ProductCode)).Scan(&productID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				h.failImport(ctx, importID, "unknown product "+row.ProductCode)
				c.JSON(http.StatusBadRequest, gin.H{"error": "unknown product " + row.ProductCode})
				return
			}
			h.failImport(ctx, importID, err.Error())
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		err = tx.QueryRow(ctx, `SELECT id FROM metrics WHERE code=$1`, strings.ToLower(row.MetricCode)).Scan(&metricID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				h.failImport(ctx, importID, "unknown metric "+row.MetricCode)
				c.JSON(http.StatusBadRequest, gin.H{"error": "unknown metric " + row.MetricCode})
				return
			}
			h.failImport(ctx, importID, err.Error())
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO metric_values(id, product_id, metric_id, value, date)
			VALUES($1,$2,$3,$4,$5)
			ON CONFLICT (product_id, metric_id, date)
			DO UPDATE SET value = EXCLUDED.value`, uuid.NewString(), productID, metricID, row.Value, row.Date); err != nil {
			h.failImport(ctx, importID, err.Error())
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		inserted++
	}

	if err := tx.Commit(ctx); err != nil {
		h.failImport(ctx, importID, err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	_, _ = h.db.Exec(ctx, `UPDATE import_jobs SET status='success', rows_loaded=$1, error_message='' WHERE id=$2`, inserted, importID)
	c.JSON(http.StatusOK, gin.H{"inserted": inserted, "importId": importID})
}

func (h *handler) failImport(ctx context.Context, importID, msg string) {
	_, _ = h.db.Exec(ctx, `UPDATE import_jobs SET status='failed', error_message=$1 WHERE id=$2`, msg, importID)
}

func (h *handler) listImports(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	rows, err := h.db.Query(ctx, `SELECT id, source, status, rows_total, rows_loaded, error_message, created_at FROM import_jobs ORDER BY created_at DESC LIMIT 50`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()
	items := make([]gin.H, 0)
	for rows.Next() {
		var id, source, status, errMsg string
		var rowsTotal, rowsLoaded int
		var created time.Time
		if err := rows.Scan(&id, &source, &status, &rowsTotal, &rowsLoaded, &errMsg, &created); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		items = append(items, gin.H{"id": id, "source": source, "status": status, "rowsTotal": rowsTotal, "rowsLoaded": rowsLoaded, "errorMessage": errMsg, "createdAt": created})
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *handler) listAlerts(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	rows, err := h.db.Query(ctx, `SELECT id, type, severity, message, is_read, created_at FROM alerts ORDER BY created_at DESC LIMIT 50`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()
	items := make([]gin.H, 0)
	for rows.Next() {
		var id, t, sev, msg string
		var read bool
		var created time.Time
		if err := rows.Scan(&id, &t, &sev, &msg, &read, &created); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		items = append(items, gin.H{"id": id, "type": t, "severity": sev, "message": msg, "isRead": read, "createdAt": created})
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *handler) readAlert(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	cmd, err := h.db.Exec(ctx, `UPDATE alerts SET is_read=true WHERE id=$1`, c.Param("id"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if cmd.RowsAffected() == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "alert not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"updated": true})
}

func (h *handler) listProcessTasks(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	rows, err := h.db.Query(ctx, `SELECT id, title, status, owner_role, due_at FROM process_tasks ORDER BY due_at`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	items := make([]gin.H, 0)
	for rows.Next() {
		var id, title, status, ownerRole string
		var dueAt time.Time
		if err := rows.Scan(&id, &title, &status, &ownerRole, &dueAt); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		items = append(items, gin.H{"id": id, "title": title, "status": status, "ownerRole": ownerRole, "dueAt": dueAt})
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *handler) updateTaskStatus(c *gin.Context) {
	id := c.Param("id")
	var req struct {
		Status string `json:"status" binding:"required,oneof=todo in_progress done"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	cmd, err := h.db.Exec(ctx, `UPDATE process_tasks SET status=$1 WHERE id=$2`, req.Status, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if cmd.RowsAffected() == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"updated": true})
}

func (h *handler) listTickets(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	rows, err := h.db.Query(ctx, `
		SELECT t.id, t.title, t.description, t.priority, t.status, t.created_at, u.full_name
		FROM tickets t
		JOIN users u ON u.id = t.author_id
		ORDER BY t.created_at DESC`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	items := make([]gin.H, 0)
	for rows.Next() {
		var id, title, description, priority, status, author string
		var createdAt time.Time
		if err := rows.Scan(&id, &title, &description, &priority, &status, &createdAt, &author); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		items = append(items, gin.H{
			"id": id, "title": title, "description": description, "priority": priority, "status": status,
			"createdAt": createdAt, "author": author,
		})
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *handler) createTicket(c *gin.Context) {
	var req models.CreateTicketRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	id := uuid.NewString()
	_, err := h.db.Exec(ctx, `INSERT INTO tickets(id,title,description,priority,status,author_id) VALUES($1,$2,$3,$4,'open',$5)`,
		id, req.Title, req.Description, req.Priority, c.GetString("userId"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"id": id})
}

func (h *handler) updateTicketStatus(c *gin.Context) {
	var req models.UpdateTicketStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	cmd, err := h.db.Exec(ctx, `UPDATE tickets SET status=$1, updated_at=now() WHERE id=$2`, req.Status, c.Param("id"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if cmd.RowsAffected() == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "ticket not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"updated": true})
}

func (h *handler) listTicketComments(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	rows, err := h.db.Query(ctx, `
		SELECT tc.id, tc.message, tc.created_at, u.full_name
		FROM ticket_comments tc
		JOIN users u ON u.id = tc.author_id
		WHERE tc.ticket_id = $1
		ORDER BY tc.created_at`, c.Param("id"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()
	items := make([]gin.H, 0)
	for rows.Next() {
		var id, message, author string
		var createdAt time.Time
		if err := rows.Scan(&id, &message, &createdAt, &author); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		items = append(items, gin.H{"id": id, "message": message, "author": author, "createdAt": createdAt})
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *handler) addTicketComment(c *gin.Context) {
	var req models.AddTicketCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	_, err := h.db.Exec(ctx, `INSERT INTO ticket_comments(id,ticket_id,author_id,message) VALUES($1,$2,$3,$4)`,
		uuid.NewString(), c.Param("id"), c.GetString("userId"), req.Message)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"created": true})
}

func (h *handler) exportMetricsCSV(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()
	rows, err := h.db.Query(ctx, `
		SELECT p.name, m.code, m.name, mv.value::float8, mv.date::text
		FROM metric_values mv
		JOIN products p ON p.id = mv.product_id
		JOIN metrics m ON m.id = mv.metric_id
		ORDER BY mv.date DESC, p.name, m.code`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	c.Header("Content-Disposition", "attachment; filename=metrics_report.csv")
	c.Header("Content-Type", "text/csv")
	w := csv.NewWriter(c.Writer)
	_ = w.Write([]string{"product", "metric_code", "metric_name", "value", "date"})
	for rows.Next() {
		var pName, code, mName, date string
		var value float64
		if err := rows.Scan(&pName, &code, &mName, &value, &date); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		_ = w.Write([]string{pName, code, mName, strconv.FormatFloat(value, 'f', 4, 64), date})
	}
	w.Flush()
}
