package main

import (
	"context"
	"net/http"

	"microinvest/api/internal/config"
)

// buildApp собирает зависимости и HTTP-обработчик. cleanup освобождает ресурсы после Shutdown.
func buildApp(_ context.Context, _ config.Config) (http.Handler, func(), error) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})
	return mux, func() {}, nil
}
