package handler

import (
	"encoding/json"
	"net/http"

	"irteya/internal/api/dto"
	"irteya/internal/domain"
	"irteya/internal/service"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// ProductHandler handles HTTP for products.
type ProductHandler struct {
	ProductService *service.ProductService
}

// Create creates a product (API: POST /products).
func (h *ProductHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}
	in := service.CreateProductInput{
		Description: req.Description,
		Tags:        req.Tags,
		Quantity:    req.Quantity,
		Price:       req.Price,
	}
	p, err := h.ProductService.CreateProduct(r.Context(), in)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to create product"})
		return
	}
	writeJSON(w, http.StatusCreated, productToResponse(p))
}

// List returns all products (API: GET /products).
func (h *ProductHandler) List(w http.ResponseWriter, r *http.Request) {
	list, err := h.ProductService.ListProducts(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to list products"})
		return
	}
	resp := make([]dto.ProductResponse, len(list))
	for i, p := range list {
		resp[i] = productToResponse(p)
	}
	writeJSON(w, http.StatusOK, resp)
}

// Get returns a product by ID (API: GET /products/{id}).
func (h *ProductHandler) Get(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid product id"})
		return
	}
	p, err := h.ProductService.GetProduct(r.Context(), id)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to get product"})
		return
	}
	if p == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "product not found"})
		return
	}
	writeJSON(w, http.StatusOK, productToResponse(p))
}

// Update updates a product by ID (API: PATCH /products/{id}); only provided fields are updated.
func (h *ProductHandler) Update(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid product id"})
		return
	}
	var req dto.UpdateProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}
	in := service.UpdateProductInput{
		Description: req.Description,
		Tags:        req.Tags,
		Quantity:    req.Quantity,
		Price:       req.Price,
	}
	p, err := h.ProductService.UpdateProduct(r.Context(), id, in)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to update product"})
		return
	}
	if p == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "product not found"})
		return
	}
	writeJSON(w, http.StatusOK, productToResponse(p))
}

func productToResponse(p *domain.Product) dto.ProductResponse {
	return dto.ProductResponse{
		ID:          p.ID,
		Description: p.Description,
		Tags:        p.Tags,
		Quantity:    p.Quantity,
		Price:       p.Price,
	}
}
