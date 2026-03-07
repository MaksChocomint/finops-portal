package tasks

import (
	"context"
	"strings"

	"finops-portal/api/internal/domain"
)

type repository interface {
	ListProcessTasks(ctx context.Context) ([]domain.ProcessTask, error)
	UpdateProcessTaskStatus(ctx context.Context, id, status string) error
}

type Service struct {
	repo repository
}

var allowedStatuses = map[string]struct{}{
	"todo":        {},
	"in_progress": {},
	"done":        {},
}

func NewService(repo repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) ListProcessTasks(ctx context.Context) ([]domain.ProcessTask, error) {
	return s.repo.ListProcessTasks(ctx)
}

func (s *Service) UpdateProcessTaskStatus(ctx context.Context, id, status string) error {
	if strings.TrimSpace(id) == "" {
		return domain.NewBadRequest("task id is required")
	}
	if _, ok := allowedStatuses[status]; !ok {
		return domain.NewBadRequest("status must be one of: todo, in_progress, done")
	}
	return s.repo.UpdateProcessTaskStatus(ctx, id, status)
}
