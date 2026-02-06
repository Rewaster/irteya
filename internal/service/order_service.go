package service

import (
	"context"
	"fmt"
	"time"

	"irteya/internal/domain"

	"github.com/google/uuid"
)

// OrderService holds business logic for orders.
type OrderService struct {
	OrderRepo   domain.OrderRepository
	ProductRepo domain.ProductRepository
	UserRepo    domain.UserRepository
}

// OrderItemInput is a single product+quantity for placing an order.
type OrderItemInput struct {
	ProductID uuid.UUID
	Quantity  int
}

// PlaceOrderInput is the service-layer input for placing an order (one or more items).
type PlaceOrderInput struct {
	UserID uuid.UUID
	Items  []OrderItemInput
}

// PlaceOrder creates an order with one or more line items. Validates user exists, stock, and preserves product history in order_items.
func (s *OrderService) PlaceOrder(ctx context.Context, in PlaceOrderInput) (*domain.Order, error) {
	if len(in.Items) == 0 {
		return nil, domain.ErrInvalidQuantity
	}
	items := in.Items
	for i := range items {
		if items[i].Quantity <= 0 {
			return nil, domain.ErrInvalidQuantity
		}
	}
	user, err := s.UserRepo.GetUserByID(ctx, in.UserID)
	if err != nil {
		return nil, fmt.Errorf("get user: %w", err)
	}
	if user == nil {
		return nil, domain.ErrUserNotFound
	}
	orderItems := make([]domain.OrderItem, 0, len(items))
	for i := range items {
		product, err := s.ProductRepo.GetProductByID(ctx, items[i].ProductID)
		if err != nil {
			return nil, fmt.Errorf("get product: %w", err)
		}
		if product == nil {
			return nil, domain.ErrNotFound
		}
		if !product.InStock() {
			return nil, domain.ErrProductOutOfStock
		}
		if items[i].Quantity > product.Quantity {
			return nil, domain.ErrProductOutOfStock
		}
		orderItems = append(orderItems, domain.OrderItem{
			ID:                  uuid.Must(uuid.NewV7()),
			OrderID:             uuid.Nil,
			ProductID:           product.ID,
			Quantity:            items[i].Quantity,
			UnitPrice:           product.Price,
			ProductDescription:  product.Description,
			ProductTagsSnapshot: append([]string(nil), product.Tags...),
		})
	}
	order := &domain.Order{
		ID:        uuid.Must(uuid.NewV7()),
		UserID:    in.UserID,
		CreatedAt: time.Now().UTC(),
		Items:     orderItems,
	}
	for i := range order.Items {
		order.Items[i].OrderID = order.ID
	}
	if err := s.OrderRepo.CreateOrder(ctx, order, order.Items); err != nil {
		return nil, fmt.Errorf("create order: %w", err)
	}
	for i := range items {
		if err := s.ProductRepo.UpdateQuantity(ctx, items[i].ProductID, -items[i].Quantity); err != nil {
			return nil, fmt.Errorf("update product quantity: %w", err)
		}
	}
	order, _ = s.OrderRepo.GetOrderByID(ctx, order.ID)
	return order, nil
}

// GetOrder returns an order by ID.
func (s *OrderService) GetOrder(ctx context.Context, id uuid.UUID) (*domain.Order, error) {
	order, err := s.OrderRepo.GetOrderByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get order: %w", err)
	}
	return order, nil
}

// ListOrdersByUser returns all orders for a user.
func (s *OrderService) ListOrdersByUser(ctx context.Context, userID uuid.UUID) ([]*domain.Order, error) {
	orders, err := s.OrderRepo.ListOrdersByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list orders by user: %w", err)
	}
	return orders, nil
}
