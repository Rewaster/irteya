package postgres

import (
	"context"
	"errors"
	"fmt"

	"irteya/internal/domain"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

func domainOrderItemFromModel(m *OrderItemModel) domain.OrderItem {
	return domain.OrderItem{
		ID:                  m.ID,
		OrderID:             m.OrderID,
		ProductID:           m.ProductID,
		Quantity:            m.Quantity,
		UnitPrice:           m.UnitPrice,
		ProductDescription:  m.ProductDescriptionSnapshot,
		ProductTagsSnapshot: append([]string(nil), m.ProductTagsSnapshot...),
	}
}

// CreateOrder inserts an order and its items in a transaction.
func (db *DB) CreateOrder(ctx context.Context, order *domain.Order, items []domain.OrderItem) error {
	err := db.Gorm.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		ord := &OrderModel{
			ID:        order.ID,
			UserID:    order.UserID,
			CreatedAt: order.CreatedAt,
		}
		if err := tx.Create(ord).Error; err != nil {
			return fmt.Errorf("insert order: %w", err)
		}
		for i := range items {
			it := &items[i]
			item := &OrderItemModel{
				ID:                         it.ID,
				OrderID:                    it.OrderID,
				ProductID:                  it.ProductID,
				Quantity:                   it.Quantity,
				UnitPrice:                  it.UnitPrice,
				ProductDescriptionSnapshot: it.ProductDescription,
				ProductTagsSnapshot:        it.ProductTagsSnapshot,
			}
			if err := tx.Create(item).Error; err != nil {
				return fmt.Errorf("insert order item: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("create order: %w", err)
	}
	return nil
}

// GetOrderByID returns an order with its items, or nil if not found.
func (db *DB) GetOrderByID(ctx context.Context, id uuid.UUID) (*domain.Order, error) {
	var ord OrderModel
	err := db.Gorm.WithContext(ctx).Where("id = ?", id).First(&ord).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, fmt.Errorf("get order by id: %w", err)
	}
	o := &domain.Order{
		ID:        ord.ID,
		UserID:    ord.UserID,
		CreatedAt: ord.CreatedAt,
	}
	var itemModels []OrderItemModel
	if err := db.Gorm.WithContext(ctx).Where("order_id = ?", id).Order("id").Find(&itemModels).Error; err != nil {
		return nil, fmt.Errorf("get order items: %w", err)
	}
	for i := range itemModels {
		o.Items = append(o.Items, domainOrderItemFromModel(&itemModels[i]))
	}
	return o, nil
}

// ListOrdersByUserID returns all orders for a user (with items).
func (db *DB) ListOrdersByUserID(ctx context.Context, userID uuid.UUID) ([]*domain.Order, error) {
	var ordModels []OrderModel
	if err := db.Gorm.WithContext(ctx).Where("user_id = ?", userID).Order("created_at DESC").Find(&ordModels).Error; err != nil {
		return nil, fmt.Errorf("list orders by user: %w", err)
	}
	orders := make([]*domain.Order, 0, len(ordModels))
	for i := range ordModels {
		ord := &ordModels[i]
		o := &domain.Order{
			ID:        ord.ID,
			UserID:    ord.UserID,
			CreatedAt: ord.CreatedAt,
		}
		var itemModels []OrderItemModel
		if err := db.Gorm.WithContext(ctx).Where("order_id = ?", ord.ID).Order("id").Find(&itemModels).Error; err != nil {
			return nil, fmt.Errorf("list order items: %w", err)
		}
		for j := range itemModels {
			o.Items = append(o.Items, domainOrderItemFromModel(&itemModels[j]))
		}
		orders = append(orders, o)
	}
	return orders, nil
}
