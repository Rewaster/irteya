package dto

import "github.com/google/uuid"

// --- User API DTOs ---

// RegisterUserRequest is the API request for user registration.
type RegisterUserRequest struct {
	Firstname string `json:"firstname"`
	Lastname  string `json:"lastname"`
	Age       int    `json:"age"`
	IsMarried bool   `json:"is_married"`
	Password  string `json:"password"`
}

// UserResponse is the API response for a user (no password).
type UserResponse struct {
	ID        uuid.UUID `json:"id"`
	Firstname string    `json:"firstname"`
	Lastname  string    `json:"lastname"`
	Fullname  string    `json:"fullname"`
	Age       int       `json:"age"`
	IsMarried bool      `json:"is_married"`
}

// --- Product API DTOs ---

// ProductResponse is the API response for a product.
type ProductResponse struct {
	ID          uuid.UUID `json:"id"`
	Description string    `json:"description"`
	Tags        []string  `json:"tags"`
	Quantity    int       `json:"quantity"`
	Price       int64     `json:"price"`
}

// CreateProductRequest is the API request for creating a product (optional, for seeding).
type CreateProductRequest struct {
	Description string   `json:"description"`
	Tags        []string `json:"tags"`
	Quantity    int      `json:"quantity"`
	Price       int64    `json:"price"`
}

// UpdateProductRequest is the API request for PATCH product (all fields optional).
type UpdateProductRequest struct {
	Description *string   `json:"description,omitempty"`
	Tags        *[]string `json:"tags,omitempty"`
	Quantity    *int      `json:"quantity,omitempty"`
	Price       *int64    `json:"price,omitempty"`
}

// --- Order API DTOs ---

// OrderItemRequest is a single line item when placing an order.
type OrderItemRequest struct {
	ProductID uuid.UUID `json:"product_id"`
	Quantity  int       `json:"quantity"`
}

// CreateOrderRequest is the API request for placing an order (one or more items).
type CreateOrderRequest struct {
	Items []OrderItemRequest `json:"items"`
}

// OrderItemResponse is a line item in an order response (historical snapshot).
type OrderItemResponse struct {
	ID                  uuid.UUID `json:"id"`
	ProductID           uuid.UUID `json:"product_id"`
	Quantity            int       `json:"quantity"`
	UnitPrice           int64     `json:"unit_price"`
	ProductDescription  string    `json:"product_description"`
	ProductTagsSnapshot []string  `json:"product_tags_snapshot"`
}

// OrderResponse is the API response for an order.
type OrderResponse struct {
	ID        uuid.UUID           `json:"id"`
	UserID    uuid.UUID           `json:"user_id"`
	CreatedAt string              `json:"created_at"` // ISO8601
	Items     []OrderItemResponse `json:"items"`
}
