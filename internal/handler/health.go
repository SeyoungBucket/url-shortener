package handler

import (
	"context"
	"net/http"
)

type HealthHandler struct {
	readinessCheck func(context.Context) error
}

func NewHealthHandler(readinessCheck func(context.Context) error) *HealthHandler {
	if readinessCheck == nil {
		readinessCheck = func(context.Context) error { return nil }
	}
	return &HealthHandler{readinessCheck: readinessCheck}
}

func (h *HealthHandler) Liveness(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok"))
}

func (h *HealthHandler) Readiness(w http.ResponseWriter, r *http.Request) {
	if err := h.readinessCheck(r.Context()); err != nil {
		http.Error(w, "redis unavailable", http.StatusServiceUnavailable)
		return
	}
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ready"))
}
