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

// UserHandler handles HTTP for users.
type UserHandler struct {
	UserService *service.UserService
}

// Register creates a new user (API: POST /users/register).
func (h *UserHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req dto.RegisterUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}
	in := service.RegisterInput{
		Firstname: req.Firstname,
		Lastname:  req.Lastname,
		Age:       req.Age,
		IsMarried: req.IsMarried,
		Password:  req.Password,
	}
	u, err := h.UserService.Register(r.Context(), in)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrUserTooYoung), errors.Is(err, domain.ErrPasswordTooShort):
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		default:
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "registration failed"})
			return
		}
	}
	writeJSON(w, http.StatusCreated, userToResponse(u))
}

// GetUser returns a user by ID (API: GET /users/{id}).
func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid user id"})
		return
	}
	u, err := h.UserService.GetUser(r.Context(), id)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to get user"})
		return
	}
	if u == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "user not found"})
		return
	}
	writeJSON(w, http.StatusOK, userToResponse(u))
}

func userToResponse(u *domain.User) dto.UserResponse {
	return dto.UserResponse{
		ID:        u.ID,
		Firstname: u.Firstname,
		Lastname:  u.Lastname,
		Fullname:  u.Fullname(),
		Age:       u.Age,
		IsMarried: u.IsMarried,
	}
}
