package postgres

import (
	"context"
	"errors"
	"fmt"

	"irteya/internal/domain"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

func domainUserFromModel(m *UserModel) *domain.User {
	if m == nil {
		return nil
	}
	return &domain.User{
		ID:           m.ID,
		Firstname:    m.Firstname,
		Lastname:     m.Lastname,
		Age:          m.Age,
		IsMarried:    m.IsMarried,
		PasswordHash: m.PasswordHash,
	}
}

func modelUserFromDomain(u *domain.User) *UserModel {
	if u == nil {
		return nil
	}
	return &UserModel{
		ID:           u.ID,
		Firstname:    u.Firstname,
		Lastname:     u.Lastname,
		Age:          u.Age,
		IsMarried:    u.IsMarried,
		PasswordHash: u.PasswordHash,
	}
}

// CreateUser stores a new user.
func (db *DB) CreateUser(ctx context.Context, u *domain.User) error {
	m := modelUserFromDomain(u)
	if err := db.Gorm.WithContext(ctx).Create(m).Error; err != nil {
		return fmt.Errorf("create user: %w", err)
	}
	return nil
}

// GetUserByID returns a user by ID, or nil if not found.
func (db *DB) GetUserByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	var m UserModel
	err := db.Gorm.WithContext(ctx).Where("id = ?", id).First(&m).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, fmt.Errorf("get user by id: %w", err)
	}
	return domainUserFromModel(&m), nil
}
