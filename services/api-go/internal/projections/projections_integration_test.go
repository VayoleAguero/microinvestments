//go:build integration

package projections_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"

	"microinvest/api/internal/config"
	"microinvest/api/internal/testutil"
)

const projectionsPath = "/api/v1/projections"

const g3Rust = `{"initial_amount":"100.00","periodic_contribution":"100.00","months":1,"annual_rate_percent":"12.0000",
"total_contributed":"200.00","estimated_final_value":"201.00",
"points":[{"month":0,"total_contributed":"100.00","estimated_value":"100.00"},{"month":1,"total_contributed":"200.00","estimated_value":"201.00"}]}`

func g3Request() map[string]any {
	return map[string]any{"initial_amount": "100", "periodic_contribution": "100.00", "months": 1, "annual_rate_percent": "12"}
}

// serverWithFakeRust поднимает API, чей CALCULATION_URL указывает на фейковый Rust.
func serverWithFakeRust(t *testing.T, h http.HandlerFunc) (*testutil.Server, *int) {
	t.Helper()
	calls := 0
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		body, _ := io.ReadAll(r.Body)
		if strings.Contains(string(body), "user") || strings.Contains(string(body), "@") || r.Header.Get("Authorization") != "" {
			t.Errorf("PII or token leaked to Rust: %s", body)
		}
		h(w, r)
	}))
	t.Cleanup(fake.Close)
	return testutil.NewTestServer(t, func(c *config.Config) { c.CalculationURL = fake.URL }), &calls
}

func rustReplies(status int, body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}
}

func TestProjectionSuccess(t *testing.T) {
	s, calls := serverWithFakeRust(t, rustReplies(200, g3Rust))
	_, token := testutil.MustRegister(t, s)
	resp := s.Do(t, http.MethodPost, projectionsPath, token, g3Request())
	if resp.Status != http.StatusOK {
		t.Fatalf("%d %s", resp.Status, resp.Body)
	}
	b := resp.JSON(t)
	if len(b) != 8 || b["estimated_final_value"] != "201.00" || b["initial_amount"] != "100.00" ||
		b["annual_rate_percent"] != "12.0000" || b["disclaimer"] != "Учебный сценарий, а не гарантия доходности" {
		t.Fatalf("body: %s", resp.Body)
	}
	if pts := b["points"].([]any); len(pts) != 2 {
		t.Fatalf("points: %v", pts)
	}
	if *calls != 1 {
		t.Fatalf("Rust calls = %d", *calls)
	}
}

func TestProjectionErrorsAndGoalOwnership(t *testing.T) {
	s, calls := serverWithFakeRust(t, rustReplies(200, g3Rust))
	_, tokenA := testutil.MustRegister(t, s)
	_, tokenB := testutil.MustRegister(t, s)
	goal := s.Do(t, http.MethodPost, "/api/v1/goals", tokenA, map[string]any{
		"title": "Цель", "target_amount": "1000.00", "contribution_amount": "100.00", "period_months": 10,
	}).JSON(t)["id"].(string)

	withGoal := func(id string) map[string]any { r := g3Request(); r["goal_id"] = id; return r }
	if r := s.Do(t, http.MethodPost, projectionsPath, tokenA, withGoal(goal)); r.Status != http.StatusOK {
		t.Fatalf("own goal: %d %s", r.Status, r.Body)
	}
	before := *calls
	for name, c := range map[string]struct {
		token  string
		body   any
		status int
		field  string
	}{
		"foreign goal":   {tokenB, withGoal(goal), 404, ""},
		"unknown goal":   {tokenA, withGoal(uuid.NewString()), 404, ""},
		"bad goal id":    {tokenA, withGoal("x"), 422, "goal_id"},
		"number amount":  {tokenA, map[string]any{"initial_amount": 12.5, "periodic_contribution": "0", "months": 1, "annual_rate_percent": "0"}, 422, "initial_amount"},
		"rate as number": {tokenA, map[string]any{"initial_amount": "1", "periodic_contribution": "0", "months": 1, "annual_rate_percent": 6}, 422, "annual_rate_percent"},
		"months missing": {tokenA, map[string]any{"initial_amount": "1", "periodic_contribution": "0", "annual_rate_percent": "0"}, 422, "months"},
		"months 601":     {tokenA, map[string]any{"initial_amount": "1", "periodic_contribution": "0", "months": 601, "annual_rate_percent": "0"}, 422, "months"},
		"unknown field":  {tokenA, map[string]any{"initial_amount": "1", "periodic_contribution": "0", "months": 1, "annual_rate_percent": "0", "user_id": "u"}, 422, "user_id"},
		"malformed":      {tokenA, `{"months":`, 400, ""},
		"no token":       {"", g3Request(), 401, ""},
	} {
		r := s.Do(t, http.MethodPost, projectionsPath, c.token, c.body)
		if r.Status != c.status {
			t.Errorf("%s: %d %s", name, r.Status, r.Body)
			continue
		}
		if _, field := r.ErrorCode(t); field != c.field {
			t.Errorf("%s: field %q, want %q", name, field, c.field)
		}
	}
	if *calls != before {
		t.Fatalf("Rust called %d times for rejected requests", *calls-before)
	}
}

func TestProjectionRustFailuresMapped(t *testing.T) {
	cases := []struct {
		name   string
		h      http.HandlerFunc
		status int
		code   string
	}{
		{"out of range", rustReplies(422, `{"error":{"code":"OUT_OF_RANGE","message":"Rust text","request_id":"00000000-0000-4000-8000-000000000001"}}`), 422, "OUT_OF_RANGE"},
		{"rust 500", rustReplies(500, `{"error":{"code":"INTERNAL_ERROR","message":"panic at src/x.rs","request_id":"r"}}`), 503, "CALCULATION_UNAVAILABLE"},
		{"malformed json", rustReplies(200, `{"broken`), 502, "BAD_GATEWAY"},
		{"wrong points", rustReplies(200, strings.Replace(g3Rust, `"201.00"}]`, `"201.00"},{"month":2,"total_contributed":"300.00","estimated_value":"302.00"}]`, 1)), 502, "BAD_GATEWAY"},
		{"rust 413", rustReplies(413, `{}`), 502, "BAD_GATEWAY"},
	}
	for _, c := range cases {
		s, _ := serverWithFakeRust(t, c.h)
		_, token := testutil.MustRegister(t, s)
		r := s.Do(t, http.MethodPost, projectionsPath, token, g3Request())
		code, _ := r.ErrorCode(t)
		if r.Status != c.status || code != c.code {
			t.Errorf("%s: %d %s", c.name, r.Status, r.Body)
		}
		// Текст, стек и пути Rust клиенту не передаются; частичного результата нет.
		if strings.Contains(string(r.Body), "Rust text") || strings.Contains(string(r.Body), "src/") || strings.Contains(string(r.Body), "points") {
			t.Errorf("%s: leaked upstream details: %s", c.name, r.Body)
		}
	}
}
