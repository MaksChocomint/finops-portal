package dashboard

import (
	"context"

	"finops-portal/api/internal/domain"
)

type repository interface {
	GetMyDay(ctx context.Context, role string) (domain.MyDay, error)
}

type Service struct {
	repo repository
}

func NewService(repo repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) GetMyDay(ctx context.Context, role string) (domain.MyDay, error) {
	return s.repo.GetMyDay(ctx, role)
}
