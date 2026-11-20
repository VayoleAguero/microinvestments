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
	"microinvest/api/internal/svcauth"
	"microinvest/api/internal/transactions"
	"microinvest/api/internal/users"
)

// OpenDB открывает пул PostgreSQL.
func OpenDB(ctx context.Context, dsn string) (*sql.DB, error) { return repository.Open(ctx, dsn) }

// Build создаёт обработчики сервиса cfg.Service (E9). Каждый микросервис получает только свои
// маршруты и зависимости: auth — регистрация, вход, профиль; portfolio — цели, портфели, взносы,
// «Куда вложить» (единственный, кто ходит в MOEX); projection — прогнозы (единственный, кто ходит
// в Rust); learning — курсы, попытки, достижения. config.ServiceAll собирает всё в одном
// процессе — так работают integration-тесты (testutil), в развёртывании не используется.
// Фоновые горутины (очистка лимитеров) живут до отмены ctx.
func Build(ctx context.Context, cfg config.Config, db *sql.DB) (Deps, error) {
	svc := cfg.Service
	if svc == "" {
		svc = config.ServiceAll
	}
	has := func(name string) bool { return svc == config.ServiceAll || svc == name }

	d := Deps{
		Tokens: tokens(cfg),
		Health: &health.Handler{DB: db},
	}
	if len(cfg.InternalKey) > 0 {
		d.Internal = svcauth.Middleware(cfg.InternalKey, nil)
	}
	goalRepo := goals.NewRepository(db)

	if has(config.ServiceAuth) {
		hasher, err := auth.NewHasher(cfg.Argon2)
		if err != nil {
			return Deps{}, err
		}
		perKey := auth.NewRateLimiter(cfg.AuthRatePerMin, time.Minute)
		perIP := auth.NewRateLimiter(cfg.AuthRatePerMin*10, time.Minute)
		go perKey.RunCleanup(ctx, time.Minute)
		go perIP.RunCleanup(ctx, time.Minute)
		userRepo := repository.NewUsers(db)
		d.Auth = auth.NewHandler(auth.NewService(userRepo, hasher, d.Tokens, perKey, perIP))
		d.Users = users.NewHandler(userRepo)
	}
	if has(config.ServicePortfolio) {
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
		d.Goals = goals.NewHandler(goals.NewService(goalRepo))
		d.Portfolios = portfolios.NewHandler(portfolioRepo)
		d.Transactions = transactions.NewHandler(transactions.NewService(transactions.NewRepository(db)))
		d.Ideas = ideas.NewHandler(market, goalRepo)
		d.Purchase = ideas.NewPurchaseHandler(market, marketSource, goalRepo, portfolioRepo)
	}
	if has(config.ServiceProjection) {
		// Расчётный сервис используется только маршрутом прогнозов (§8.4); вызовы идут через
		// circuit breaker (E6), проверка здоровья для /readyz — напрямую и только информационно.
		calc := calculation.NewClient(cfg.CalculationURL)
		d.Health.Calculation = calc.Healthy
		d.Projections = projections.NewHandler(projections.NewService(calculation.NewBreaker(calc), goalRepo))
	}
	if has(config.ServiceLearning) {
		learningRepo := learning.NewRepository(db)
		awarder := achievements.NewService(db)
		d.Learning = learning.NewHandler(learningRepo, learning.NewService(learningRepo, awarder, cfg.PassPercent))
		d.Achievements = achievements.NewHandler(awarder)
	}
	return d, nil
}

// tokens — выпуск и проверка JWT (E9): закрытый ключ есть только у auth-service (и ServiceAll
// в тестах), остальные сервисы получают объект, который умеет лишь проверять подпись.
func tokens(cfg config.Config) *auth.TokenIssuer {
	if len(cfg.JWTPrivateKey) > 0 {
		return auth.NewTokenIssuer(cfg.JWTPrivateKey, cfg.JWTIssuer, cfg.JWTAudience, cfg.JWTTTL)
	}
	return auth.NewTokenVerifier(cfg.JWTPublicKey, cfg.JWTIssuer, cfg.JWTAudience, cfg.JWTTTL)
}
