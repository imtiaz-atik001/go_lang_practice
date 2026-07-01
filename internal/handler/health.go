package handler

import (
	"encoding/json"
	"net/http"

	"go-http/internal/service"
)

type Health struct {
	svc *service.Health
}

func NewHealth(svc *service.Health) *Health {
	return &Health{svc: svc}
}

func (h *Health) Welcome(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(h.svc.WelcomeMessage() + "\n"))
}

func (h *Health) Check(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(h.svc.Status())
}
