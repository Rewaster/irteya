package api

import (
	"log/slog"

	"irteya/internal/api/handler"
	apimw "irteya/internal/api/middleware"
	"irteya/internal/service"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// NewRouter builds the HTTP router with handlers and middleware.
func NewRouter(
	logger *slog.Logger,
	userSvc *service.UserService,
	productSvc *service.ProductService,
	orderSvc *service.OrderService,
) *chi.Mux {
	r := chi.NewRouter()
	r.Use(middleware.RealIP)
	r.Use(middleware.RequestID)
	if logger != nil {
		r.Use(apimw.Logging(logger))
		r.Use(apimw.Recovery(logger))
	}

	uh := &handler.UserHandler{UserService: userSvc}
	ph := &handler.ProductHandler{ProductService: productSvc}
	oh := &handler.OrderHandler{OrderService: orderSvc}

	r.Route("/users", func(r chi.Router) {
		r.Post("/register", uh.Register)
		r.Get("/{id}", uh.GetUser)
		r.Route("/{user_id}/orders", func(r chi.Router) {
			r.Post("/", oh.PlaceOrder)
			r.Get("/", oh.ListByUser)
		})
	})
	r.Route("/products", func(r chi.Router) {
		r.Post("/", ph.Create)
		r.Get("/", ph.List)
		r.Get("/{id}", ph.Get)
		r.Patch("/{id}", ph.Update)
	})
	r.Route("/orders", func(r chi.Router) {
		r.Get("/{id}", oh.GetOrder)
	})

	return r
}
