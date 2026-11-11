// Package server собирает маршруты публичного API и цепочку middleware.
package server

import (
	"net/http"

	"microinvest/api/internal/apperr"
	"microinvest/api/internal/auth"
	"microinvest/api/internal/health"
	"microinvest/api/internal/httpx"
	"microinvest/api/internal/users"
)

// Deps — обработчики, из которых собирается API. Nil-обработчик — маршруты не регистрируются.
type Deps struct {
	Health *health.Handler
	Tokens *auth.TokenIssuer
	Auth   *auth.Handler
	Users  *users.Handler
}

// NewHandler возвращает корневой обработчик: RequestID → Recover → Logging → SecurityHeaders → mux.
func NewHandler(d Deps) http.Handler {
	mux := http.NewServeMux()
	public := func(pattern string, h http.HandlerFunc) { mux.Handle(pattern, httpx.RoutePattern(h)) }
	var private func(pattern string, h http.HandlerFunc)
	if d.Tokens != nil {
		requireAuth := auth.RequireAuth(d.Tokens)
		private = func(pattern string, h http.HandlerFunc) {
			mux.Handle(pattern, httpx.RoutePattern(requireAuth(h)))
		}
	}

	public("GET /healthz", d.Health.Healthz)
	public("GET /readyz", d.Health.Readyz)

	if d.Auth != nil {
		public("POST /api/v1/auth/register", d.Auth.Register)
		public("POST /api/v1/auth/login", d.Auth.Login)
	}
	if d.Users != nil && private != nil {
		private("GET /api/v1/me", d.Users.Me)
	}

	// Всё неизвестное — 404 в едином формате ошибок.
	public("/", func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteError(w, r, apperr.NotFound())
	})

	return httpx.Chain(mux,
		httpx.RequestIDMiddleware,
		httpx.RecoverMiddleware,
		httpx.LoggingMiddleware,
		httpx.SecurityHeaders,
	)
}
