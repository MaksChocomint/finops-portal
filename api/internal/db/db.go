package db

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

func NewPool(ctx context.Context, dsn string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, err
	}
	cfg.MaxConns = 10
	cfg.MinConns = 1
	cfg.MaxConnLifetime = time.Hour
	return pgxpool.NewWithConfig(ctx, cfg)
}

func Bootstrap(ctx context.Context, pool *pgxpool.Pool) error {
	if err := migrate(ctx, pool); err != nil {
		return err
	}
	return seed(ctx, pool)
}

func migrate(ctx context.Context, pool *pgxpool.Pool) error {
	queries := []string{
		`CREATE EXTENSION IF NOT EXISTS "uuid-ossp";`,
		`CREATE TABLE IF NOT EXISTS users (
			id UUID PRIMARY KEY,
			email TEXT UNIQUE NOT NULL,
			full_name TEXT NOT NULL,
			role TEXT NOT NULL CHECK (role IN ('admin','manager','analyst','developer')),
			password_hash TEXT NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT now()
		);`,
		`CREATE TABLE IF NOT EXISTS products (
			id UUID PRIMARY KEY,
			name TEXT NOT NULL,
			owner_team TEXT NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT now()
		);`,
		`CREATE TABLE IF NOT EXISTS metrics (
			id UUID PRIMARY KEY,
			code TEXT UNIQUE NOT NULL,
			name TEXT NOT NULL,
			description TEXT NOT NULL,
			formula TEXT NOT NULL DEFAULT '',
			unit TEXT NOT NULL DEFAULT '',
			created_at TIMESTAMPTZ NOT NULL DEFAULT now()
		);`,
		`ALTER TABLE metrics ADD COLUMN IF NOT EXISTS formula TEXT NOT NULL DEFAULT '';`,
		`ALTER TABLE metrics ADD COLUMN IF NOT EXISTS unit TEXT NOT NULL DEFAULT '';`,
		`CREATE TABLE IF NOT EXISTS metric_values (
			id UUID PRIMARY KEY,
			product_id UUID NOT NULL REFERENCES products(id) ON DELETE CASCADE,
			metric_id UUID NOT NULL REFERENCES metrics(id) ON DELETE CASCADE,
			value NUMERIC(20,4) NOT NULL,
			date DATE NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
			UNIQUE(product_id, metric_id, date)
		);`,
		`CREATE INDEX IF NOT EXISTS idx_metric_values_product_metric_date ON metric_values(product_id, metric_id, date);`,
		`CREATE TABLE IF NOT EXISTS process_tasks (
			id UUID PRIMARY KEY,
			title TEXT NOT NULL,
			status TEXT NOT NULL CHECK (status IN ('todo','in_progress','done')) DEFAULT 'todo',
			owner_role TEXT NOT NULL,
			due_at TIMESTAMPTZ NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT now()
		);`,
		`CREATE INDEX IF NOT EXISTS idx_process_tasks_status_due ON process_tasks(status, due_at);`,
		`CREATE TABLE IF NOT EXISTS tickets (
			id UUID PRIMARY KEY,
			title TEXT NOT NULL,
			description TEXT NOT NULL,
			priority TEXT NOT NULL CHECK (priority IN ('low','medium','high')) DEFAULT 'medium',
			status TEXT NOT NULL CHECK (status IN ('open','in_progress','done')) DEFAULT 'open',
			author_id UUID NOT NULL REFERENCES users(id),
			created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
		);`,
		`CREATE INDEX IF NOT EXISTS idx_tickets_status_priority_created ON tickets(status, priority, created_at DESC);`,
		`CREATE TABLE IF NOT EXISTS ticket_comments (
			id UUID PRIMARY KEY,
			ticket_id UUID NOT NULL REFERENCES tickets(id) ON DELETE CASCADE,
			author_id UUID NOT NULL REFERENCES users(id),
			message TEXT NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT now()
		);`,
		`CREATE TABLE IF NOT EXISTS metric_targets (
			id UUID PRIMARY KEY,
			product_id UUID NOT NULL REFERENCES products(id) ON DELETE CASCADE,
			metric_id UUID NOT NULL REFERENCES metrics(id) ON DELETE CASCADE,
			scenario TEXT NOT NULL CHECK (scenario IN ('plan','fact')) DEFAULT 'plan',
			value NUMERIC(20,4) NOT NULL,
			date DATE NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
			UNIQUE(product_id, metric_id, scenario, date)
		);`,
		`CREATE TABLE IF NOT EXISTS import_jobs (
			id UUID PRIMARY KEY,
			source TEXT NOT NULL,
			status TEXT NOT NULL CHECK (status IN ('success','failed','running')) DEFAULT 'running',
			rows_total INT NOT NULL DEFAULT 0,
			rows_loaded INT NOT NULL DEFAULT 0,
			error_message TEXT NOT NULL DEFAULT '',
			created_by UUID REFERENCES users(id),
			created_at TIMESTAMPTZ NOT NULL DEFAULT now()
		);`,
		`CREATE TABLE IF NOT EXISTS alerts (
			id UUID PRIMARY KEY,
			type TEXT NOT NULL,
			severity TEXT NOT NULL CHECK (severity IN ('low','medium','high')) DEFAULT 'medium',
			message TEXT NOT NULL,
			is_read BOOLEAN NOT NULL DEFAULT false,
			created_at TIMESTAMPTZ NOT NULL DEFAULT now()
		);`,
	}

	for _, q := range queries {
		if _, err := pool.Exec(ctx, q); err != nil {
			return err
		}
	}
	return nil
}

func seed(ctx context.Context, pool *pgxpool.Pool) error {
	var count int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM users`).Scan(&count); err != nil {
		return err
	}
	if count == 0 {
		users := []struct {
			Email string
			Name  string
			Role  string
			Pass  string
		}{
			{"admin@finops.local", "System Admin", "admin", "admin123"},
			{"manager@finops.local", "Finance Manager", "manager", "manager123"},
			{"analyst@finops.local", "Business Analyst", "analyst", "analyst123"},
		}

		for _, u := range users {
			hash, err := bcrypt.GenerateFromPassword([]byte(u.Pass), bcrypt.DefaultCost)
			if err != nil {
				return err
			}
			if _, err := pool.Exec(ctx, `INSERT INTO users(id,email,full_name,role,password_hash) VALUES($1,$2,$3,$4,$5)`,
				uuid.New(), u.Email, u.Name, u.Role, string(hash)); err != nil {
				return err
			}
		}
	}

	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM products`).Scan(&count); err != nil {
		return err
	}

	if count == 0 {
		productIDs := map[string]uuid.UUID{
			"nova-pay":     uuid.New(),
			"aurora-suite": uuid.New(),
		}
		metricIDs := map[string]uuid.UUID{
			"revenue": uuid.New(),
			"arpu":    uuid.New(),
			"churn":   uuid.New(),
		}
		if _, err := pool.Exec(ctx, `INSERT INTO products(id,name,owner_team) VALUES
			($1,'Nova Pay','Payments'),
			($2,'Aurora Suite','B2B')`, productIDs["nova-pay"], productIDs["aurora-suite"]); err != nil {
			return err
		}
		if _, err := pool.Exec(ctx, `INSERT INTO metrics(id,code,name,description) VALUES
			($1,'revenue','Revenue','Monthly revenue in RUB'),
			($2,'arpu','ARPU','Average revenue per user'),
			($3,'churn','Churn','Customer churn, %')`, metricIDs["revenue"], metricIDs["arpu"], metricIDs["churn"]); err != nil {
			return err
		}
		if _, err := pool.Exec(ctx, `UPDATE metrics SET formula='SUM(payments)', unit='RUB' WHERE code='revenue'`); err != nil {
			return err
		}
		if _, err := pool.Exec(ctx, `UPDATE metrics SET formula='revenue / active_users', unit='RUB/user' WHERE code='arpu'`); err != nil {
			return err
		}
		if _, err := pool.Exec(ctx, `UPDATE metrics SET formula='lost_users / total_users * 100', unit='%' WHERE code='churn'`); err != nil {
			return err
		}

		today := time.Now().UTC().Format("2006-01-02")
		values := []struct {
			Product string
			Metric  string
			Value   float64
		}{
			{"nova-pay", "revenue", 18200000},
			{"nova-pay", "arpu", 355},
			{"nova-pay", "churn", 4.8},
			{"aurora-suite", "revenue", 12800000},
			{"aurora-suite", "arpu", 510},
			{"aurora-suite", "churn", 3.2},
		}
		for _, v := range values {
			if _, err := pool.Exec(ctx, `INSERT INTO metric_values(id,product_id,metric_id,value,date) VALUES($1,$2,$3,$4,$5)`,
				uuid.New(), productIDs[v.Product], metricIDs[v.Metric], v.Value, today); err != nil {
				return err
			}
		}
		plans := []struct {
			Product string
			Metric  string
			Value   float64
		}{
			{"nova-pay", "revenue", 19000000},
			{"nova-pay", "arpu", 370},
			{"nova-pay", "churn", 4.4},
			{"aurora-suite", "revenue", 13500000},
			{"aurora-suite", "arpu", 530},
			{"aurora-suite", "churn", 3.0},
		}
		for _, v := range plans {
			if _, err := pool.Exec(ctx, `INSERT INTO metric_targets(id,product_id,metric_id,scenario,value,date) VALUES($1,$2,$3,'plan',$4,$5)`,
				uuid.New(), productIDs[v.Product], metricIDs[v.Metric], v.Value, today); err != nil {
				return err
			}
			if _, err := pool.Exec(ctx, `INSERT INTO metric_targets(id,product_id,metric_id,scenario,value,date) VALUES($1,$2,$3,'fact',$4,$5)`,
				uuid.New(), productIDs[v.Product], metricIDs[v.Metric], valuesMap(values, v.Product, v.Metric), today); err != nil {
				return err
			}
		}

		if _, err := pool.Exec(ctx, `INSERT INTO process_tasks(id,title,status,owner_role,due_at) VALUES
			($1,'Close monthly revenue reconciliation','in_progress','manager', now() + interval '1 day'),
			($2,'Validate churn anomalies with BI','todo','analyst', now() + interval '2 day')`, uuid.New(), uuid.New()); err != nil {
			return err
		}

		var analystID uuid.UUID
		if err := pool.QueryRow(ctx, `SELECT id FROM users WHERE role='analyst' LIMIT 1`).Scan(&analystID); err != nil {
			return err
		}
		if _, err := pool.Exec(ctx, `INSERT INTO tickets(id,title,description,priority,status,author_id) VALUES
			($1,'Add quarterly view to revenue dashboard','Need QoQ switch and export for CFO pack','high','open',$2)`, uuid.New(), analystID); err != nil {
			return err
		}
		if _, err := pool.Exec(ctx, `INSERT INTO import_jobs(id,source,status,rows_total,rows_loaded,error_message,created_by)
			VALUES($1,'seed-demo','success',6,6,'',$2)`, uuid.New(), analystID); err != nil {
			return err
		}
		if _, err := pool.Exec(ctx, `INSERT INTO alerts(id,type,severity,message,is_read) VALUES
			($1,'metric_threshold','medium','Churn for Nova Pay is above target by 0.4 p.p.',false),
			($2,'sla','high','Monthly reconciliation task is close to SLA breach.',false)`, uuid.New(), uuid.New()); err != nil {
			return err
		}
	}

	if _, err := pool.Exec(ctx, `UPDATE metrics SET formula='SUM(payments)', unit='RUB' WHERE code='revenue' AND formula=''`); err != nil {
		return err
	}
	if _, err := pool.Exec(ctx, `UPDATE metrics SET formula='revenue / active_users', unit='RUB/user' WHERE code='arpu' AND formula=''`); err != nil {
		return err
	}
	if _, err := pool.Exec(ctx, `UPDATE metrics SET formula='lost_users / total_users * 100', unit='%' WHERE code='churn' AND formula=''`); err != nil {
		return err
	}

	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM metric_targets`).Scan(&count); err != nil {
		return err
	}
	if count == 0 {
		_, err := pool.Exec(ctx, `
			INSERT INTO metric_targets(id,product_id,metric_id,scenario,value,date)
			SELECT uuid_generate_v4(), mv.product_id, mv.metric_id, 'fact', mv.value, mv.date FROM metric_values mv
			ON CONFLICT DO NOTHING`)
		if err != nil {
			return err
		}
		_, err = pool.Exec(ctx, `
			INSERT INTO metric_targets(id,product_id,metric_id,scenario,value,date)
			SELECT uuid_generate_v4(), mv.product_id, mv.metric_id, 'plan',
			       CASE WHEN m.code='churn' THEN mv.value-0.4 ELSE mv.value*1.05 END,
			       mv.date
			FROM metric_values mv
			JOIN metrics m ON m.id = mv.metric_id
			ON CONFLICT DO NOTHING`)
		if err != nil {
			return err
		}
	}

	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM import_jobs`).Scan(&count); err != nil {
		return err
	}
	if count == 0 {
		if _, err := pool.Exec(ctx, `INSERT INTO import_jobs(id,source,status,rows_total,rows_loaded,error_message)
			VALUES($1,'seed-bootstrap','success',0,0,'')`, uuid.New()); err != nil {
			return err
		}
	}

	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM alerts`).Scan(&count); err != nil {
		return err
	}
	if count == 0 {
		if _, err := pool.Exec(ctx, `INSERT INTO alerts(id,type,severity,message,is_read) VALUES
			($1,'metric_threshold','medium','Churn for Nova Pay is above target by 0.4 p.p.',false),
			($2,'sla','high','Monthly reconciliation task is close to SLA breach.',false)`, uuid.New(), uuid.New()); err != nil {
			return err
		}
	}
	fmt.Println("database bootstrapped")
	return nil
}

func valuesMap(values []struct {
	Product string
	Metric  string
	Value   float64
}, product, metric string) float64 {
	for _, v := range values {
		if v.Product == product && v.Metric == metric {
			return v.Value
		}
	}
	return 0
}
