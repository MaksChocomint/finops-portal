package postgres

import (
	"context"
	"errors"
	"strings"

	"finops-portal/api/internal/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) FindUserByEmail(ctx context.Context, email string) (domain.User, string, error) {
	var user domain.User
	var passwordHash string
	err := r.pool.QueryRow(ctx,
		`SELECT id, email, full_name, role, password_hash FROM users WHERE lower(email)=lower($1)`,
		email,
	).Scan(&user.ID, &user.Email, &user.FullName, &user.Role, &passwordHash)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.User{}, "", domain.ErrInvalidCredentials
		}
		return domain.User{}, "", err
	}
	return user, passwordHash, nil
}

func (r *Repository) GetMyDay(ctx context.Context, role string) (domain.MyDay, error) {
	var myDay domain.MyDay

	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM process_tasks WHERE owner_role=$1 AND status!='done'`, role).Scan(&myDay.TasksToday); err != nil {
		return domain.MyDay{}, err
	}
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM process_tasks WHERE owner_role=$1 AND status!='done' AND due_at < now()`, role).Scan(&myDay.OverdueTasks); err != nil {
		return domain.MyDay{}, err
	}
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM tickets WHERE status!='done'`).Scan(&myDay.OpenTickets); err != nil {
		return domain.MyDay{}, err
	}
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM alerts WHERE is_read=false`).Scan(&myDay.UnreadAlerts); err != nil {
		return domain.MyDay{}, err
	}

	return myDay, nil
}

func (r *Repository) ListMetricSnapshots(ctx context.Context) ([]domain.MetricSnapshot, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT p.name, m.code, m.name, mv.value::float8, mv.date::text
		FROM metric_values mv
		JOIN products p ON p.id = mv.product_id
		JOIN metrics m ON m.id = mv.metric_id
		ORDER BY mv.date DESC, p.name, m.code`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]domain.MetricSnapshot, 0)
	for rows.Next() {
		var item domain.MetricSnapshot
		if err := rows.Scan(&item.ProductName, &item.MetricCode, &item.MetricName, &item.Value, &item.Date); err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	return items, nil
}

func (r *Repository) ListMetricCatalog(ctx context.Context) ([]domain.MetricCatalogItem, error) {
	rows, err := r.pool.Query(ctx, `SELECT code, name, description, formula, unit FROM metrics ORDER BY code`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]domain.MetricCatalogItem, 0)
	for rows.Next() {
		var item domain.MetricCatalogItem
		if err := rows.Scan(&item.Code, &item.Name, &item.Description, &item.Formula, &item.Unit); err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	return items, nil
}

func (r *Repository) UpdateMetricCatalog(ctx context.Context, update domain.UpdateMetricCatalog) error {
	cmd, err := r.pool.Exec(ctx,
		`UPDATE metrics SET name=$1, description=$2, formula=$3, unit=$4 WHERE code=$5`,
		update.Name,
		update.Description,
		update.Formula,
		update.Unit,
		strings.ToLower(update.Code),
	)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return domain.ErrNotFound
	}

	return nil
}

func (r *Repository) ListPlanFact(ctx context.Context) ([]domain.PlanFactItem, error) {
	rows, err := r.pool.Query(ctx, `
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
		return nil, err
	}
	defer rows.Close()

	items := make([]domain.PlanFactItem, 0)
	for rows.Next() {
		var item domain.PlanFactItem
		if err := rows.Scan(&item.ProductName, &item.MetricCode, &item.MetricName, &item.Plan, &item.Fact, &item.Date); err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	return items, nil
}

func (r *Repository) ImportMetrics(ctx context.Context, createdBy string, rows []domain.MetricImportRow) (domain.ImportResult, error) {
	importID := uuid.NewString()
	_, _ = r.pool.Exec(ctx,
		`INSERT INTO import_jobs(id,source,status,rows_total,rows_loaded,error_message,created_by) VALUES($1,$2,'running',$3,0,'',$4)`,
		importID,
		"manual-json",
		len(rows),
		createdBy,
	)

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		r.failImport(ctx, importID, err.Error())
		return domain.ImportResult{}, err
	}
	defer tx.Rollback(ctx)

	inserted := 0
	for _, row := range rows {
		var productID string
		err := tx.QueryRow(ctx,
			`SELECT id FROM products WHERE name ILIKE $1 OR replace(lower(name),' ','-')=$2 LIMIT 1`,
			row.ProductCode,
			strings.ToLower(row.ProductCode),
		).Scan(&productID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				msg := "unknown product " + row.ProductCode
				r.failImport(ctx, importID, msg)
				return domain.ImportResult{}, domain.NewBadRequest(msg)
			}
			r.failImport(ctx, importID, err.Error())
			return domain.ImportResult{}, err
		}

		var metricID string
		err = tx.QueryRow(ctx,
			`SELECT id FROM metrics WHERE code=$1`,
			strings.ToLower(row.MetricCode),
		).Scan(&metricID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				msg := "unknown metric " + row.MetricCode
				r.failImport(ctx, importID, msg)
				return domain.ImportResult{}, domain.NewBadRequest(msg)
			}
			r.failImport(ctx, importID, err.Error())
			return domain.ImportResult{}, err
		}

		if _, err := tx.Exec(ctx, `
			INSERT INTO metric_values(id, product_id, metric_id, value, date)
			VALUES($1,$2,$3,$4,$5)
			ON CONFLICT (product_id, metric_id, date)
			DO UPDATE SET value = EXCLUDED.value`,
			uuid.NewString(),
			productID,
			metricID,
			row.Value,
			row.Date,
		); err != nil {
			r.failImport(ctx, importID, err.Error())
			return domain.ImportResult{}, err
		}

		inserted++
	}

	if err := tx.Commit(ctx); err != nil {
		r.failImport(ctx, importID, err.Error())
		return domain.ImportResult{}, err
	}

	_, _ = r.pool.Exec(ctx, `UPDATE import_jobs SET status='success', rows_loaded=$1, error_message='' WHERE id=$2`, inserted, importID)

	return domain.ImportResult{ImportID: importID, Inserted: inserted}, nil
}

func (r *Repository) failImport(ctx context.Context, importID, message string) {
	_, _ = r.pool.Exec(ctx, `UPDATE import_jobs SET status='failed', error_message=$1 WHERE id=$2`, message, importID)
}

func (r *Repository) ListImports(ctx context.Context) ([]domain.ImportJob, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, source, status, rows_total, rows_loaded, error_message, created_at FROM import_jobs ORDER BY created_at DESC LIMIT 50`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]domain.ImportJob, 0)
	for rows.Next() {
		var item domain.ImportJob
		if err := rows.Scan(&item.ID, &item.Source, &item.Status, &item.RowsTotal, &item.RowsLoaded, &item.ErrorMessage, &item.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	return items, nil
}

func (r *Repository) ListAlerts(ctx context.Context) ([]domain.Alert, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, type, severity, message, is_read, created_at FROM alerts ORDER BY created_at DESC LIMIT 50`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]domain.Alert, 0)
	for rows.Next() {
		var item domain.Alert
		if err := rows.Scan(&item.ID, &item.Type, &item.Severity, &item.Message, &item.IsRead, &item.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	return items, nil
}

func (r *Repository) MarkAlertRead(ctx context.Context, id string) error {
	cmd, err := r.pool.Exec(ctx, `UPDATE alerts SET is_read=true WHERE id=$1`, id)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return domain.ErrNotFound
	}

	return nil
}

func (r *Repository) ListProcessTasks(ctx context.Context) ([]domain.ProcessTask, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, title, status, owner_role, due_at FROM process_tasks ORDER BY due_at`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]domain.ProcessTask, 0)
	for rows.Next() {
		var item domain.ProcessTask
		if err := rows.Scan(&item.ID, &item.Title, &item.Status, &item.OwnerRole, &item.DueAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	return items, nil
}

func (r *Repository) UpdateProcessTaskStatus(ctx context.Context, id, status string) error {
	cmd, err := r.pool.Exec(ctx, `UPDATE process_tasks SET status=$1 WHERE id=$2`, status, id)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return domain.ErrNotFound
	}

	return nil
}

func (r *Repository) ListTickets(ctx context.Context) ([]domain.Ticket, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT t.id, t.title, t.description, t.priority, t.status, t.created_at, u.full_name
		FROM tickets t
		JOIN users u ON u.id = t.author_id
		ORDER BY t.created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]domain.Ticket, 0)
	for rows.Next() {
		var item domain.Ticket
		if err := rows.Scan(&item.ID, &item.Title, &item.Description, &item.Priority, &item.Status, &item.CreatedAt, &item.Author); err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	return items, nil
}

func (r *Repository) CreateTicket(ctx context.Context, authorID string, ticket domain.CreateTicket) (string, error) {
	id := uuid.NewString()
	_, err := r.pool.Exec(ctx,
		`INSERT INTO tickets(id,title,description,priority,status,author_id) VALUES($1,$2,$3,$4,'open',$5)`,
		id,
		ticket.Title,
		ticket.Description,
		ticket.Priority,
		authorID,
	)
	if err != nil {
		return "", err
	}

	return id, nil
}

func (r *Repository) UpdateTicketStatus(ctx context.Context, ticketID, status string) error {
	cmd, err := r.pool.Exec(ctx, `UPDATE tickets SET status=$1, updated_at=now() WHERE id=$2`, status, ticketID)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return domain.ErrNotFound
	}

	return nil
}

func (r *Repository) ListTicketComments(ctx context.Context, ticketID string) ([]domain.TicketComment, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT tc.id, tc.message, tc.created_at, u.full_name
		FROM ticket_comments tc
		JOIN users u ON u.id = tc.author_id
		WHERE tc.ticket_id = $1
		ORDER BY tc.created_at`, ticketID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]domain.TicketComment, 0)
	for rows.Next() {
		var item domain.TicketComment
		if err := rows.Scan(&item.ID, &item.Message, &item.CreatedAt, &item.Author); err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	return items, nil
}

func (r *Repository) AddTicketComment(ctx context.Context, ticketID, authorID, message string) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO ticket_comments(id,ticket_id,author_id,message) VALUES($1,$2,$3,$4)`,
		uuid.NewString(),
		ticketID,
		authorID,
		message,
	)
	return err
}
