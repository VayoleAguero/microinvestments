package server

import (
	"context"
	"database/sql"
	"time"

	"microinvest/api/internal/auth"
	"microinvest/api/internal/config"
	"microinvest/api/internal/goals"
	"microinvest/api/internal/health"
	"microinvest/api/internal/portfolios"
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
	return Deps{
		Health: &health.Handler{DB: db},
		Tokens: tokens,
		Auth:   auth.NewHandler(auth.NewService(userRepo, hasher, tokens, perKey, perIP)),
		Users:  users.NewHandler(userRepo),
		Goals:  goals.NewHandler(goals.NewService(goals.NewRepository(db))),

		Portfolios:   portfolios.NewHandler(portfolios.NewRepository(db)),
		Transactions: transactions.NewHandler(transactions.NewService(transactions.NewRepository(db))),
	}, nil
}
