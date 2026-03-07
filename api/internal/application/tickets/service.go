package tickets

import (
	"context"
	"strings"

	"finops-portal/api/internal/domain"
)

type repository interface {
	ListTickets(ctx context.Context) ([]domain.Ticket, error)
	CreateTicket(ctx context.Context, authorID string, ticket domain.CreateTicket) (string, error)
	UpdateTicketStatus(ctx context.Context, ticketID, status string) error
	ListTicketComments(ctx context.Context, ticketID string) ([]domain.TicketComment, error)
	AddTicketComment(ctx context.Context, ticketID, authorID, message string) error
}

type Service struct {
	repo repository
}

var allowedPriorities = map[string]struct{}{
	"low":    {},
	"medium": {},
	"high":   {},
}

var allowedStatuses = map[string]struct{}{
	"open":        {},
	"in_progress": {},
	"done":        {},
}

func NewService(repo repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) ListTickets(ctx context.Context) ([]domain.Ticket, error) {
	return s.repo.ListTickets(ctx)
}

func (s *Service) CreateTicket(ctx context.Context, authorID string, ticket domain.CreateTicket) (string, error) {
	if strings.TrimSpace(ticket.Title) == "" || strings.TrimSpace(ticket.Description) == "" {
		return "", domain.NewBadRequest("title and description are required")
	}
	if _, ok := allowedPriorities[ticket.Priority]; !ok {
		return "", domain.NewBadRequest("priority must be one of: low, medium, high")
	}
	return s.repo.CreateTicket(ctx, authorID, ticket)
}

func (s *Service) UpdateTicketStatus(ctx context.Context, ticketID, status string) error {
	if strings.TrimSpace(ticketID) == "" {
		return domain.NewBadRequest("ticket id is required")
	}
	if _, ok := allowedStatuses[status]; !ok {
		return domain.NewBadRequest("status must be one of: open, in_progress, done")
	}
	return s.repo.UpdateTicketStatus(ctx, ticketID, status)
}

func (s *Service) ListTicketComments(ctx context.Context, ticketID string) ([]domain.TicketComment, error) {
	if strings.TrimSpace(ticketID) == "" {
		return nil, domain.NewBadRequest("ticket id is required")
	}
	return s.repo.ListTicketComments(ctx, ticketID)
}

func (s *Service) AddTicketComment(ctx context.Context, ticketID, authorID, message string) error {
	if strings.TrimSpace(ticketID) == "" {
		return domain.NewBadRequest("ticket id is required")
	}
	if strings.TrimSpace(message) == "" {
		return domain.NewBadRequest("message is required")
	}
	return s.repo.AddTicketComment(ctx, ticketID, authorID, strings.TrimSpace(message))
}
