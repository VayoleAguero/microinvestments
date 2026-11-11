package health

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type pinger struct{ err error }

func (p pinger) PingContext(context.Context) error { return p.err }

func TestReadyz(t *testing.T) {
	cases := []struct {
		name       string
		db         error
		calc       bool
		wantStatus int
		wantBody   []string
	}{
		{"all up", nil, true, 200, []string{`"status":"ready"`, `"postgres":"up"`, `"calculation":"up"`}},
		{"calc down does not affect readiness", nil, false, 200, []string{`"status":"ready"`, `"calculation":"down"`}},
		{"db down", errors.New("x"), true, 503, []string{`"status":"not_ready"`, `"postgres":"down"`}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			calc := c.calc
			h := &Handler{DB: pinger{c.db}, Calculation: func(context.Context) bool { return calc }}
			rec := httptest.NewRecorder()
			h.Readyz(rec, httptest.NewRequest(http.MethodGet, "/readyz", nil))
			if rec.Code != c.wantStatus {
				t.Fatalf("status %d, want %d", rec.Code, c.wantStatus)
			}
			for _, s := range c.wantBody {
				if !strings.Contains(rec.Body.String(), s) {
					t.Fatalf("body %s does not contain %s", rec.Body.String(), s)
				}
			}
		})
	}
}

func TestHealthz(t *testing.T) {
	rec := httptest.NewRecorder()
	(&Handler{DB: pinger{errors.New("down")}}).Healthz(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if rec.Code != 200 || rec.Body.String() != `{"status":"ok"}` {
		t.Fatalf("unexpected %d %s", rec.Code, rec.Body.String())
	}
}
