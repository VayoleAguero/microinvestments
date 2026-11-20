// Package svcrun — общий запуск Go-процесса (E9): конфигурация, JSON-логи, пул БД с повтором,
// HTTP-сервер с тайм-аутами, graceful shutdown и встроенная команда healthcheck для
// distroless-образа. Все процессы Go-части (шлюз и микросервисы) запускаются через Main.
package svcrun

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"microinvest/api/internal/config"
	"microinvest/api/internal/gateway"
	"microinvest/api/internal/server"
)

// Main — точка входа процесса service. Аргумент healthcheck: проверка /healthz, exit 0/1.
func Main(service string) {
	if len(os.Args) > 1 && os.Args[1] == "healthcheck" {
		os.Exit(healthcheck())
	}
	os.Exit(run(service))
}

func run(service string) int {
	cfg, err := config.Load(service)
	if err != nil {
		// Ошибки конфигурации не содержат значений секретов.
		newLogger("info", service).Error("invalid configuration", "error", err.Error())
		return 1
	}
	logger := newLogger(cfg.LogLevel, service)
	slog.SetDefault(logger)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	handler, cleanup, err := build(ctx, cfg)
	if err != nil {
		logger.Error("startup failed", "error", err.Error())
		return 1
	}
	defer cleanup()

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    16 << 10,
		ErrorLog:          slog.NewLogLogger(logger.Handler(), slog.LevelWarn),
	}

	serveErr := make(chan error, 1)
	go func() {
		logger.Info("listening", "addr", cfg.Addr, "env", cfg.AppEnv)
		serveErr <- srv.ListenAndServe()
	}()

	select {
	case err := <-serveErr:
		if !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server failed", "error", err.Error())
			return 1
		}
	case <-ctx.Done():
		logger.Info("shutdown signal received")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown failed", "error", err.Error())
		return 1
	}
	logger.Info("server stopped")
	return 0
}

// build собирает обработчик процесса. У шлюза нет БД; микросервис открывает свой пул под
// своей ролью PostgreSQL (DATABASE_URL с отдельным пользователем, см. db/scripts/service_roles.sql).
func build(ctx context.Context, cfg config.Config) (http.Handler, func(), error) {
	if cfg.Service == config.ServiceGateway {
		g, err := gateway.New(ctx, cfg)
		if err != nil {
			return nil, nil, err
		}
		return g, func() {}, nil
	}
	db, err := openDBWithRetry(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, nil, err
	}
	deps, err := server.Build(ctx, cfg, db)
	if err != nil {
		_ = db.Close()
		return nil, nil, err
	}
	return server.NewHandler(deps), func() { _ = db.Close() }, nil
}

// openDBWithRetry ждёт PostgreSQL до ~30 с (контейнер БД может стартовать позже процесса).
func openDBWithRetry(ctx context.Context, dsn string) (*sql.DB, error) {
	var lastErr error
	for attempt := 1; attempt <= 15; attempt++ {
		db, err := server.OpenDB(ctx, dsn)
		if err == nil {
			return db, nil
		}
		lastErr = err
		slog.Warn("database not ready, retrying", "attempt", attempt)
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(2 * time.Second):
		}
	}
	return nil, fmt.Errorf("connect database: %w", lastErr)
}

func newLogger(level, service string) *slog.Logger {
	var lvl slog.Level
	switch strings.ToLower(level) {
	case "debug":
		lvl = slog.LevelDebug
	case "warn":
		lvl = slog.LevelWarn
	case "error":
		lvl = slog.LevelError
	default:
		lvl = slog.LevelInfo
	}
	// Поле service в каждой строке — для разбора общего потока логов нескольких сервисов.
	return slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: lvl})).With("service", service)
}

// healthcheck обращается к /healthz на порту из API_ADDR (по умолчанию 8080).
func healthcheck() int {
	addr := os.Getenv("API_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	port := addr[strings.LastIndexByte(addr, ':')+1:]
	if port == "" {
		port = "8080"
	}
	client := &http.Client{Timeout: 2 * time.Second}
	resp, err := client.Get("http://127.0.0.1:" + port + "/healthz")
	if err != nil {
		return 1
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 1
	}
	return 0
}
