package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"microinvest/api/internal/health"
)

type okPinger struct{}

func (okPinger) PingContext(context.Context) error { return nil }

func TestUnknownRouteIsJSON404(t *testing.T) {
	h := NewHandler(Deps{Health: &health.Handler{DB: okPinger{}}})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/nope", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status %d", rec.Code)
	}
	var body struct {
		Error struct {
			RequestID string `json:"request_id"`
		} `json:"error"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &body)
	if body.Error.RequestID == "" || body.Error.RequestID != rec.Header().Get("X-Request-ID") {
		t.Fatalf("bad body %s", rec.Body.String())
	}
}

func TestHealthRoutes(t *testing.T) {
	h := NewHandler(Deps{Health: &health.Handler{DB: okPinger{}}})
	for _, p := range []string{"/healthz", "/readyz"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, p, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: %d", p, rec.Code)
		}
	}
}
