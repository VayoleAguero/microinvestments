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
	"microinvest/api/internal/ideas"
	"microinvest/api/internal/learning"
	marketdata "microinvest/api/internal/market"
	"microinvest/api/internal/portfolios"
	"microinvest/api/internal/projections"
	"microinvest/api/internal/repository"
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
	learningRepo := learning.NewRepository(db)
	awarder := achievements.NewService(db)
	// Расчётный сервис используется только маршрутом прогнозов (§8.4); вызовы идут через
	// circuit breaker (E6), проверка здоровья для /readyz — напрямую.
	market, err := ideas.LoadMarket()
	if err != nil {
		return Deps{}, err
	}
	// Биржевые данные (E8) нужны только подбору покупок; их отказ даёт 503 лишь этому маршруту.
	var marketSource ideas.MarketSource
	if cfg.MarketDataURL != config.MarketDataOff {
		marketSource = marketdata.NewClient(cfg.MarketDataURL, market.FundTickers())
	}
	portfolioRepo := portfolios.NewRepository(db)
	calc := calculation.NewClient(cfg.CalculationURL)
	return Deps{
		// Готовность определяет только PostgreSQL; расчётный сервис показывается информационно.
		Health: &health.Handler{DB: db, Calculation: calc.Healthy},
		Tokens: tokens,
		Auth:   auth.NewHandler(auth.NewService(userRepo, hasher, tokens, perKey, perIP)),
		Users:  users.NewHandler(userRepo),
		Goals:  goals.NewHandler(goals.NewService(goalRepo)),

		Portfolios:   portfolios.NewHandler(portfolioRepo),
		Transactions: transactions.NewHandler(transactions.NewService(transactions.NewRepository(db))),
		Projections:  projections.NewHandler(projections.NewService(calculation.NewBreaker(calc), goalRepo)),
		Learning:     learning.NewHandler(learningRepo, learning.NewService(learningRepo, awarder, cfg.PassPercent)),
		Achievements: achievements.NewHandler(awarder),
		Ideas:        ideas.NewHandler(market, goalRepo),
		Purchase:     ideas.NewPurchaseHandler(market, marketSource, goalRepo, portfolioRepo),
	}, nil
}
