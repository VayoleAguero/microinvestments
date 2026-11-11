//go:build integration

package projections_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"microinvest/api/internal/config"
	"microinvest/api/internal/testutil"
)

type goldenCase struct {
	Name   string          `json:"name"`
	Input  json.RawMessage `json:"input"`
	Field  string          `json:"field"`
	Expect struct {
		InitialAmount        string  `json:"initial_amount"`
		PeriodicContribution string  `json:"periodic_contribution"`
		Months               int     `json:"months"`
		AnnualRatePercent    string  `json:"annual_rate_percent"`
		TotalContributed     string  `json:"total_contributed"`
		EstimatedFinalValue  *string `json:"estimated_final_value"`
		PointsCount          int     `json:"points_count"`
		Points               [][]any `json:"points"`
	} `json:"expect"`
	ExpectCode string `json:"expect_code"`
}

func loadGoldenFixture(t *testing.T) (valid, outOfRange, invalid []goldenCase) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "contracts", "fixtures", "projection_golden.json"))
	if err != nil {
		t.Fatal(err)
	}
	var g struct {
		Valid      []goldenCase `json:"valid"`
		OutOfRange []goldenCase `json:"out_of_range"`
		Invalid    []goldenCase `json:"invalid"`
	}
	if err := json.Unmarshal(raw, &g); err != nil {
		t.Fatal(err)
	}
	return g.Valid, g.OutOfRange, g.Invalid
}

// TestGoldenEndToEnd: POST /api/v1/projections через Go → живой Rust (compose.test.yaml)
// для каждого golden-кейса §7.3 полностью совпадает с ожиданием fixture.
func TestGoldenEndToEnd(t *testing.T) {
	calcURL := testutil.CalculationURL(t)
	s := testutil.NewTestServer(t, func(c *config.Config) { c.CalculationURL = calcURL })
	_, token := testutil.MustRegister(t, s)
	valid, outOfRange, invalid := loadGoldenFixture(t)

	for _, c := range valid {
		r := s.Do(t, http.MethodPost, projectionsPath, token, []byte(c.Input))
		if r.Status != http.StatusOK {
			t.Errorf("%s: %d %s", c.Name, r.Status, r.Body)
			continue
		}
		var got struct {
			InitialAmount        string `json:"initial_amount"`
			PeriodicContribution string `json:"periodic_contribution"`
			Months               int    `json:"months"`
			AnnualRatePercent    string `json:"annual_rate_percent"`
			TotalContributed     string `json:"total_contributed"`
			EstimatedFinalValue  string `json:"estimated_final_value"`
			Points               []struct {
				Month            int    `json:"month"`
				TotalContributed string `json:"total_contributed"`
				EstimatedValue   string `json:"estimated_value"`
			} `json:"points"`
			Disclaimer string `json:"disclaimer"`
		}
		if err := json.Unmarshal(r.Body, &got); err != nil {
			t.Fatal(err)
		}
		e := c.Expect
		if got.InitialAmount != e.InitialAmount || got.PeriodicContribution != e.PeriodicContribution || got.Months != e.Months ||
			got.AnnualRatePercent != e.AnnualRatePercent || got.TotalContributed != e.TotalContributed ||
			len(got.Points) != e.PointsCount || got.Disclaimer == "" {
			t.Errorf("%s: header mismatch: %s", c.Name, r.Body)
			continue
		}
		if e.EstimatedFinalValue != nil && got.EstimatedFinalValue != *e.EstimatedFinalValue {
			t.Errorf("%s: estimated_final_value %s, want %s", c.Name, got.EstimatedFinalValue, *e.EstimatedFinalValue)
		}
		for i, p := range e.Points {
			gp := got.Points[i]
			want := fmt.Sprintf("%v %v %v", p[0], p[1], p[2])
			if have := fmt.Sprintf("%d %s %s", gp.Month, gp.TotalContributed, gp.EstimatedValue); have != want {
				t.Errorf("%s: point %d = %s, want %s", c.Name, i, have, want)
			}
		}
	}
	for _, c := range outOfRange {
		r := s.Do(t, http.MethodPost, projectionsPath, token, []byte(c.Input))
		if code, _ := r.ErrorCode(t); r.Status != http.StatusUnprocessableEntity || code != c.ExpectCode {
			t.Errorf("%s: %d %s", c.Name, r.Status, r.Body)
		}
	}
	for _, c := range invalid {
		r := s.Do(t, http.MethodPost, projectionsPath, token, []byte(c.Input))
		if code, field := r.ErrorCode(t); r.Status != http.StatusUnprocessableEntity || code != "VALIDATION_ERROR" || field != c.Field {
			t.Errorf("%s: %d %s", c.Name, r.Status, r.Body)
		}
	}
}

// TestGoldenDeterministic: одинаковый вход даёт побайтно одинаковый ответ (§7.3 п.9).
func TestGoldenDeterministic(t *testing.T) {
	calcURL := testutil.CalculationURL(t)
	s := testutil.NewTestServer(t, func(c *config.Config) { c.CalculationURL = calcURL })
	_, token := testutil.MustRegister(t, s)
	body := `{"initial_amount":"1500.00","periodic_contribution":"3000.00","months":36,"annual_rate_percent":"6.0000"}`
	first := s.Do(t, http.MethodPost, projectionsPath, token, body)
	if first.Status != http.StatusOK {
		t.Fatalf("%d %s", first.Status, first.Body)
	}
	for i := 0; i < 3; i++ {
		if again := s.Do(t, http.MethodPost, projectionsPath, token, body); string(again.Body) != string(first.Body) {
			t.Fatalf("response differs on repeat %d", i)
		}
	}
}
