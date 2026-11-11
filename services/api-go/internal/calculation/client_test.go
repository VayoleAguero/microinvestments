package calculation

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"microinvest/api/internal/httpx"
)

// g3 — golden 3 (§7.3): P0=100, C=100, n=1, 12% → V1=201.00.
var g3 = Input{InitialAmount: 10000, PeriodicContribution: 10000, Months: 1, AnnualRate: 120000}

const g3Response = `{"initial_amount":"100.00","periodic_contribution":"100.00","months":1,"annual_rate_percent":"12.0000",
"total_contributed":"200.00","estimated_final_value":"201.00",
"points":[{"month":0,"total_contributed":"100.00","estimated_value":"100.00"},{"month":1,"total_contributed":"200.00","estimated_value":"201.00"}]}`

func fakeRust(t *testing.T, h http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return NewClient(srv.URL)
}

func respond(status int, body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}
}

func TestCalculateOK(t *testing.T) {
	var gotBody map[string]any
	var gotRID, gotPath, gotCT string
	c := fakeRust(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath, gotRID, gotCT = r.URL.Path, r.Header.Get("X-Request-ID"), r.Header.Get("Content-Type")
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		respond(200, g3Response)(w, r)
	})
	ctx := httpx.WithRequestID(context.Background(), "6f1c2a7e-1d1b-4c55-9a51-2b3f4c5d6e7f")
	f, err := c.Calculate(ctx, g3)
	if err != nil {
		t.Fatal(err)
	}
	if f.EstimatedFinalValue != 20100 || f.TotalContributed != 20000 || len(f.Points) != 2 || f.Points[1].EstimatedValue != 20100 {
		t.Fatalf("forecast: %+v", f)
	}
	if gotPath != "/internal/v1/calculate" || gotCT != "application/json" || gotRID != "6f1c2a7e-1d1b-4c55-9a51-2b3f4c5d6e7f" {
		t.Fatalf("request: path=%s ct=%s rid=%s", gotPath, gotCT, gotRID)
	}
	// Ровно 4 поля в каноническом виде, никаких user_id/токенов.
	want := map[string]any{"initial_amount": "100.00", "periodic_contribution": "100.00", "months": float64(1), "annual_rate_percent": "12.0000"}
	if len(gotBody) != len(want) {
		t.Fatalf("request body: %v", gotBody)
	}
	for k, v := range want {
		if gotBody[k] != v {
			t.Fatalf("request body %s = %v, want %v", k, gotBody[k], v)
		}
	}
}

func TestCalculateSlowServerTimesOut(t *testing.T) {
	c := fakeRust(t, func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(3 * time.Second):
			respond(200, g3Response)(w, r)
		case <-r.Context().Done():
		}
	})
	start := time.Now()
	_, err := c.Calculate(context.Background(), g3)
	elapsed := time.Since(start)
	if !errors.Is(err, ErrUnavailable) {
		t.Fatalf("want ErrUnavailable, got %v", err)
	}
	if elapsed < 1900*time.Millisecond || elapsed > 2300*time.Millisecond {
		t.Fatalf("elapsed %v, want ~2s", elapsed)
	}
}

func TestCalculateSlowBodyTimesOut(t *testing.T) {
	// Заголовки приходят сразу, тело — после бюджета: общий потолок 2 s тоже срабатывает.
	c := fakeRust(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(200)
		_, _ = io.WriteString(w, `{"initial_amount":`)
		w.(http.Flusher).Flush()
		select {
		case <-time.After(3 * time.Second):
		case <-r.Context().Done():
		}
	})
	start := time.Now()
	_, err := c.Calculate(context.Background(), g3)
	if !errors.Is(err, ErrUnavailable) || time.Since(start) > 2300*time.Millisecond {
		t.Fatalf("err=%v elapsed=%v", err, time.Since(start))
	}
}

func TestCalculateConnectionRefused(t *testing.T) {
	srv := httptest.NewServer(respond(200, g3Response))
	url := srv.URL
	srv.Close()
	start := time.Now()
	_, err := NewClient(url).Calculate(context.Background(), g3)
	if !errors.Is(err, ErrUnavailable) {
		t.Fatalf("want ErrUnavailable, got %v", err)
	}
	if time.Since(start) > time.Second {
		t.Fatalf("refused took %v", time.Since(start))
	}
}

func TestCalculateUnresolvableHost(t *testing.T) {
	_, err := NewClient("http://calculation-rust.invalid:8081").Calculate(context.Background(), g3)
	if !errors.Is(err, ErrUnavailable) {
		t.Fatalf("want ErrUnavailable, got %v", err)
	}
}

func TestCalculateServerErrors(t *testing.T) {
	for _, st := range []int{500, 502, 503} {
		c := fakeRust(t, respond(st, `{"error":{"code":"INTERNAL_ERROR","message":"x","request_id":"r"}}`))
		if _, err := c.Calculate(context.Background(), g3); !errors.Is(err, ErrUnavailable) {
			t.Errorf("status %d: want ErrUnavailable, got %v", st, err)
		}
	}
}

func TestCalculateValidationError(t *testing.T) {
	cases := []struct {
		body, code, field string
	}{
		{`{"error":{"code":"OUT_OF_RANGE","message":"m","request_id":"00000000-0000-4000-8000-000000000001"}}`, "OUT_OF_RANGE", ""},
		{`{"error":{"code":"VALIDATION_ERROR","message":"m","details":{"field":"months"},"request_id":"00000000-0000-4000-8000-000000000001"}}`, "VALIDATION_ERROR", "months"},
	}
	for _, cs := range cases {
		c := fakeRust(t, respond(422, cs.body))
		_, err := c.Calculate(context.Background(), g3)
		var ve *ValidationError
		if !errors.As(err, &ve) || ve.Code != cs.code || ve.Field != cs.field {
			t.Errorf("want ValidationError %s/%s, got %v", cs.code, cs.field, err)
		}
	}
	// 422 с неизвестным кодом или битым телом — нарушение контракта.
	for _, body := range []string{`{"error":{"code":"WHATEVER","message":"m","request_id":"r"}}`, `oops`} {
		c := fakeRust(t, respond(422, body))
		if _, err := c.Calculate(context.Background(), g3); !errors.Is(err, ErrBadGateway) {
			t.Errorf("422 %q: want ErrBadGateway, got %v", body, err)
		}
	}
}

func TestCalculateUnexpectedClientErrorIsBadGateway(t *testing.T) {
	for _, st := range []int{400, 404, 413, 201, 204} {
		c := fakeRust(t, respond(st, `{}`))
		if _, err := c.Calculate(context.Background(), g3); !errors.Is(err, ErrBadGateway) {
			t.Errorf("status %d: want ErrBadGateway, got %v", st, err)
		}
	}
}

func TestCalculateNoRetries(t *testing.T) {
	calls := 0
	c := fakeRust(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		respond(503, `{}`)(w, r)
	})
	_, _ = c.Calculate(context.Background(), g3)
	if calls != 1 {
		t.Fatalf("calls = %d, want 1", calls)
	}
}

func TestHealthy(t *testing.T) {
	ok := fakeRust(t, respond(200, `{"status":"ok"}`))
	if !ok.Healthy(context.Background()) {
		t.Fatal("want healthy")
	}
	bad := fakeRust(t, respond(500, `{}`))
	if bad.Healthy(context.Background()) {
		t.Fatal("want unhealthy on 500")
	}
	slow := fakeRust(t, func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(time.Second):
		case <-r.Context().Done():
		}
	})
	start := time.Now()
	if slow.Healthy(context.Background()) || time.Since(start) > 600*time.Millisecond {
		t.Fatalf("slow health probe: %v", time.Since(start))
	}
}

func TestRate(t *testing.T) {
	for in, want := range map[string]string{"6": "6.0000", "6.0000": "6.0000", "-12": "-12.0000", "0": "0.0000",
		"-0": "0.0000", "7.1234": "7.1234", "-0.5": "-0.5000", "50": "50.0000", "-50.0000": "-50.0000", "0.0001": "0.0001"} {
		r, err := ParseRate(in)
		if err != nil || r.String() != want {
			t.Errorf("ParseRate(%q) = %s, %v; want %s", in, r, err, want)
		}
	}
	for _, in := range []string{"", "+6", "06", "7.12345", "1e1", "100", "NaN", " 6", "6."} {
		if _, err := ParseRate(in); err == nil {
			t.Errorf("ParseRate(%q): want error", in)
		}
	}
	if r, _ := ParseRate("50.0001"); r <= MaxRate {
		t.Error("50.0001 must exceed MaxRate")
	}
	if _, err := parseRateOut("6.00"); err == nil || !strings.Contains(err.Error(), "rate") {
		t.Errorf("parseRateOut must require 4 decimals: %v", err)
	}
}
