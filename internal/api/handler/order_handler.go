package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"irteya/internal/api/dto"
	"irteya/internal/domain"
	"irteya/internal/service"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// OrderHandler handles HTTP for orders.
type OrderHandler struct {
	OrderService *service.OrderService
}

// PlaceOrder creates an order for the given user (API: POST /users/{user_id}/orders).
func (h *OrderHandler) PlaceOrder(w http.ResponseWriter, r *http.Request) {
	userIDStr := chi.URLParam(r, "user_id")
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid user id"})
		return
	}
	var req dto.CreateOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}
	if len(req.Items) == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "items is required and must not be empty"})
		return
	}
	for i := range req.Items {
		if req.Items[i].ProductID == uuid.Nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid or missing product_id in items (use \"product_id\" with a valid UUID for each item)"})
			return
		}
	}
	in := service.PlaceOrderInput{
		UserID: userID,
		Items:  make([]service.OrderItemInput, len(req.Items)),
	}
	for i := range req.Items {
		in.Items[i] = service.OrderItemInput{
			ProductID: req.Items[i].ProductID,
			Quantity:  req.Items[i].Quantity,
		}
	}
	order, err := h.OrderService.PlaceOrder(r.Context(), in)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrUserNotFound):
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "user not found"})
			return
		case errors.Is(err, domain.ErrNotFound):
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "product not found"})
			return
		case errors.Is(err, domain.ErrProductOutOfStock):
			writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
			return
		case errors.Is(err, domain.ErrInvalidQuantity):
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		default:
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to place order"})
			return
		}
	}
	writeJSON(w, http.StatusCreated, orderToResponse(order))
}

// GetOrder returns an order by ID (API: GET /orders/{id}).
func (h *OrderHandler) GetOrder(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid order id"})
		return
	}
	order, err := h.OrderService.GetOrder(r.Context(), id)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to get order"})
		return
	}
	if order == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "order not found"})
		return
	}
	writeJSON(w, http.StatusOK, orderToResponse(order))
}

// ListByUser returns all orders for a user (API: GET /users/{user_id}/orders).
func (h *OrderHandler) ListByUser(w http.ResponseWriter, r *http.Request) {
	userIDStr := chi.URLParam(r, "user_id")
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid user id"})
		return
	}
	orders, err := h.OrderService.ListOrdersByUser(r.Context(), userID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to list orders"})
		return
	}
	resp := make([]dto.OrderResponse, len(orders))
	for i, o := range orders {
		resp[i] = orderToResponse(o)
	}
	writeJSON(w, http.StatusOK, resp)
}

func orderToResponse(o *domain.Order) dto.OrderResponse {
	items := make([]dto.OrderItemResponse, len(o.Items))
	for i, it := range o.Items {
		items[i] = dto.OrderItemResponse{
			ID:                  it.ID,
			ProductID:           it.ProductID,
			Quantity:            it.Quantity,
			UnitPrice:           it.UnitPrice,
			ProductDescription:  it.ProductDescription,
			ProductTagsSnapshot: it.ProductTagsSnapshot,
		}
	}
	return dto.OrderResponse{
		ID:        o.ID,
		UserID:    o.UserID,
		CreatedAt: o.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		Items:     items,
	}
}
