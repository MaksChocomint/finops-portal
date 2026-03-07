package reports

import (
	"context"

	"finops-portal/api/internal/domain"
)

type repository interface {
	ListMetricSnapshots(ctx context.Context) ([]domain.MetricSnapshot, error)
}

type Service struct {
	repo repository
}

func NewService(repo repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) MetricsCSVRows(ctx context.Context) ([]domain.MetricSnapshot, error) {
	return s.repo.ListMetricSnapshots(ctx)
}
