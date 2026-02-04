package service

import (
	"context"
	"testing"

	"irteya/internal/domain"
	"irteya/internal/port"

	"github.com/google/uuid"
)

type mockOrderRepo struct {
	createErr error
	order     *domain.Order
	byUser    []*domain.Order
}

func (m *mockOrderRepo) CreateOrder(_ context.Context, order *domain.Order, items []domain.OrderItem) error {
	if m.createErr != nil {
		return m.createErr
	}
	m.order = order
	return nil
}

func (m *mockOrderRepo) GetOrderByID(_ context.Context, id uuid.UUID) (*domain.Order, error) {
	if m.order != nil && m.order.ID == id {
		return m.order, nil
	}
	return nil, nil
}

func (m *mockOrderRepo) ListOrdersByUserID(_ context.Context, userID uuid.UUID) ([]*domain.Order, error) {
	return m.byUser, nil
}

type mockProductRepo struct {
	product *domain.Product
	listErr error
}

func (m *mockProductRepo) CreateProduct(_ context.Context, p *domain.Product) error { return nil }
func (m *mockProductRepo) GetProductByID(_ context.Context, id uuid.UUID) (*domain.Product, error) {
	if m.product != nil && m.product.ID == id {
		return m.product, nil
	}
	return nil, nil
}
func (m *mockProductRepo) ListProducts(_ context.Context) ([]*domain.Product, error) {
	if m.listErr != nil {
		return nil, m.listErr
	}
	if m.product != nil {
		return []*domain.Product{m.product}, nil
	}
	return nil, nil
}
func (m *mockProductRepo) UpdateProduct(_ context.Context, p *domain.Product) error { return nil }
func (m *mockProductRepo) UpdateQuantity(_ context.Context, id uuid.UUID, delta int) error {
	return nil
}

var _ port.OrderRepository = (*mockOrderRepo)(nil)
var _ port.ProductRepository = (*mockProductRepo)(nil)

func TestOrderService_PlaceOrder_OutOfStock(t *testing.T) {
	productID := uuid.Must(uuid.NewV7())
	productRepo := &mockProductRepo{
		product: &domain.Product{ID: productID, Description: "x", Quantity: 0, Price: 100},
	}
	orderRepo := &mockOrderRepo{}
	svc := &OrderService{OrderRepo: orderRepo, ProductRepo: productRepo}
	ctx := context.Background()

	_, err := svc.PlaceOrder(ctx, PlaceOrderInput{
		UserID: uuid.Must(uuid.NewV7()),
		Items:  []OrderItemInput{{ProductID: productID, Quantity: 1}},
	})
	if err != domain.ErrProductOutOfStock {
		t.Fatalf("expected ErrProductOutOfStock, got %v", err)
	}
}

func TestOrderService_PlaceOrder_InvalidQuantity(t *testing.T) {
	productID := uuid.Must(uuid.NewV7())
	productRepo := &mockProductRepo{
		product: &domain.Product{ID: productID, Description: "x", Quantity: 10, Price: 100},
	}
	svc := &OrderService{OrderRepo: &mockOrderRepo{}, ProductRepo: productRepo}
	ctx := context.Background()

	_, err := svc.PlaceOrder(ctx, PlaceOrderInput{
		UserID: uuid.Must(uuid.NewV7()),
		Items:  []OrderItemInput{{ProductID: productID, Quantity: 0}},
	})
	if err != domain.ErrInvalidQuantity {
		t.Fatalf("expected ErrInvalidQuantity, got %v", err)
	}
}

func TestOrderService_PlaceOrder_Success(t *testing.T) {
	productID := uuid.Must(uuid.NewV7())
	userID := uuid.Must(uuid.NewV7())
	product := &domain.Product{
		ID: productID, Description: "Widget", Tags: []string{"a", "b"},
		Quantity: 10, Price: 999,
	}
	productRepo := &mockProductRepo{product: product}
	orderRepo := &mockOrderRepo{}
	svc := &OrderService{OrderRepo: orderRepo, ProductRepo: productRepo}
	ctx := context.Background()

	order, err := svc.PlaceOrder(ctx, PlaceOrderInput{
		UserID: userID,
		Items:  []OrderItemInput{{ProductID: productID, Quantity: 2}},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if order == nil {
		t.Fatal("expected order")
	}
	if order.UserID != userID {
		t.Errorf("order user_id: got %v", order.UserID)
	}
	if len(order.Items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(order.Items))
	}
	item := order.Items[0]
	if item.Quantity != 2 || item.UnitPrice != 999 || item.ProductDescription != "Widget" {
		t.Errorf("item snapshot wrong: %+v", item)
	}
}
