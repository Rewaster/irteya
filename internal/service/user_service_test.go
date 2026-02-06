package service

import (
	"context"
	"errors"
	"testing"

	"irteya/internal/domain"
	"irteya/internal/service/mocks"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestUserService_Register_ReturnsErrUserTooYoung_WhenAgeBelowMinimum(t *testing.T) {
	// Arrange
	userRepo := mocks.NewMockUserRepository(t)
	sut := &UserService{UserRepo: userRepo}
	ctx := context.Background()

	// Act
	_, err := sut.Register(ctx, RegisterInput{
		Firstname: "Jane",
		Lastname:  "Doe",
		Age:       17,
		IsMarried: false,
		Password:  "password123",
	})

	// Assert
	require.True(t, errors.Is(err, domain.ErrUserTooYoung), "expected ErrUserTooYoung, got %v", err)
}

func TestUserService_Register_ReturnsErrPasswordTooShort_WhenPasswordTooShort(t *testing.T) {
	// Arrange
	userRepo := mocks.NewMockUserRepository(t)
	sut := &UserService{UserRepo: userRepo}
	ctx := context.Background()

	// Act
	_, err := sut.Register(ctx, RegisterInput{
		Firstname: "Jane",
		Lastname:  "Doe",
		Age:       18,
		IsMarried: false,
		Password:  "short",
	})

	// Assert
	require.True(t, errors.Is(err, domain.ErrPasswordTooShort), "expected ErrPasswordTooShort, got %v", err)
}

func TestUserService_Register_ReturnsUserAndPersists_WhenInputValid(t *testing.T) {
	// Arrange
	userRepo := mocks.NewMockUserRepository(t)
	userRepo.On("CreateUser", context.Background(), mock.MatchedBy(func(u *domain.User) bool {
		return u.Firstname == "Jane" && u.Lastname == "Doe" && u.Age == 18 && u.PasswordHash != "" && u.PasswordHash != "password123" && u.ID != uuid.Nil
	})).Return(nil)

	sut := &UserService{UserRepo: userRepo}
	ctx := context.Background()

	// Act
	u, err := sut.Register(ctx, RegisterInput{
		Firstname: "Jane",
		Lastname:  "Doe",
		Age:       18,
		IsMarried: false,
		Password:  "password123",
	})

	// Assert
	require.NoError(t, err)
	require.NotNil(t, u)
	require.Equal(t, "Jane", u.Firstname)
	require.Equal(t, "Doe", u.Lastname)
	require.Equal(t, 18, u.Age)
	require.NotEmpty(t, u.PasswordHash)
	require.NotEqual(t, "password123", u.PasswordHash)
	require.NotEqual(t, uuid.Nil, u.ID)
	userRepo.AssertExpectations(t)
}
