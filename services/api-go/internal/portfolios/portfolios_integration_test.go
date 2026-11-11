//go:build integration

package portfolios_test

import (
	"net/http"
	"testing"

	"github.com/google/uuid"

	"microinvest/api/internal/testutil"
)

const portfoliosPath = "/api/v1/portfolios"

// onlyPortfolio возвращает единственный портфель пользователя из GET /portfolios.
func onlyPortfolio(t *testing.T, s *testutil.Server, token string) map[string]any {
	t.Helper()
	resp := s.Do(t, http.MethodGet, portfoliosPath, token, nil)
	if resp.Status != http.StatusOK {
		t.Fatalf("list: %d %s", resp.Status, resp.Body)
	}
	page := resp.JSON(t)
	items := page["items"].([]any)
	if len(items) != 1 || page["has_more"] != false || page["limit"] != float64(20) || page["offset"] != float64(0) {
		t.Fatalf("want exactly one portfolio: %s", resp.Body)
	}
	return items[0].(map[string]any)
}

// insertContribution пишет операцию напрямую в БД (POST /transactions проверяется отдельно).
func insertContribution(t *testing.T, s *testutil.Server, portfolioID, amount string) {
	t.Helper()
	_, err := s.DB.Exec(`INSERT INTO virtual_transactions
		(portfolio_id, user_id, amount, operation_type, idempotency_key, request_hash)
		SELECT p.id, p.user_id, $2::numeric, 'CONTRIBUTION', $3, repeat('a', 64)
		FROM portfolios p WHERE p.id = $1`, portfolioID, amount, uuid.New())
	if err != nil {
		t.Fatal(err)
	}
}

func TestNewUserHasOneEmptyPortfolio(t *testing.T) {
	s := testutil.NewTestServer(t)
	_, token := testutil.MustRegister(t, s)
	p := onlyPortfolio(t, s, token)
	if len(p) != 7 {
		t.Fatalf("unexpected fields: %v", p)
	}
	if p["title"] != "Учебный портфель" || p["base_currency"] != "RUB" || p["total_contributed"] != "0.00" ||
		p["transaction_count"] != float64(0) || p["disclaimer"] != "Все суммы и операции виртуальные" {
		t.Fatalf("unexpected portfolio: %v", p)
	}

	got := s.Do(t, http.MethodGet, portfoliosPath+"/"+p["id"].(string), token, nil)
	if got.Status != http.StatusOK {
		t.Fatalf("get: %d %s", got.Status, got.Body)
	}
	g := got.JSON(t)
	for _, k := range []string{"id", "title", "base_currency", "total_contributed", "transaction_count", "disclaimer", "created_at"} {
		if g[k] != p[k] {
			t.Fatalf("GET {id} differs from list on %s: %v vs %v", k, g[k], p[k])
		}
	}
}

func TestPortfolioAggregate(t *testing.T) {
	s := testutil.NewTestServer(t)
	_, token := testutil.MustRegister(t, s)
	id := onlyPortfolio(t, s, token)["id"].(string)
	insertContribution(t, s, id, "1500.00")
	insertContribution(t, s, id, "3000")
	insertContribution(t, s, id, "0.01")

	p := s.Do(t, http.MethodGet, portfoliosPath+"/"+id, token, nil).JSON(t)
	if p["total_contributed"] != "4500.01" || p["transaction_count"] != float64(3) {
		t.Fatalf("aggregate: %v", p)
	}
	if l := onlyPortfolio(t, s, token); l["total_contributed"] != "4500.01" || l["transaction_count"] != float64(3) {
		t.Fatalf("list aggregate: %v", l)
	}
}

func TestPortfolioIsolation(t *testing.T) {
	s := testutil.NewTestServer(t)
	_, tokenA := testutil.MustRegister(t, s)
	_, tokenB := testutil.MustRegister(t, s)
	idA := onlyPortfolio(t, s, tokenA)["id"].(string)
	insertContribution(t, s, idA, "100.00")

	resp := s.Do(t, http.MethodGet, portfoliosPath+"/"+idA, tokenB, nil)
	if resp.Status != http.StatusNotFound {
		t.Fatalf("B reads A portfolio: %d %s", resp.Status, resp.Body)
	}
	if code, _ := resp.ErrorCode(t); code != "NOT_FOUND" {
		t.Fatalf("code %s", code)
	}
	// Список B — только свой пустой портфель, агрегаты A не просачиваются.
	pB := onlyPortfolio(t, s, tokenB)
	if pB["id"] == idA || pB["total_contributed"] != "0.00" {
		t.Fatalf("B sees data of A: %v", pB)
	}

	if r := s.Do(t, http.MethodGet, portfoliosPath+"/"+uuid.NewString(), tokenA, nil); r.Status != http.StatusNotFound {
		t.Errorf("random uuid: %d", r.Status)
	}
	r := s.Do(t, http.MethodGet, portfoliosPath+"/123", tokenA, nil)
	if _, field := r.ErrorCode(t); r.Status != http.StatusUnprocessableEntity || field != "id" {
		t.Errorf("bad uuid: %d %s", r.Status, r.Body)
	}
	for _, path := range []string{portfoliosPath, portfoliosPath + "/" + idA} {
		if r := s.Do(t, http.MethodGet, path, "", nil); r.Status != http.StatusUnauthorized {
			t.Errorf("%s without token: %d", path, r.Status)
		}
	}
	if r := s.Do(t, http.MethodGet, portfoliosPath+"?limit=0", tokenA, nil); r.Status != http.StatusUnprocessableEntity {
		t.Errorf("limit=0: %d", r.Status)
	}
}
