package service

import (
	"context"
	"fmt"

	"irteya/internal/domain"
	"irteya/internal/port"

	"github.com/google/uuid"
)

// CreateProductInput is the service-layer input for creating a product.
type CreateProductInput struct {
	Description string
	Tags        []string
	Quantity    int
	Price       int64
}

// UpdateProductInput is the service-layer input for PATCH (optional fields).
type UpdateProductInput struct {
	Description *string
	Tags        *[]string
	Quantity    *int
	Price       *int64
}

// ProductService holds business logic for products.
type ProductService struct {
	ProductRepo port.ProductRepository
}

// CreateProduct creates a new product (for seeding/admin).
func (s *ProductService) CreateProduct(ctx context.Context, in CreateProductInput) (*domain.Product, error) {
	p := &domain.Product{
		ID:          uuid.Must(uuid.NewV7()),
		Description: in.Description,
		Tags:        append([]string(nil), in.Tags...),
		Quantity:    in.Quantity,
		Price:       in.Price,
	}
	if err := s.ProductRepo.CreateProduct(ctx, p); err != nil {
		return nil, fmt.Errorf("create product: %w", err)
	}
	return p, nil
}

// GetProduct returns a product by ID.
func (s *ProductService) GetProduct(ctx context.Context, id uuid.UUID) (*domain.Product, error) {
	p, err := s.ProductRepo.GetProductByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get product: %w", err)
	}
	return p, nil
}

// ListProducts returns all products.
func (s *ProductService) ListProducts(ctx context.Context) ([]*domain.Product, error) {
	list, err := s.ProductRepo.ListProducts(ctx)
	if err != nil {
		return nil, fmt.Errorf("list products: %w", err)
	}
	return list, nil
}

// UpdateProduct updates a product by ID; only non-nil fields in in are applied.
func (s *ProductService) UpdateProduct(ctx context.Context, id uuid.UUID, in UpdateProductInput) (*domain.Product, error) {
	p, err := s.ProductRepo.GetProductByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get product: %w", err)
	}
	if p == nil {
		return nil, nil
	}
	if in.Description != nil {
		p.Description = *in.Description
	}
	if in.Tags != nil {
		p.Tags = append([]string(nil), *in.Tags...)
	}
	if in.Quantity != nil {
		p.Quantity = *in.Quantity
	}
	if in.Price != nil {
		p.Price = *in.Price
	}
	if err := s.ProductRepo.UpdateProduct(ctx, p); err != nil {
		return nil, fmt.Errorf("update product: %w", err)
	}
	return p, nil
}
