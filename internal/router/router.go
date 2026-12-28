package router

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"

	"e-commerce/internal/handler"
)

type Handlers struct {
	Health  *handler.HealthHandler
	User    *handler.UserHandler
	Product *handler.ProductHandler
	Cart    *handler.CartHandler
	Order   *handler.OrderHandler
}

func New(h Handlers, allowedOrigins []string) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(30 * time.Second))
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: allowedOrigins,
		AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{"Accept", "Content-Type", handler.UserIDHeader},
		MaxAge:         300,
	}))

	r.Get("/health", h.Health.Health)

	r.Route("/api/v1", func(r chi.Router) {
		// Public endpoints.
		r.Get("/users", h.User.List)
		r.Get("/categories", h.Product.ListCategories)
		r.Get("/products", h.Product.Search)
		r.Get("/products/{id}", h.Product.Get)

		// Endpoints that require a user.
		r.Group(func(r chi.Router) {
			r.Use(handler.RequireUser)

			r.Route("/cart", func(r chi.Router) {
				r.Get("/", h.Cart.Get)
				r.Delete("/", h.Cart.Clear)
				r.Post("/items", h.Cart.AddItem)
				r.Put("/items/{productID}", h.Cart.UpdateItem)
				r.Delete("/items/{productID}", h.Cart.RemoveItem)
			})

			r.Post("/checkout", h.Order.Checkout)
			r.Get("/orders", h.Order.List)
			r.Get("/orders/{id}", h.Order.Get)
		})
	})

	return r
}
