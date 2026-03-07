package auth

import (
	"context"

	"finops-portal/api/internal/domain"

	"golang.org/x/crypto/bcrypt"
)

type userRepository interface {
	FindUserByEmail(ctx context.Context, email string) (domain.User, string, error)
}

type tokenManager interface {
	IssueToken(user domain.User) (string, error)
}

type Service struct {
	users  userRepository
	tokens tokenManager
}

func NewService(users userRepository, tokens tokenManager) *Service {
	return &Service{users: users, tokens: tokens}
}

func (s *Service) Login(ctx context.Context, email, password string) (domain.LoginResponse, error) {
	user, passwordHash, err := s.users.FindUserByEmail(ctx, email)
	if err != nil {
		return domain.LoginResponse{}, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(password)); err != nil {
		return domain.LoginResponse{}, domain.ErrInvalidCredentials
	}

	token, err := s.tokens.IssueToken(user)
	if err != nil {
		return domain.LoginResponse{}, err
	}

	return domain.LoginResponse{AccessToken: token, User: user}, nil
}
