//go:build integration

package ideas_test

import (
	"net/http"
	"testing"

	"microinvest/api/internal/testutil"
)

const ideasPath = "/api/v1/investment-ideas"

// Подсказка по своей цели: срок и взнос из цели; чужая цель → 404 без данных владельца;
// без токена → 401. Rust не нужен: тест не зависит от расчётного сервиса.
func TestInvestmentIdeasForGoalAndIsolation(t *testing.T) {
	s := testutil.NewTestServer(t)
	_, owner := testutil.MustRegister(t, s)
	_, stranger := testutil.MustRegister(t, s)

	created := s.Do(t, http.MethodPost, "/api/v1/goals", owner, map[string]any{
		"title": "Первый взнос за квартиру", "target_amount": "900000.00",
		"contribution_amount": "10000.00", "period_months": 96,
	})
	if created.Status != http.StatusCreated {
		t.Fatalf("create goal: %d %s", created.Status, created.Body)
	}
	goalID := created.JSON(t)["id"].(string)

	resp := s.Do(t, http.MethodGet, ideasPath+"?goal_id="+goalID+"&risk=conservative", owner, nil)
	if resp.Status != http.StatusOK {
		t.Fatalf("ideas: %d %s", resp.Status, resp.Body)
	}
	body := resp.JSON(t)
	if body["horizon"] != "very_long" || body["monthly_contribution"] != "10000.00" || body["risk_profile"] != "conservative" {
		t.Fatalf("ideas: %v", body)
	}
	testutil.AssertNoForbiddenKeys(t, resp.Body)

	foreign := s.Do(t, http.MethodGet, ideasPath+"?goal_id="+goalID, stranger, nil)
	if code, _ := foreign.ErrorCode(t); foreign.Status != http.StatusNotFound || code != "NOT_FOUND" {
		t.Fatalf("foreign goal: %d %s", foreign.Status, foreign.Body)
	}

	if anon := s.Do(t, http.MethodGet, ideasPath, "", nil); anon.Status != http.StatusUnauthorized {
		t.Fatalf("anonymous: %d", anon.Status)
	}
}
