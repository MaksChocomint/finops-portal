package alerts

import (
	"context"
	"strings"

	"finops-portal/api/internal/domain"
)

type repository interface {
	ListAlerts(ctx context.Context) ([]domain.Alert, error)
	MarkAlertRead(ctx context.Context, id string) error
}

type Service struct {
	repo repository
}

func NewService(repo repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) ListAlerts(ctx context.Context) ([]domain.Alert, error) {
	return s.repo.ListAlerts(ctx)
}

func (s *Service) MarkAlertRead(ctx context.Context, id string) error {
	if strings.TrimSpace(id) == "" {
		return domain.NewBadRequest("alert id is required")
	}
	return s.repo.MarkAlertRead(ctx, id)
}
