package domain

import "github.com/google/uuid"

// Product is the core domain entity for a product.
type Product struct {
	ID          uuid.UUID
	Description string
	Tags        []string
	Quantity    int
	Price       int64 // price in smallest currency unit (e.g. cents) for history accuracy
}

// InStock returns true if quantity > 0.
func (p *Product) InStock() bool {
	if p == nil {
		return false
	}
	return p.Quantity > 0
}
