package service

import (
	"context"
	"errors"
	"testing"

	"irteya/internal/domain"
	"irteya/internal/service/mocks"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestOrderService_PlaceOrder_ReturnsErrProductOutOfStock_WhenProductHasZeroQuantity(t *testing.T) {
	// Arrange
	productID := uuid.Must(uuid.NewV7())
	userID := uuid.Must(uuid.NewV7())
	user := &domain.User{ID: userID}
	product := &domain.Product{ID: productID, Description: "x", Quantity: 0, Price: 100}

	userRepo := mocks.NewMockUserRepository(t)
	userRepo.On("GetUserByID", context.Background(), userID).Return(user, nil)

	productRepo := mocks.NewMockProductRepository(t)
	productRepo.On("GetProductByID", context.Background(), productID).Return(product, nil)

	orderRepo := mocks.NewMockOrderRepository(t)

	sut := &OrderService{OrderRepo: orderRepo, ProductRepo: productRepo, UserRepo: userRepo}
	ctx := context.Background()

	// Act
	_, err := sut.PlaceOrder(ctx, PlaceOrderInput{
		UserID: userID,
		Items:  []OrderItemInput{{ProductID: productID, Quantity: 1}},
	})

	// Assert
	require.True(t, errors.Is(err, domain.ErrProductOutOfStock), "expected ErrProductOutOfStock, got %v", err)
	userRepo.AssertExpectations(t)
	productRepo.AssertExpectations(t)
}

func TestOrderService_PlaceOrder_ReturnsErrInvalidQuantity_WhenQuantityIsZero(t *testing.T) {
	// Arrange: PlaceOrder returns ErrInvalidQuantity before calling any repo
	productID := uuid.Must(uuid.NewV7())
	userID := uuid.Must(uuid.NewV7())

	userRepo := mocks.NewMockUserRepository(t)
	productRepo := mocks.NewMockProductRepository(t)
	orderRepo := mocks.NewMockOrderRepository(t)

	sut := &OrderService{OrderRepo: orderRepo, ProductRepo: productRepo, UserRepo: userRepo}
	ctx := context.Background()

	// Act
	_, err := sut.PlaceOrder(ctx, PlaceOrderInput{
		UserID: userID,
		Items:  []OrderItemInput{{ProductID: productID, Quantity: 0}},
	})

	// Assert
	require.True(t, errors.Is(err, domain.ErrInvalidQuantity), "expected ErrInvalidQuantity, got %v", err)
}

func TestOrderService_PlaceOrder_ReturnsErrUserNotFound_WhenUserDoesNotExist(t *testing.T) {
	// Arrange
	productID := uuid.Must(uuid.NewV7())
	userID := uuid.Must(uuid.NewV7())

	userRepo := mocks.NewMockUserRepository(t)
	userRepo.On("GetUserByID", context.Background(), userID).Return(nil, nil)

	productRepo := mocks.NewMockProductRepository(t)
	orderRepo := mocks.NewMockOrderRepository(t)

	sut := &OrderService{OrderRepo: orderRepo, ProductRepo: productRepo, UserRepo: userRepo}
	ctx := context.Background()

	// Act
	_, err := sut.PlaceOrder(ctx, PlaceOrderInput{
		UserID: userID,
		Items:  []OrderItemInput{{ProductID: productID, Quantity: 1}},
	})

	// Assert
	require.True(t, errors.Is(err, domain.ErrUserNotFound), "expected ErrUserNotFound, got %v", err)
	userRepo.AssertExpectations(t)
}

func TestOrderService_PlaceOrder_ReturnsOrderWithItems_WhenInputIsValid(t *testing.T) {
	// Arrange
	productID := uuid.Must(uuid.NewV7())
	userID := uuid.Must(uuid.NewV7())
	user := &domain.User{ID: userID}
	product := &domain.Product{
		ID: productID, Description: "Widget", Tags: []string{"a", "b"},
		Quantity: 10, Price: 999,
	}

	userRepo := mocks.NewMockUserRepository(t)
	userRepo.On("GetUserByID", context.Background(), userID).Return(user, nil)

	productRepo := mocks.NewMockProductRepository(t)
	productRepo.On("GetProductByID", context.Background(), productID).Return(product, nil)

	orderID := uuid.Must(uuid.NewV7())
	orderRepo := mocks.NewMockOrderRepository(t)
	orderRepo.On("CreateOrder", mock.Anything, mock.Anything, mock.Anything).Return(nil)
	orderRepo.On("GetOrderByID", mock.Anything, mock.Anything).Return(&domain.Order{
		ID: orderID, UserID: userID,
		Items: []domain.OrderItem{
			{OrderID: orderID, ProductID: productID, Quantity: 2, UnitPrice: 999, ProductDescription: "Widget", ProductTagsSnapshot: []string{"a", "b"}},
		},
	}, nil)

	productRepo.On("UpdateQuantity", context.Background(), productID, -2).Return(nil)

	sut := &OrderService{OrderRepo: orderRepo, ProductRepo: productRepo, UserRepo: userRepo}
	ctx := context.Background()

	// Act
	order, err := sut.PlaceOrder(ctx, PlaceOrderInput{
		UserID: userID,
		Items:  []OrderItemInput{{ProductID: productID, Quantity: 2}},
	})

	// Assert
	require.NoError(t, err)
	require.NotNil(t, order)
	require.Equal(t, userID, order.UserID)
	require.Len(t, order.Items, 1)
	require.Equal(t, 2, order.Items[0].Quantity)
	require.Equal(t, int64(999), order.Items[0].UnitPrice)
	require.Equal(t, "Widget", order.Items[0].ProductDescription)
	orderRepo.AssertExpectations(t)
	productRepo.AssertExpectations(t)
	userRepo.AssertExpectations(t)
}
