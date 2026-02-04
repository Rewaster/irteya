package service

import (
	"context"
	"testing"

	"irteya/internal/domain"
	"irteya/internal/port"

	"github.com/google/uuid"
)

type mockUserRepo struct {
	createErr error
	user      *domain.User
}

func (m *mockUserRepo) CreateUser(_ context.Context, u *domain.User) error {
	if m.createErr != nil {
		return m.createErr
	}
	m.user = u
	return nil
}

func (m *mockUserRepo) GetUserByID(_ context.Context, id uuid.UUID) (*domain.User, error) {
	if m.user != nil && m.user.ID == id {
		return m.user, nil
	}
	return nil, nil
}

var _ port.UserRepository = (*mockUserRepo)(nil)

func TestUserService_Register_ValidatesAge(t *testing.T) {
	svc := &UserService{UserRepo: &mockUserRepo{}}
	ctx := context.Background()

	_, err := svc.Register(ctx, RegisterInput{
		Firstname: "Jane",
		Lastname:  "Doe",
		Age:       17,
		IsMarried: false,
		Password:  "password123",
	})
	if err != domain.ErrUserTooYoung {
		t.Fatalf("expected ErrUserTooYoung, got %v", err)
	}
}

func TestUserService_Register_ValidatesPassword(t *testing.T) {
	svc := &UserService{UserRepo: &mockUserRepo{}}
	ctx := context.Background()

	_, err := svc.Register(ctx, RegisterInput{
		Firstname: "Jane",
		Lastname:  "Doe",
		Age:       18,
		IsMarried: false,
		Password:  "short",
	})
	if err != domain.ErrPasswordTooShort {
		t.Fatalf("expected ErrPasswordTooShort, got %v", err)
	}
}

func TestUserService_Register_Success(t *testing.T) {
	repo := &mockUserRepo{}
	svc := &UserService{UserRepo: repo}
	ctx := context.Background()

	u, err := svc.Register(ctx, RegisterInput{
		Firstname: "Jane",
		Lastname:  "Doe",
		Age:       18,
		IsMarried: false,
		Password:  "password123",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if u == nil {
		t.Fatal("expected user")
	}
	if u.Firstname != "Jane" || u.Lastname != "Doe" || u.Age != 18 {
		t.Errorf("user fields wrong: %+v", u)
	}
	if u.PasswordHash == "" || u.PasswordHash == "password123" {
		t.Error("password must be hashed")
	}
	if u.ID == uuid.Nil {
		t.Error("ID must be set")
	}
	if repo.user != u {
		t.Error("repository should have received the same user")
	}
}
