package domain

import (
	"time"

	"github.com/google/uuid"
)

// Order is the core domain entity for an order.
type Order struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	CreatedAt time.Time
	Items     []OrderItem
}

// OrderItem represents a line item in an order, with historical snapshot of product data.
type OrderItem struct {
	ID                  uuid.UUID
	OrderID             uuid.UUID
	ProductID           uuid.UUID
	Quantity            int
	UnitPrice           int64    // snapshot at order time
	ProductDescription  string   // snapshot at order time
	ProductTagsSnapshot []string // snapshot at order time
}
