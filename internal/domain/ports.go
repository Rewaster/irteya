package domain

import (
	"context"

	"github.com/google/uuid"
)

// UserRepository defines the port (interface) for user persistence. Adapters implement this.
type UserRepository interface {
	CreateUser(ctx context.Context, u *User) error
	GetUserByID(ctx context.Context, id uuid.UUID) (*User, error)
}

// ProductRepository defines the port for product persistence. Adapters implement this.
type ProductRepository interface {
	CreateProduct(ctx context.Context, p *Product) error
	GetProductByID(ctx context.Context, id uuid.UUID) (*Product, error)
	ListProducts(ctx context.Context) ([]*Product, error)
	UpdateProduct(ctx context.Context, p *Product) error
	UpdateQuantity(ctx context.Context, id uuid.UUID, delta int) error
}

// OrderRepository defines the port for order persistence. Adapters implement this.
type OrderRepository interface {
	CreateOrder(ctx context.Context, order *Order, items []OrderItem) error
	GetOrderByID(ctx context.Context, id uuid.UUID) (*Order, error)
	ListOrdersByUserID(ctx context.Context, userID uuid.UUID) ([]*Order, error)
}
