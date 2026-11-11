//go:build integration

package projections_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"

	"microinvest/api/internal/config"
	"microinvest/api/internal/testutil"
)

// checkIndependentRoutes: при недоступном Rust auth/goals/portfolios/transactions работают (§2, NFR-05).
func checkIndependentRoutes(t *testing.T, s *testutil.Server, token string) {
	t.Helper()
	if r := s.Do(t, http.MethodGet, "/api/v1/me", token, nil); r.Status != http.StatusOK {
		t.Errorf("me: %d", r.Status)
	}
	if r := s.Do(t, http.MethodPost, "/api/v1/goals", token, map[string]any{
		"title": "Без Rust", "target_amount": "1000.00", "contribution_amount": "10.00", "period_months": 12,
	}); r.Status != http.StatusCreated {
		t.Errorf("create goal: %d %s", r.Status, r.Body)
	}
	pr := s.Do(t, http.MethodGet, "/api/v1/portfolios", token, nil)
	if pr.Status != http.StatusOK {
		t.Fatalf("portfolios: %d", pr.Status)
	}
	pid := pr.JSON(t)["items"].([]any)[0].(map[string]any)["id"].(string)
	tx := s.DoWithHeaders(t, http.MethodPost, "/api/v1/portfolios/"+pid+"/transactions", token,
		map[string]string{"Idempotency-Key": uuid.NewString()}, map[string]any{"amount": "1500.00", "operation_type": "CONTRIBUTION"})
	if tx.Status != http.StatusCreated {
		t.Errorf("contribution: %d %s", tx.Status, tx.Body)
	}
	if r := s.Do(t, http.MethodGet, "/api/v1/portfolios/"+pid+"/transactions", token, nil); r.Status != http.StatusOK {
		t.Errorf("history: %d", r.Status)
	}
	rz := s.Do(t, http.MethodGet, "/readyz", "", nil)
	comps, _ := rz.JSON(t)["components"].(map[string]any)
	if rz.Status != http.StatusOK || comps["calculation"] != "down" || comps["postgres"] != "up" {
		t.Errorf("readyz: %d %s", rz.Status, rz.Body)
	}
}

func projectAndTime(t *testing.T, s *testutil.Server, token string) (testutil.Response, time.Duration) {
	t.Helper()
	start := time.Now()
	r := s.Do(t, http.MethodPost, projectionsPath, token, g3Request())
	return r, time.Since(start)
}

func TestRustRefusedGives503(t *testing.T) {
	// testutil по умолчанию указывает CALCULATION_URL на закрытый порт 127.0.0.1:1.
	s := testutil.NewTestServer(t)
	_, token := testutil.MustRegister(t, s)
	r, elapsed := projectAndTime(t, s, token)
	code, _ := r.ErrorCode(t)
	if r.Status != http.StatusServiceUnavailable || code != "CALCULATION_UNAVAILABLE" {
		t.Fatalf("%d %s", r.Status, r.Body)
	}
	if elapsed > 2300*time.Millisecond {
		t.Fatalf("refused took %v", elapsed)
	}
	t.Logf("refused → 503 за %v", elapsed)
	checkIndependentRoutes(t, s, token)
}

func TestRustHangingGives503WithinBudget(t *testing.T) {
	hang := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select { // принимает соединение, но не отвечает (аналог docker compose pause)
		case <-time.After(3 * time.Second): // > бюджета 2 s; дольше не держим, чтобы не тормозить Close
		case <-r.Context().Done():
		}
	}))
	t.Cleanup(hang.Close)
	s := testutil.NewTestServer(t, func(c *config.Config) { c.CalculationURL = hang.URL })
	_, token := testutil.MustRegister(t, s)

	// Пока один прогноз висит, независимые маршруты отвечают.
	done := make(chan struct{})
	var r testutil.Response
	var elapsed time.Duration
	go func() {
		defer close(done)
		r, elapsed = projectAndTime(t, s, token)
	}()
	checkIndependentRoutes(t, s, token)
	<-done

	code, _ := r.ErrorCode(t)
	if r.Status != http.StatusServiceUnavailable || code != "CALCULATION_UNAVAILABLE" {
		t.Fatalf("%d %s", r.Status, r.Body)
	}
	if elapsed < 1900*time.Millisecond || elapsed > 2300*time.Millisecond {
		t.Fatalf("hang → 503 за %v, ожидалось ~2 s", elapsed)
	}
	t.Logf("hang → 503 за %v", elapsed)
}
