package postgres

import (
	"context"
	"errors"
	"fmt"

	"irteya/internal/domain"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

func domainProductFromModel(m *ProductModel) *domain.Product {
	if m == nil {
		return nil
	}
	tags := make([]string, len(m.Tags))
	copy(tags, m.Tags)
	return &domain.Product{
		ID:          m.ID,
		Description: m.Description,
		Tags:        tags,
		Quantity:    m.Quantity,
		Price:       m.Price,
	}
}

func modelProductFromDomain(p *domain.Product) *ProductModel {
	if p == nil {
		return nil
	}
	return &ProductModel{
		ID:          p.ID,
		Description: p.Description,
		Tags:        p.Tags,
		Quantity:    p.Quantity,
		Price:       p.Price,
	}
}

// CreateProduct inserts a new product.
func (db *DB) CreateProduct(ctx context.Context, p *domain.Product) error {
	m := modelProductFromDomain(p)
	if err := db.Gorm.WithContext(ctx).Create(m).Error; err != nil {
		return fmt.Errorf("create product: %w", err)
	}
	return nil
}

// GetProductByID returns a product by ID, or nil if not found.
func (db *DB) GetProductByID(ctx context.Context, id uuid.UUID) (*domain.Product, error) {
	var m ProductModel
	err := db.Gorm.WithContext(ctx).Where("id = ?", id).First(&m).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, fmt.Errorf("get product by id: %w", err)
	}
	return domainProductFromModel(&m), nil
}

// ListProducts returns all products.
func (db *DB) ListProducts(ctx context.Context) ([]*domain.Product, error) {
	var models []ProductModel
	if err := db.Gorm.WithContext(ctx).Order("id").Find(&models).Error; err != nil {
		return nil, fmt.Errorf("list products: %w", err)
	}
	list := make([]*domain.Product, len(models))
	for i := range models {
		list[i] = domainProductFromModel(&models[i])
	}
	return list, nil
}

// UpdateProduct updates description, tags, quantity, and price for a product by ID.
func (db *DB) UpdateProduct(ctx context.Context, p *domain.Product) error {
	m := modelProductFromDomain(p)
	res := db.Gorm.WithContext(ctx).Model(m).Where("id = ?", p.ID).
		Updates(map[string]interface{}{
			"description": m.Description,
			"tags":        m.Tags,
			"quantity":    m.Quantity,
			"price":       m.Price,
		})
	if res.Error != nil {
		return fmt.Errorf("update product: %w", res.Error)
	}
	return nil
}

// UpdateProductQuantity adjusts quantity by delta.
func (db *DB) UpdateProductQuantity(ctx context.Context, id uuid.UUID, delta int) error {
	res := db.Gorm.WithContext(ctx).Model(&ProductModel{}).Where("id = ?", id).
		Update("quantity", gorm.Expr("quantity + ?", delta))
	if res.Error != nil {
		return fmt.Errorf("update product quantity: %w", res.Error)
	}
	return nil
}
