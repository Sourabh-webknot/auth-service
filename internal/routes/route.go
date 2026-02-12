package routes

import (
	"auth-service/internal/handler"

	"github.com/go-chi/chi/v5"
)

func RegisterRoutes(r chi.Router, h handler.Handlers) {
	r.Route("/api/v1/auth", func(r chi.Router) {
		r.Post("/signup", h.AuthHandler.SignUp)
		r.Post("/login", h.AuthHandler.Login)
		r.Post("/refresh", h.AuthHandler.Refresh)
	})
	r.Get("/", h.HealthHandler.Health)
}
