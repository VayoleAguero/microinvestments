//go:build integration

package goals_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"microinvest/api/internal/testutil"
)

const goalsPath = "/api/v1/goals"

func validGoal() map[string]any {
	return map[string]any{
		"title":               "Резерв на обучение",
		"target_amount":       "120000.00",
		"contribution_amount": "3000.00",
		"period_months":       36,
	}
}

func mustCreate(t *testing.T, s *testutil.Server, token string, body any) map[string]any {
	t.Helper()
	resp := s.Do(t, http.MethodPost, goalsPath, token, body)
	if resp.Status != http.StatusCreated {
		t.Fatalf("create goal: %d %s", resp.Status, resp.Body)
	}
	return resp.JSON(t)
}

func TestGoalCRUD(t *testing.T) {
	s := testutil.NewTestServer(t)
	_, token := testutil.MustRegister(t, s)

	in := validGoal()
	in["title"] = "  Резерв на обучение  "
	in["target_amount"] = "120000"
	created := mustCreate(t, s, token, in)
	if len(created) != 8 {
		t.Fatalf("unexpected fields: %v", created)
	}
	if created["title"] != "Резерв на обучение" || created["target_amount"] != "120000.00" ||
		created["contribution_amount"] != "3000.00" || created["period_months"] != float64(36) {
		t.Fatalf("unexpected goal: %v", created)
	}
	if _, err := uuid.Parse(created["user_id"].(string)); err != nil {
		t.Fatalf("user_id: %v", err)
	}
	if _, err := time.Parse(time.RFC3339, created["created_at"].(string)); err != nil {
		t.Fatalf("created_at: %v", err)
	}
	id := created["id"].(string)

	got := s.Do(t, http.MethodGet, goalsPath+"/"+id, token, nil)
	if got.Status != http.StatusOK || got.JSON(t)["title"] != "Резерв на обучение" {
		t.Fatalf("get: %d %s", got.Status, got.Body)
	}

	var updatedBefore time.Time
	if err := s.DB.QueryRow(`SELECT updated_at FROM goals WHERE id = $1`, id).Scan(&updatedBefore); err != nil {
		t.Fatal(err)
	}

	patched := s.Do(t, http.MethodPatch, goalsPath+"/"+id, token, map[string]any{"title": "Резерв на магистратуру"})
	if patched.Status != http.StatusOK {
		t.Fatalf("patch: %d %s", patched.Status, patched.Body)
	}
	p := patched.JSON(t)
	if p["title"] != "Резерв на магистратуру" || p["target_amount"] != "120000.00" ||
		p["contribution_amount"] != "3000.00" || p["period_months"] != float64(36) || p["created_at"] != created["created_at"] {
		t.Fatalf("partial patch changed other fields: %v", p)
	}
	var updatedAfter time.Time
	if err := s.DB.QueryRow(`SELECT updated_at FROM goals WHERE id = $1`, id).Scan(&updatedAfter); err != nil {
		t.Fatal(err)
	}
	if !updatedAfter.After(updatedBefore) {
		t.Fatalf("updated_at did not grow: %v -> %v", updatedBefore, updatedAfter)
	}

	p2 := s.Do(t, http.MethodPatch, goalsPath+"/"+id, token, map[string]any{"period_months": 48, "contribution_amount": "2500.5"}).JSON(t)
	if p2["period_months"] != float64(48) || p2["contribution_amount"] != "2500.50" || p2["title"] != "Резерв на магистратуру" {
		t.Fatalf("second patch: %v", p2)
	}
}

func TestGoalValidation(t *testing.T) {
	s := testutil.NewTestServer(t)
	_, token := testutil.MustRegister(t, s)

	with := func(k string, v any) map[string]any {
		g := validGoal()
		if v == nil {
			delete(g, k)
		} else {
			g[k] = v
		}
		return g
	}
	cases := []struct {
		name   string
		body   any
		status int
		field  string
	}{
		{"no title", with("title", nil), 422, "title"},
		{"blank title", with("title", "   "), 422, "title"},
		{"long title", with("title", strings.Repeat("я", 101)), 422, "title"},
		{"control char", with("title", "a\u0000b"), 422, "title"},
		{"target as number", with("target_amount", 120000), 422, "target_amount"},
		{"target too small", with("target_amount", "0.99"), 422, "target_amount"},
		{"target too big", with("target_amount", "1000000000.01"), 422, "target_amount"},
		{"target 3 decimals", with("target_amount", "1.234"), 422, "target_amount"},
		{"target leading zero", with("target_amount", "01.00"), 422, "target_amount"},
		{"contribution zero", with("contribution_amount", "0.00"), 422, "contribution_amount"},
		{"contribution too big", with("contribution_amount", "1000000.01"), 422, "contribution_amount"},
		{"contribution negative", with("contribution_amount", "-1"), 422, "contribution_amount"},
		{"no period", with("period_months", nil), 422, "period_months"},
		{"period 0", with("period_months", 0), 422, "period_months"},
		{"period 601", with("period_months", 601), 422, "period_months"},
		{"period as string", with("period_months", "36"), 422, "period_months"},
		{"period fractional", with("period_months", 1.5), 422, "period_months"},
		{"unknown field", with("user_id", uuid.NewString()), 422, "user_id"},
		{"malformed json", `{"title":`, 400, ""},
	}
	for _, c := range cases {
		resp := s.Do(t, http.MethodPost, goalsPath, token, c.body)
		if resp.Status != c.status {
			t.Errorf("%s: status %d, want %d: %s", c.name, resp.Status, c.status, resp.Body)
			continue
		}
		if code, field := resp.ErrorCode(t); code != "VALIDATION_ERROR" || field != c.field {
			t.Errorf("%s: code=%s field=%q, want field %q", c.name, code, field, c.field)
		}
	}

	// Ни один невалидный запрос не создал цель.
	if items := s.Do(t, http.MethodGet, goalsPath, token, nil).JSON(t)["items"].([]any); len(items) != 0 {
		t.Fatalf("invalid requests created goals: %v", items)
	}
	// Граница: ровно 100 символов (кириллица) допустимо.
	if resp := s.Do(t, http.MethodPost, goalsPath, token, with("title", strings.Repeat("я", 100))); resp.Status != http.StatusCreated {
		t.Fatalf("100-rune title: %d %s", resp.Status, resp.Body)
	}
}

func TestGoalPatchValidation(t *testing.T) {
	s := testutil.NewTestServer(t)
	_, token := testutil.MustRegister(t, s)
	id := mustCreate(t, s, token, validGoal())["id"].(string)

	cases := []struct {
		name  string
		body  string
		field string
	}{
		{"empty object", `{}`, "body"},
		{"null title", `{"title":null}`, "title"},
		{"null period", `{"period_months":null}`, "period_months"},
		{"blank title", `{"title":"  "}`, "title"},
		{"number amount", `{"target_amount":5000}`, "target_amount"},
		{"bad amount", `{"contribution_amount":"0"}`, "contribution_amount"},
		{"period string", `{"period_months":"12"}`, "period_months"},
		{"unknown field", `{"user_id":"x"}`, "user_id"},
	}
	for _, c := range cases {
		resp := s.Do(t, http.MethodPatch, goalsPath+"/"+id, token, c.body)
		if resp.Status != http.StatusUnprocessableEntity {
			t.Errorf("%s: status %d: %s", c.name, resp.Status, resp.Body)
			continue
		}
		if _, field := resp.ErrorCode(t); field != c.field {
			t.Errorf("%s: field %q, want %q", c.name, field, c.field)
		}
	}
	// Ни один неуспешный PATCH не изменил цель.
	g := s.Do(t, http.MethodGet, goalsPath+"/"+id, token, nil).JSON(t)
	if g["title"] != "Резерв на обучение" || g["target_amount"] != "120000.00" || g["period_months"] != float64(36) {
		t.Fatalf("goal changed by invalid patch: %v", g)
	}
}

func TestGoalIsolationAndNotFound(t *testing.T) {
	s := testutil.NewTestServer(t)
	_, tokenA := testutil.MustRegister(t, s)
	_, tokenB := testutil.MustRegister(t, s)
	idA := mustCreate(t, s, tokenA, validGoal())["id"].(string)

	for _, r := range []struct {
		method string
		body   any
	}{{http.MethodGet, nil}, {http.MethodPatch, map[string]any{"title": "взлом"}}} {
		resp := s.Do(t, r.method, goalsPath+"/"+idA, tokenB, r.body)
		if resp.Status != http.StatusNotFound {
			t.Errorf("B %s goal of A: %d %s", r.method, resp.Status, resp.Body)
		} else if code, _ := resp.ErrorCode(t); code != "NOT_FOUND" {
			t.Errorf("code %s", code)
		}
	}
	listB := s.Do(t, http.MethodGet, goalsPath, tokenB, nil).JSON(t)
	if items := listB["items"].([]any); len(items) != 0 {
		t.Fatalf("B sees goals: %v", items)
	}
	if g := s.Do(t, http.MethodGet, goalsPath+"/"+idA, tokenA, nil).JSON(t); g["title"] != "Резерв на обучение" {
		t.Fatalf("goal of A was modified: %v", g)
	}

	// Несуществующий UUID — 404, невалидный — 422 с именем параметра.
	if resp := s.Do(t, http.MethodGet, goalsPath+"/"+uuid.NewString(), tokenA, nil); resp.Status != http.StatusNotFound {
		t.Errorf("random uuid: %d", resp.Status)
	}
	resp := s.Do(t, http.MethodGet, goalsPath+"/not-a-uuid", tokenA, nil)
	if _, field := resp.ErrorCode(t); resp.Status != http.StatusUnprocessableEntity || field != "id" {
		t.Errorf("bad uuid: %d %s", resp.Status, resp.Body)
	}

	// Без токена — 401 и никакой записи.
	var before, after int
	_ = s.DB.QueryRow(`SELECT count(*) FROM goals`).Scan(&before)
	if resp := s.Do(t, http.MethodPost, goalsPath, "", validGoal()); resp.Status != http.StatusUnauthorized {
		t.Errorf("no token: %d", resp.Status)
	}
	_ = s.DB.QueryRow(`SELECT count(*) FROM goals`).Scan(&after)
	if before != after {
		t.Fatalf("goal inserted without auth")
	}
}

func TestGoalListPagination(t *testing.T) {
	s := testutil.NewTestServer(t)
	_, token := testutil.MustRegister(t, s)
	const n = 5
	for i := 0; i < n; i++ {
		g := validGoal()
		g["title"] = fmt.Sprintf("Цель %d", i)
		mustCreate(t, s, token, g)
	}

	seen := map[string]bool{}
	var order []string
	for offset := 0; ; offset += 2 {
		resp := s.Do(t, http.MethodGet, fmt.Sprintf("%s?limit=2&offset=%d", goalsPath, offset), token, nil)
		if resp.Status != http.StatusOK {
			t.Fatalf("list: %d %s", resp.Status, resp.Body)
		}
		page := resp.JSON(t)
		if page["limit"] != float64(2) || page["offset"] != float64(offset) {
			t.Fatalf("page meta: %v", page)
		}
		for _, it := range page["items"].([]any) {
			g := it.(map[string]any)
			id := g["id"].(string)
			if seen[id] {
				t.Fatalf("duplicate %s", id)
			}
			seen[id] = true
			order = append(order, g["title"].(string))
		}
		if page["has_more"] != true {
			break
		}
	}
	if len(seen) != n {
		t.Fatalf("got %d goals, want %d", len(seen), n)
	}
	// Порядок created_at DESC: последняя созданная — первой.
	if order[0] != "Цель 4" || order[n-1] != "Цель 0" {
		t.Fatalf("order: %v", order)
	}
	for _, q := range []string{"limit=0", "limit=101", "limit=abc", "offset=-1"} {
		if resp := s.Do(t, http.MethodGet, goalsPath+"?"+q, token, nil); resp.Status != http.StatusUnprocessableEntity {
			t.Errorf("%s: %d", q, resp.Status)
		}
	}
}

func TestGoalTitleSQLInjectionStoredAsText(t *testing.T) {
	s := testutil.NewTestServer(t)
	_, token := testutil.MustRegister(t, s)
	evil := `'; DROP TABLE goals;--`
	g := validGoal()
	g["title"] = evil
	created := mustCreate(t, s, token, g)
	if created["title"] != evil {
		t.Fatalf("title = %v", created["title"])
	}
	var exists bool
	if err := s.DB.QueryRow(`SELECT to_regclass('public.goals') IS NOT NULL`).Scan(&exists); err != nil || !exists {
		t.Fatalf("goals table missing: %v", err)
	}
	got := s.Do(t, http.MethodGet, goalsPath+"/"+created["id"].(string), token, nil).JSON(t)
	if got["title"] != evil {
		t.Fatalf("stored title = %v", got["title"])
	}
}
