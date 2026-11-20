// Package server собирает маршруты публичного API и цепочку middleware.
package server

import (
	"net/http"

	"microinvest/api/internal/achievements"
	"microinvest/api/internal/apperr"
	"microinvest/api/internal/auth"
	"microinvest/api/internal/goals"
	"microinvest/api/internal/health"
	"microinvest/api/internal/httpx"
	"microinvest/api/internal/ideas"
	"microinvest/api/internal/learning"
	"microinvest/api/internal/portfolios"
	"microinvest/api/internal/projections"
	"microinvest/api/internal/transactions"
	"microinvest/api/internal/users"
)

// Deps — обработчики, из которых собирается API. Nil-обработчик — маршруты не регистрируются.
type Deps struct {
	Health *health.Handler
	Tokens *auth.TokenIssuer
	Auth   *auth.Handler
	Users  *users.Handler
	Goals  *goals.Handler

	Portfolios   *portfolios.Handler
	Transactions *transactions.Handler
	Projections  *projections.Handler
	Learning     *learning.Handler
	Achievements *achievements.Handler
	Ideas        *ideas.Handler
	Purchase     *ideas.PurchaseHandler

	// Internal — проверка подписи шлюза (svcauth, E9) для всех маршрутов, кроме /healthz и
	// /readyz. Nil — без проверки (тесты в одном процессе).
	Internal httpx.Middleware
}

// NewHandler возвращает корневой обработчик сервиса: RequestID → Recover → Logging → SecurityHeaders → mux.
func NewHandler(d Deps) http.Handler {
	mux := http.NewServeMux()
	wrap := func(h http.Handler) http.Handler {
		if d.Internal != nil {
			return d.Internal(h)
		}
		return h
	}
	probe := func(pattern string, h http.HandlerFunc) { mux.Handle(pattern, httpx.RoutePattern(h)) }
	public := func(pattern string, h http.HandlerFunc) { mux.Handle(pattern, httpx.RoutePattern(wrap(h))) }
	var private func(pattern string, h http.HandlerFunc)
	if d.Tokens != nil {
		requireAuth := auth.RequireAuth(d.Tokens)
		private = func(pattern string, h http.HandlerFunc) {
			mux.Handle(pattern, httpx.RoutePattern(wrap(requireAuth(h))))
		}
	}

	// Пробы здоровья не подписываются: их вызывают healthcheck контейнера и шлюз (/readyz).
	probe("GET /healthz", d.Health.Healthz)
	probe("GET /readyz", d.Health.Readyz)

	if d.Auth != nil {
		public("POST /api/v1/auth/register", d.Auth.Register)
		public("POST /api/v1/auth/login", d.Auth.Login)
	}
	if d.Users != nil && private != nil {
		private("GET /api/v1/me", d.Users.Me)
	}
	if d.Goals != nil && private != nil {
		private("POST /api/v1/goals", d.Goals.Create)
		private("GET /api/v1/goals", d.Goals.List)
		private("GET /api/v1/goals/{id}", d.Goals.Get)
		private("PATCH /api/v1/goals/{id}", d.Goals.Patch)
	}
	if d.Portfolios != nil && private != nil {
		private("GET /api/v1/portfolios", d.Portfolios.List)
		private("GET /api/v1/portfolios/{id}", d.Portfolios.Get)
	}
	if d.Transactions != nil && private != nil {
		private("GET /api/v1/portfolios/{id}/transactions", d.Transactions.List)
		private("POST /api/v1/portfolios/{id}/transactions", d.Transactions.Create)
	}
	if d.Projections != nil && private != nil {
		private("POST /api/v1/projections", d.Projections.Create)
	}
	if d.Learning != nil && private != nil {
		private("GET /api/v1/learning/modules", d.Learning.ListModules)
		private("GET /api/v1/learning/modules/{id}", d.Learning.GetModule)
		private("POST /api/v1/learning/modules/{id}/attempts", d.Learning.CreateAttempt)
		private("GET /api/v1/learning/course", d.Learning.Course)
		private("GET /api/v1/learning/courses", d.Learning.Courses)
		private("GET /api/v1/learning/progress", d.Learning.Progress)
	}
	if d.Achievements != nil && private != nil {
		private("GET /api/v1/achievements", d.Achievements.List)
	}

	if d.Ideas != nil && private != nil {
		private("GET /api/v1/investment-ideas", d.Ideas.Get)
	}
	if d.Purchase != nil && private != nil {
		private("GET /api/v1/investment-ideas/purchase", d.Purchase.Get)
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
