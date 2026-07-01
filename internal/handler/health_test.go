package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"go-http/internal/service"
)

func TestHealth_Welcome(t *testing.T) {
	h := NewHealth(service.NewHealth())

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()

	h.Welcome(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if rec.Body.String() != "Welcome!\n" {
		t.Fatalf("body = %q, want %q", rec.Body.String(), "Welcome!\n")
	}
}

func TestHealth_Check(t *testing.T) {
	h := NewHealth(service.NewHealth())

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()

	h.Check(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if rec.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("content-type = %q, want application/json", rec.Header().Get("Content-Type"))
	}
}
