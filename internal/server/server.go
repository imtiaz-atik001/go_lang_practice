package server

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"go-http/internal/config"
	"go-http/internal/handler"
	"go-http/internal/middleware"
	"go-http/internal/service"
)

func New(cfg *config.Config) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.Recoverer)
	r.Use(middleware.Logger)
	r.Use(middleware.Auth(middleware.AuthConfig{Token: cfg.AuthToken}))

	healthHandler := handler.NewHealth(service.NewHealth())

	r.Get("/", healthHandler.Welcome)
	r.Get("/health", healthHandler.Check)

	return r
}
