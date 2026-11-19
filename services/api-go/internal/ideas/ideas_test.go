package ideas

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"

	"microinvest/api/internal/goals"
	"microinvest/api/internal/httpx"
	"microinvest/api/internal/money"
	"microinvest/api/internal/repository"
)

func mustMarket(t *testing.T) *Market {
	t.Helper()
	m, err := LoadMarket()
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestEmbeddedMarketIsValid(t *testing.T) {
	m := mustMarket(t)
	if m.AsOf == "" || len(m.Sources) == 0 || len(m.Instruments) != 6 {
		t.Fatalf("market: %+v", m)
	}
}

func TestParseMarketRejectsBadData(t *testing.T) {
	cases := map[string]string{
		"unknown field": `{"as_of":"2026-11-17","x":1}`,
		"bad date":      `{"as_of":"17.11.2026","key_rate_percent":"14","sources":[{"title":"a","url":"https://a"}]}`,
		"http source":   `{"as_of":"2026-11-17","key_rate_percent":"14","sources":[{"title":"a","url":"http://a"}]}`,
		"no instrument": `{"as_of":"2026-11-17","key_rate_percent":"14","sources":[{"title":"a","url":"https://a"}],"instruments":[]}`,
	}
	for name, raw := range cases {
		if _, err := parseMarket([]byte(raw)); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
}

func TestHorizonBuckets(t *testing.T) {
	cases := map[int]Horizon{1: Short, 11: Short, 12: Medium, 35: Medium, 36: Long, 83: Long, 84: VeryLong, 600: VeryLong}
	for months, want := range cases {
		if got := HorizonOf(months); got != want {
			t.Errorf("HorizonOf(%d) = %s, want %s", months, got, want)
		}
	}
}

func TestShortHorizonHasNoStocksOrGold(t *testing.T) {
	m := mustMarket(t)
	for _, r := range []Risk{Conservative, Balanced, Aggressive} {
		for _, a := range m.Build(6, r, nil).Allocations {
			if a.Instrument.Code == "stocks" || a.Instrument.Code == "gold" {
				t.Fatalf("%s: short horizon contains %s", r, a.Instrument.Code)
			}
		}
	}
}

func TestStocksShareGrowsWithRiskAndHorizon(t *testing.T) {
	m := mustMarket(t)
	stocks := func(months int, r Risk) int {
		for _, a := range m.Build(months, r, nil).Allocations {
			if a.Instrument.Code == "stocks" {
				return a.SharePercent
			}
		}
		return 0
	}
	for _, months := range []int{24, 60, 120} {
		if !(stocks(months, Conservative) < stocks(months, Balanced) && stocks(months, Balanced) < stocks(months, Aggressive)) {
			t.Errorf("months %d: stocks share must grow with risk", months)
		}
	}
	for _, r := range []Risk{Conservative, Balanced, Aggressive} {
		if !(stocks(6, r) <= stocks(24, r) && stocks(24, r) <= stocks(60, r) && stocks(60, r) <= stocks(120, r)) {
			t.Errorf("%s: stocks share must grow with horizon", r)
		}
	}
}

func TestMonthlySplitSumsExactly(t *testing.T) {
	m := mustMarket(t)
	for _, amount := range []money.Kopecks{1, 3, 99, 150000, 33333, 100000000} {
		for _, months := range []int{6, 24, 60, 120} {
			p := m.Build(months, Balanced, &amount)
			var sum money.Kopecks
			for _, a := range p.Allocations {
				if a.MonthlyAmount == nil || *a.MonthlyAmount < 0 {
					t.Fatalf("bad part %+v", a)
				}
				sum += *a.MonthlyAmount
			}
			if sum != amount {
				t.Fatalf("amount %d months %d: parts sum %d", amount, months, sum)
			}
		}
	}
}

func TestExpectedRateIsWeightedAverage(t *testing.T) {
	m := mustMarket(t)
	// short/conservative: 50 % вклада (12.00) + 50 % денежного рынка (13.00) = 12.50.
	if got := m.Build(6, Conservative, nil).ExpectedRatePercent; got != "12.50" {
		t.Fatalf("rate = %s", got)
	}
	// very_long/aggressive: 10×14.5 + 10×16 + 70×15 + 10×8 = 14.35.
	if got := m.Build(120, Aggressive, nil).ExpectedRatePercent; got != "14.35" {
		t.Fatalf("rate = %s", got)
	}
}

func TestFormatRate(t *testing.T) {
	cases := map[int64]string{0: "0.00", 125000: "12.50", 143549: "14.35", 143550: "14.36", 5: "0.00", 50: "0.01"}
	for in, want := range cases {
		if got := formatRate(in); got != want {
			t.Errorf("formatRate(%d) = %s, want %s", in, got, want)
		}
	}
}

// --- HTTP ---

type fakeGoals struct{ owner, goal uuid.UUID }

func (f fakeGoals) Get(_ context.Context, userID, id uuid.UUID) (goals.Goal, error) {
	if userID == f.owner && id == f.goal {
		return goals.Goal{ID: id, UserID: userID, Title: "Ноутбук", ContributionAmount: 150000, PeriodMonths: 24}, nil
	}
	return goals.Goal{}, repository.ErrNotFound
}

func call(t *testing.T, h *Handler, user uuid.UUID, query string) (*httptest.ResponseRecorder, map[string]any) {
	t.Helper()
	r := httptest.NewRequest(http.MethodGet, "/api/v1/investment-ideas"+query, nil)
	r = r.WithContext(httpx.WithUserID(r.Context(), user))
	w := httptest.NewRecorder()
	h.Get(w, r)
	var body map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("json: %v: %s", err, w.Body.String())
	}
	return w, body
}

func TestHandlerWithGoal(t *testing.T) {
	owner, goal := uuid.New(), uuid.New()
	h := NewHandler(mustMarket(t), fakeGoals{owner, goal})
	w, body := call(t, h, owner, "?goal_id="+goal.String()+"&risk=aggressive")
	if w.Code != http.StatusOK {
		t.Fatalf("status %d: %s", w.Code, w.Body.String())
	}
	if body["horizon_months"].(float64) != 24 || body["monthly_contribution"] != "1500.00" ||
		body["risk_profile"] != "aggressive" || body["learn_course_slug"] != LearnCourseSlug {
		t.Fatalf("body: %v", body)
	}
	if g := body["goal"].(map[string]any); g["title"] != "Ноутбук" {
		t.Fatalf("goal: %v", g)
	}
	allocs := body["allocations"].([]any)
	var sum, share float64
	for _, a := range allocs {
		m := a.(map[string]any)
		amount, err := money.Parse(m["monthly_amount"].(string))
		if err != nil {
			t.Fatal(err)
		}
		sum += float64(amount)
		share += m["share_percent"].(float64)
	}
	if sum != 150000 || share != 100 {
		t.Fatalf("sum %v share %v", sum, share)
	}
	if !strings.Contains(w.Body.String(), "не индивидуальная инвестиционная рекомендация") {
		t.Fatal("no disclaimer")
	}
}

func TestHandlerWithoutGoal(t *testing.T) {
	h := NewHandler(mustMarket(t), fakeGoals{})
	w, body := call(t, h, uuid.New(), "")
	if w.Code != http.StatusOK || body["horizon_months"].(float64) != DefaultMonths || body["risk_profile"] != "balanced" {
		t.Fatalf("%d %v", w.Code, body)
	}
	if body["monthly_contribution"] != nil || body["goal"] != nil {
		t.Fatalf("expected null contribution and goal: %v", body)
	}
	w, body = call(t, h, uuid.New(), "?months=6&risk=conservative")
	if w.Code != http.StatusOK || body["horizon"] != "short" {
		t.Fatalf("%d %v", w.Code, body)
	}
}

func TestHandlerErrors(t *testing.T) {
	owner, goal := uuid.New(), uuid.New()
	h := NewHandler(mustMarket(t), fakeGoals{owner, goal})
	cases := []struct {
		user   uuid.UUID
		query  string
		status int
		field  string
	}{
		{owner, "?risk=yolo", 422, "risk"},
		{owner, "?months=0", 422, "months"},
		{owner, "?months=601", 422, "months"},
		{owner, "?months=012", 422, "months"},
		{owner, "?months=abc", 422, "months"},
		{owner, "?goal_id=not-a-uuid", 422, "goal_id"},
		{uuid.New(), "?goal_id=" + goal.String(), 404, ""}, // чужая цель
		{owner, "?goal_id=" + uuid.NewString(), 404, ""},   // несуществующая
	}
	for _, c := range cases {
		w, body := call(t, h, c.user, c.query)
		if w.Code != c.status {
			t.Errorf("%s: status %d, want %d", c.query, w.Code, c.status)
			continue
		}
		if c.field != "" {
			details, _ := body["error"].(map[string]any)["details"].(map[string]any)
			if details["field"] != c.field {
				t.Errorf("%s: details %v", c.query, details)
			}
		}
	}
}
