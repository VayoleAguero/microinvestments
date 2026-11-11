// Package health — /healthz (процесс жив) и /readyz (готовность по PostgreSQL).
package health

import (
	"context"
	"net/http"
	"time"

	"microinvest/api/internal/httpx"
)

// Pinger — зависимость, доступность которой проверяется.
type Pinger interface {
	PingContext(ctx context.Context) error
}

// Probe — информационная проверка некритичной зависимости (расчётный сервис).
type Probe func(ctx context.Context) bool

// Handler обслуживает health-эндпоинты.
type Handler struct {
	DB          Pinger
	Calculation Probe // может быть nil
}

// Healthz — процесс жив; без обращения к зависимостям и без персональных данных.
func (h *Handler) Healthz(w http.ResponseWriter, _ *http.Request) {
	httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// Readyz — статус определяется только PostgreSQL; расчётный сервис показывается информационно.
func (h *Handler) Readyz(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), time.Second)
	defer cancel()

	components := map[string]string{"postgres": "up"}
	status, code := "ready", http.StatusOK
	if err := h.DB.PingContext(ctx); err != nil {
		components["postgres"] = "down"
		status, code = "not_ready", http.StatusServiceUnavailable
	}
	if h.Calculation != nil {
		probeCtx, probeCancel := context.WithTimeout(r.Context(), 300*time.Millisecond)
		defer probeCancel()
		if h.Calculation(probeCtx) {
			components["calculation"] = "up"
		} else {
			components["calculation"] = "down"
		}
	}
	httpx.WriteJSON(w, code, map[string]any{"status": status, "components": components})
}
