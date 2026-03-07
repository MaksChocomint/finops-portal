package metrics

import (
	"context"
	"strings"

	"finops-portal/api/internal/domain"
)

type repository interface {
	ListMetricSnapshots(ctx context.Context) ([]domain.MetricSnapshot, error)
	ListMetricCatalog(ctx context.Context) ([]domain.MetricCatalogItem, error)
	UpdateMetricCatalog(ctx context.Context, update domain.UpdateMetricCatalog) error
	ListPlanFact(ctx context.Context) ([]domain.PlanFactItem, error)
	ImportMetrics(ctx context.Context, createdBy string, rows []domain.MetricImportRow) (domain.ImportResult, error)
	ListImports(ctx context.Context) ([]domain.ImportJob, error)
}

type Service struct {
	repo repository
}

func NewService(repo repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) ListMetricSnapshots(ctx context.Context) ([]domain.MetricSnapshot, error) {
	return s.repo.ListMetricSnapshots(ctx)
}

func (s *Service) ListMetricCatalog(ctx context.Context) ([]domain.MetricCatalogItem, error) {
	return s.repo.ListMetricCatalog(ctx)
}

func (s *Service) UpdateMetricCatalog(ctx context.Context, update domain.UpdateMetricCatalog) error {
	if strings.TrimSpace(update.Code) == "" {
		return domain.NewBadRequest("metric code is required")
	}
	if strings.TrimSpace(update.Name) == "" {
		return domain.NewBadRequest("name is required")
	}
	if strings.TrimSpace(update.Description) == "" {
		return domain.NewBadRequest("description is required")
	}
	return s.repo.UpdateMetricCatalog(ctx, update)
}

func (s *Service) ListPlanFact(ctx context.Context) ([]domain.PlanFactItem, error) {
	return s.repo.ListPlanFact(ctx)
}

func (s *Service) ImportMetrics(ctx context.Context, createdBy string, rows []domain.MetricImportRow) (domain.ImportResult, error) {
	if len(rows) == 0 {
		return domain.ImportResult{}, domain.NewBadRequest("rows is required")
	}
	for _, row := range rows {
		if strings.TrimSpace(row.ProductCode) == "" || strings.TrimSpace(row.MetricCode) == "" || strings.TrimSpace(row.Date) == "" {
			return domain.ImportResult{}, domain.NewBadRequest("productCode, metricCode and date are required")
		}
	}
	return s.repo.ImportMetrics(ctx, createdBy, rows)
}

func (s *Service) ListImports(ctx context.Context) ([]domain.ImportJob, error) {
	return s.repo.ListImports(ctx)
}
