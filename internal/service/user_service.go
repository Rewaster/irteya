package service

import (
	"context"
	"fmt"

	"irteya/internal/domain"
	"irteya/internal/port"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

const (
	MinAge         = 18
	MinPasswordLen = 8
	bcryptCost     = 10
)

// UserService holds business logic for users.
type UserService struct {
	UserRepo port.UserRepository
}

// RegisterInput is the service-layer input for registration (maps from API DTO).
type RegisterInput struct {
	Firstname string
	Lastname  string
	Age       int
	IsMarried bool
	Password  string
}

// Register creates a user after validating age and password. Returns domain user or domain error.
func (s *UserService) Register(ctx context.Context, in RegisterInput) (*domain.User, error) {
	if in.Age < MinAge {
		return nil, domain.ErrUserTooYoung
	}
	if len(in.Password) < MinPasswordLen {
		return nil, domain.ErrPasswordTooShort
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcryptCost)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}
	u := &domain.User{
		ID:           uuid.Must(uuid.NewV7()),
		Firstname:    in.Firstname,
		Lastname:     in.Lastname,
		Age:          in.Age,
		IsMarried:    in.IsMarried,
		PasswordHash: string(hash),
	}
	if err := s.UserRepo.CreateUser(ctx, u); err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}
	return u, nil
}

// GetUser returns a user by ID. Returns nil, nil if not found.
func (s *UserService) GetUser(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	u, err := s.UserRepo.GetUserByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get user: %w", err)
	}
	return u, nil
}
