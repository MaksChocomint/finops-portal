package main

import (
	"context"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"finops-portal/api/internal/application/alerts"
	"finops-portal/api/internal/application/auth"
	"finops-portal/api/internal/application/dashboard"
	"finops-portal/api/internal/application/metrics"
	"finops-portal/api/internal/application/reports"
	"finops-portal/api/internal/application/tasks"
	"finops-portal/api/internal/application/tickets"
	"finops-portal/api/internal/config"
	"finops-portal/api/internal/db"
	"finops-portal/api/internal/infrastructure/postgres"
	"finops-portal/api/internal/infrastructure/security"
	httpapi "finops-portal/api/internal/interfaces/http"
)

func main() {
	cfg := config.Load()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := db.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("db connect error: %v", err)
	}
	defer pool.Close()

	if err := db.Bootstrap(ctx, pool); err != nil {
		log.Fatalf("db bootstrap error: %v", err)
	}

	repo := postgres.NewRepository(pool)
	jwtManager := security.NewJWTManager(cfg.JWTSecret, 24*time.Hour)

	router := httpapi.NewRouter(httpapi.Dependencies{
		Auth:      auth.NewService(repo, jwtManager),
		Dashboard: dashboard.NewService(repo),
		Metrics:   metrics.NewService(repo),
		Alerts:    alerts.NewService(repo),
		Tasks:     tasks.NewService(repo),
		Tickets:   tickets.NewService(repo),
		Reports:   reports.NewService(repo),
		Tokens:    jwtManager,
	})

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			log.Printf("shutdown error: %v", err)
		}
	}()

	log.Printf("api listening on :%s", cfg.Port)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server error: %v", err)
	}
}
