package repository

import (
	"context"

	"irteya/internal/domain"
	"irteya/internal/port"
	"irteya/internal/repository/postgres"

	"github.com/google/uuid"
)

// Repository implements port repositories using PostgreSQL.
type Repository struct {
	db *postgres.DB
}

// NewRepository creates a repository backed by the given DB.
func NewRepository(db *postgres.DB) *Repository {
	return &Repository{db: db}
}

// Ensure Repository implements port interfaces at compile time.
var (
	_ port.UserRepository    = (*Repository)(nil)
	_ port.ProductRepository = (*Repository)(nil)
	_ port.OrderRepository   = (*Repository)(nil)
)

// CreateUser implements port.UserRepository.
func (r *Repository) CreateUser(ctx context.Context, u *domain.User) error {
	return r.db.CreateUser(ctx, u)
}

// GetUserByID implements port.UserRepository.
func (r *Repository) GetUserByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	return r.db.GetUserByID(ctx, id)
}

// CreateProduct implements port.ProductRepository.
func (r *Repository) CreateProduct(ctx context.Context, p *domain.Product) error {
	return r.db.CreateProduct(ctx, p)
}

// GetProductByID implements port.ProductRepository.
func (r *Repository) GetProductByID(ctx context.Context, id uuid.UUID) (*domain.Product, error) {
	return r.db.GetProductByID(ctx, id)
}

// ListProducts implements port.ProductRepository.
func (r *Repository) ListProducts(ctx context.Context) ([]*domain.Product, error) {
	return r.db.ListProducts(ctx)
}

// UpdateProduct implements port.ProductRepository.
func (r *Repository) UpdateProduct(ctx context.Context, p *domain.Product) error {
	return r.db.UpdateProduct(ctx, p)
}

// UpdateQuantity implements port.ProductRepository.
func (r *Repository) UpdateQuantity(ctx context.Context, id uuid.UUID, delta int) error {
	return r.db.UpdateProductQuantity(ctx, id, delta)
}

// CreateOrder implements port.OrderRepository.
func (r *Repository) CreateOrder(ctx context.Context, order *domain.Order, items []domain.OrderItem) error {
	return r.db.CreateOrder(ctx, order, items)
}

// GetOrderByID implements port.OrderRepository.
func (r *Repository) GetOrderByID(ctx context.Context, id uuid.UUID) (*domain.Order, error) {
	return r.db.GetOrderByID(ctx, id)
}

// ListOrdersByUserID implements port.OrderRepository.
func (r *Repository) ListOrdersByUserID(ctx context.Context, userID uuid.UUID) ([]*domain.Order, error) {
	return r.db.ListOrdersByUserID(ctx, userID)
}
