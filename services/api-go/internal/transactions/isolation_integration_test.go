//go:build integration

package transactions_test

import (
	"net/http"
	"testing"

	"github.com/google/uuid"

	"microinvest/api/internal/testutil"
)

// TestTwoUsersIsolation — сводная проверка IDOR (§8.5): пользователь B не видит и не меняет
// ничего из ресурсов A; все попытки — 404 без изменения данных.
func TestTwoUsersIsolation(t *testing.T) {
	s := testutil.NewTestServer(t)
	_, tokenA := testutil.MustRegister(t, s)
	_, tokenB := testutil.MustRegister(t, s)
	pidA := portfolioOf(t, s, tokenA)

	goal := s.Do(t, http.MethodPost, "/api/v1/goals", tokenA, map[string]any{
		"title": "Цель A", "target_amount": "1000.00", "contribution_amount": "100.00", "period_months": 10,
	})
	if goal.Status != http.StatusCreated {
		t.Fatalf("goal: %d %s", goal.Status, goal.Body)
	}
	goalA := goal.JSON(t)["id"].(string)
	keyA := uuid.NewString()
	if r := post(t, s, tokenA, pidA, keyA, contribution("250.00")); r.Status != http.StatusCreated {
		t.Fatalf("contribution A: %d %s", r.Status, r.Body)
	}

	attempts := []struct {
		name   string
		method string
		path   string
		key    string
		body   any
	}{
		{"get goal", http.MethodGet, "/api/v1/goals/" + goalA, "", nil},
		{"patch goal", http.MethodPatch, "/api/v1/goals/" + goalA, "", map[string]any{"title": "чужая"}},
		{"get portfolio", http.MethodGet, "/api/v1/portfolios/" + pidA, "", nil},
		{"list transactions", http.MethodGet, txPath(pidA), "", nil},
		{"post transaction", http.MethodPost, txPath(pidA), uuid.NewString(), contribution("1.00")},
		// Ключ A, тело A — всё равно 404: владение проверяется раньше идемпотентности.
		{"replay A key", http.MethodPost, txPath(pidA), keyA, contribution("250.00")},
	}
	for _, a := range attempts {
		var h map[string]string
		if a.key != "" {
			h = map[string]string{"Idempotency-Key": a.key}
		}
		r := s.DoWithHeaders(t, a.method, a.path, tokenB, h, a.body)
		if r.Status != http.StatusNotFound {
			t.Errorf("B %s: %d %s", a.name, r.Status, r.Body)
			continue
		}
		if code, _ := r.ErrorCode(t); code != "NOT_FOUND" {
			t.Errorf("B %s: code %s", a.name, code)
		}
	}

	if n := txCount(t, s, pidA); n != 1 {
		t.Fatalf("A rows = %d, want 1", n)
	}
	if total := portfolioTotal(t, s, tokenA, pidA); total != "250.00" {
		t.Fatalf("A total = %s", total)
	}
	if g := s.Do(t, http.MethodGet, "/api/v1/goals/"+goalA, tokenA, nil).JSON(t); g["title"] != "Цель A" {
		t.Fatalf("goal A changed: %v", g)
	}
	// Ни в одной таблице не появилось данных B, кроме его портфеля.
	var bTx, bGoals int
	pidB := portfolioOf(t, s, tokenB)
	if err := s.DB.QueryRow(`SELECT (SELECT count(*) FROM virtual_transactions WHERE user_id = p.user_id),
		(SELECT count(*) FROM goals WHERE user_id = p.user_id) FROM portfolios p WHERE p.id = $1`, pidB).Scan(&bTx, &bGoals); err != nil {
		t.Fatal(err)
	}
	if bTx != 0 || bGoals != 0 {
		t.Fatalf("B has tx=%d goals=%d", bTx, bGoals)
	}
}

// TestInjectionLikeInputs — строки в стиле SQL-инъекции в путях и заголовках дают 4xx,
// схема остаётся целой.
func TestInjectionLikeInputs(t *testing.T) {
	s := testutil.NewTestServer(t)
	_, token := testutil.MustRegister(t, s)
	pid := portfolioOf(t, s, token)

	evil := "1%27%20OR%20%271%27%3D%271"
	for _, path := range []string{"/api/v1/goals/" + evil, "/api/v1/portfolios/" + evil, txPath(evil)} {
		if r := s.Do(t, http.MethodGet, path, token, nil); r.Status != http.StatusUnprocessableEntity {
			t.Errorf("%s: %d", path, r.Status)
		}
	}
	r := post(t, s, token, pid, "'; DROP TABLE virtual_transactions;--", contribution("1.00"))
	if r.Status != http.StatusUnprocessableEntity {
		t.Errorf("evil key: %d", r.Status)
	}
	r = post(t, s, token, pid, uuid.NewString(), contribution("1.00'; DROP TABLE portfolios;--"))
	if r.Status != http.StatusUnprocessableEntity {
		t.Errorf("evil amount: %d", r.Status)
	}
	var tables int
	if err := s.DB.QueryRow(`SELECT count(*) FROM pg_tables WHERE schemaname = 'public'
		AND tablename IN ('goals', 'portfolios', 'virtual_transactions')`).Scan(&tables); err != nil || tables != 3 {
		t.Fatalf("tables = %d, %v", tables, err)
	}
}
