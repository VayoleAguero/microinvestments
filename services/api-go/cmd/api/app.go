package main

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"microinvest/api/internal/config"
	"microinvest/api/internal/server"
)

// buildApp собирает зависимости и HTTP-обработчик. cleanup освобождает ресурсы после Shutdown.
func buildApp(ctx context.Context, cfg config.Config) (http.Handler, func(), error) {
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
