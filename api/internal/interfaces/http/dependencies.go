package httpapi

import (
	"context"

	"finops-portal/api/internal/domain"
)

type AuthService interface {
	Login(ctx context.Context, email, password string) (domain.LoginResponse, error)
}

type DashboardService interface {
	GetMyDay(ctx context.Context, role string) (domain.MyDay, error)
}

type MetricsService interface {
	ListMetricSnapshots(ctx context.Context) ([]domain.MetricSnapshot, error)
	ListMetricCatalog(ctx context.Context) ([]domain.MetricCatalogItem, error)
	UpdateMetricCatalog(ctx context.Context, update domain.UpdateMetricCatalog) error
	ListPlanFact(ctx context.Context) ([]domain.PlanFactItem, error)
	ImportMetrics(ctx context.Context, createdBy string, rows []domain.MetricImportRow) (domain.ImportResult, error)
	ListImports(ctx context.Context) ([]domain.ImportJob, error)
}

type AlertsService interface {
	ListAlerts(ctx context.Context) ([]domain.Alert, error)
	MarkAlertRead(ctx context.Context, id string) error
}

type TasksService interface {
	ListProcessTasks(ctx context.Context) ([]domain.ProcessTask, error)
	UpdateProcessTaskStatus(ctx context.Context, id, status string) error
}

type TicketsService interface {
	ListTickets(ctx context.Context) ([]domain.Ticket, error)
	CreateTicket(ctx context.Context, authorID string, ticket domain.CreateTicket) (string, error)
	UpdateTicketStatus(ctx context.Context, ticketID, status string) error
	ListTicketComments(ctx context.Context, ticketID string) ([]domain.TicketComment, error)
	AddTicketComment(ctx context.Context, ticketID, authorID, message string) error
}

type ReportsService interface {
	MetricsCSVRows(ctx context.Context) ([]domain.MetricSnapshot, error)
}

type TokenParser interface {
	ParseToken(token string) (domain.AuthClaims, error)
}

type Dependencies struct {
	Auth      AuthService
	Dashboard DashboardService
	Metrics   MetricsService
	Alerts    AlertsService
	Tasks     TasksService
	Tickets   TicketsService
	Reports   ReportsService
	Tokens    TokenParser
}
