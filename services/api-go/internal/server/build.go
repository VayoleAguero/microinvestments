package server

import (
	"context"
	"database/sql"
	"time"

	"microinvest/api/internal/achievements"
	"microinvest/api/internal/auth"
	"microinvest/api/internal/calculation"
	"microinvest/api/internal/config"
	"microinvest/api/internal/goals"
	"microinvest/api/internal/health"
	"microinvest/api/internal/learning"
	"microinvest/api/internal/portfolios"
	"microinvest/api/internal/projections"
	"microinvest/api/internal/repository"
	"microinvest/api/internal/streak"
	"microinvest/api/internal/transactions"
	"microinvest/api/internal/users"
)

// OpenDB открывает пул PostgreSQL.
func OpenDB(ctx context.Context, dsn string) (*sql.DB, error) { return repository.Open(ctx, dsn) }

// Build создаёт все зависимости API из конфигурации. Фоновые горутины (очистка лимитеров)
// живут до отмены ctx. Используется и main, и testutil — одна схема сборки.
func Build(ctx context.Context, cfg config.Config, db *sql.DB) (Deps, error) {
	hasher, err := auth.NewHasher(cfg.Argon2)
	if err != nil {
		return Deps{}, err
	}
	tokens := auth.NewTokenIssuer(cfg.JWTSecret, cfg.JWTIssuer, cfg.JWTAudience, cfg.JWTTTL)

	perKey := auth.NewRateLimiter(cfg.AuthRatePerMin, time.Minute)
	perIP := auth.NewRateLimiter(cfg.AuthRatePerMin*10, time.Minute)
	go perKey.RunCleanup(ctx, time.Minute)
	go perIP.RunCleanup(ctx, time.Minute)

	userRepo := repository.NewUsers(db)
	goalRepo := goals.NewRepository(db)
	now := cfg.Now
	if now == nil {
		now = time.Now
	}
	learningRepo := learning.NewRepository(db)
	awarder := achievements.NewService(db)
	// Расчётный сервис используется только маршрутом прогнозов (§8.4).
	calc := calculation.NewClient(cfg.CalculationURL)
	return Deps{
		// Готовность определяет только PostgreSQL; расчётный сервис показывается информационно.
		Health: &health.Handler{DB: db, Calculation: calc.Healthy},
		Tokens: tokens,
		Auth:   auth.NewHandler(auth.NewService(userRepo, hasher, tokens, perKey, perIP)),
		Users:  users.NewHandler(userRepo, now),
		Goals:  goals.NewHandler(goals.NewService(goalRepo)),

		Portfolios:   portfolios.NewHandler(portfolios.NewRepository(db)),
		Transactions: transactions.NewHandler(transactions.NewService(transactions.NewRepository(db))),
		Projections:  projections.NewHandler(projections.NewService(calc, goalRepo)),
		Learning:     learning.NewHandler(learningRepo, learning.NewService(learningRepo, awarder, streak.Tracker{}, cfg.PassPercent, now)),
		Streak:       streak.NewHandler(streak.NewService(db, now)),
		Achievements: achievements.NewHandler(awarder),
	}, nil
}
