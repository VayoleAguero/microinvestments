// Package server собирает маршруты публичного API и цепочку middleware.
package server

import (
	"net/http"

	"microinvest/api/internal/apperr"
	"microinvest/api/internal/health"
	"microinvest/api/internal/httpx"
)

// Deps — обработчики, из которых собирается API.
type Deps struct {
	Health *health.Handler
}

// NewHandler возвращает корневой обработчик: RequestID → Recover → Logging → SecurityHeaders → mux.
func NewHandler(d Deps) http.Handler {
	mux := http.NewServeMux()
	handle := func(pattern string, h http.Handler) { mux.Handle(pattern, httpx.RoutePattern(h)) }

	handle("GET /healthz", http.HandlerFunc(d.Health.Healthz))
	handle("GET /readyz", http.HandlerFunc(d.Health.Readyz))

	// Всё неизвестное — 404 в едином формате ошибок.
	handle("/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteError(w, r, apperr.NotFound())
	}))

	return httpx.Chain(mux,
		httpx.RequestIDMiddleware,
		httpx.RecoverMiddleware,
		httpx.LoggingMiddleware,
		httpx.SecurityHeaders,
	)
}
