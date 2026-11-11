package calculation

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
)

// g2 — golden 2: P0=1000, C=0, n=12, ставка 0 → 13 точек по 1000.00.
var g2 = Input{InitialAmount: 100000, PeriodicContribution: 0, Months: 12, AnnualRate: 0}

func g2Response() map[string]any {
	points := make([]any, 0, 13)
	for m := 0; m <= 12; m++ {
		points = append(points, map[string]any{"month": m, "total_contributed": "1000.00", "estimated_value": "1000.00"})
	}
	return map[string]any{
		"initial_amount": "1000.00", "periodic_contribution": "0.00", "months": 12, "annual_rate_percent": "0.0000",
		"total_contributed": "1000.00", "estimated_final_value": "1000.00", "points": points,
	}
}

func g3Map(t *testing.T) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(g3Response), &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func point(m map[string]any, i int) map[string]any { return m["points"].([]any)[i].(map[string]any) }

func TestVerifyAcceptsGolden(t *testing.T) {
	c := fakeRust(t, respond(200, mustJSON(t, g2Response())))
	f, err := c.Calculate(context.Background(), g2)
	if err != nil || len(f.Points) != 13 || f.EstimatedFinalValue != 100000 {
		t.Fatalf("g2: %+v, %v", f, err)
	}
}

func TestVerifyRejectsContractViolations(t *testing.T) {
	type mut func(m map[string]any)
	cases := []struct {
		name  string
		in    Input
		base  func(*testing.T) map[string]any
		mut   mut
		check string
	}{
		{"12 points instead of 13", g2, func(*testing.T) map[string]any { return g2Response() }, func(m map[string]any) {
			m["points"] = m["points"].([]any)[:12]
		}, "points_count"},
		{"14 points", g2, func(*testing.T) map[string]any { return g2Response() }, func(m map[string]any) {
			m["points"] = append(m["points"].([]any), map[string]any{"month": 13, "total_contributed": "1000.00", "estimated_value": "1000.00"})
		}, "points_count"},
		{"months out of order", g2, func(*testing.T) map[string]any { return g2Response() }, func(m map[string]any) {
			p := m["points"].([]any)
			p[3], p[4] = p[4], p[3]
		}, "points_order"},
		{"number instead of string", g3, g3Map, func(m map[string]any) { m["estimated_final_value"] = 201.0 }, "decode"},
		{"point value as number", g3, g3Map, func(m map[string]any) { point(m, 1)["estimated_value"] = 201 }, "decode"},
		{"months as string", g3, g3Map, func(m map[string]any) { m["months"] = "1" }, "decode"},
		{"unknown field", g3, g3Map, func(m map[string]any) { m["user_id"] = "x" }, "decode"},
		{"unknown point field", g3, g3Map, func(m map[string]any) { point(m, 0)["extra"] = 1 }, "decode"},
		{"missing points", g3, g3Map, func(m map[string]any) { delete(m, "points") }, "points_count"},
		{"missing final value", g3, g3Map, func(m map[string]any) { delete(m, "estimated_final_value") }, "estimated_final_value_format"},
		{"three decimals", g3, g3Map, func(m map[string]any) { point(m, 1)["estimated_value"] = "201.000" }, "point_estimated_value_format"},
		{"negative value", g3, g3Map, func(m map[string]any) { point(m, 1)["estimated_value"] = "-1.00" }, "point_estimated_value_format"},
		{"total != P0+n*C", g3, g3Map, func(m map[string]any) {
			point(m, 1)["total_contributed"] = "200.01"
			m["total_contributed"] = "200.01"
		}, "total_contributed_mismatch"},
		{"point0 value != P0", g3, g3Map, func(m map[string]any) { point(m, 0)["estimated_value"] = "100.01" }, "point0_estimated_value"},
		{"final != last point", g3, g3Map, func(m map[string]any) { m["estimated_final_value"] = "202.00" }, "estimated_final_value_final"},
		{"total != last point", g2, func(*testing.T) map[string]any { return g2Response() }, func(m map[string]any) {
			m["total_contributed"] = "999.00"
		}, "total_contributed_final"},
		{"echo initial", g3, g3Map, func(m map[string]any) { m["initial_amount"] = "100.01" }, "echo_initial_amount"},
		{"echo contribution", g3, g3Map, func(m map[string]any) { m["periodic_contribution"] = "100" }, "echo_periodic_contribution"},
		{"echo months", g3, g3Map, func(m map[string]any) { m["months"] = 2 }, "echo_months"},
		{"echo rate", g3, g3Map, func(m map[string]any) { m["annual_rate_percent"] = "12.00" }, "echo_annual_rate_percent"},
		{"zero rate invariant", g2, func(*testing.T) map[string]any { return g2Response() }, func(m map[string]any) {
			point(m, 5)["estimated_value"] = "1000.01"
		}, "zero_rate_invariant"},
	}
	for _, cs := range cases {
		m := cs.base(t)
		cs.mut(m)
		c := fakeRust(t, respond(200, mustJSON(t, m)))
		_, err := c.Calculate(context.Background(), cs.in)
		if !errors.Is(err, ErrBadGateway) {
			t.Errorf("%s: want ErrBadGateway, got %v", cs.name, err)
			continue
		}
		if check, _ := ViolatedCheck(err); check != cs.check {
			t.Errorf("%s: check %q, want %q", cs.name, check, cs.check)
		}
	}
}

func TestVerifyRejectsRawBodies(t *testing.T) {
	big := `{"initial_amount":"` + strings.Repeat("1", 1<<20) + `"}`
	cases := map[string]struct {
		body, ct, check string
	}{
		"broken json":    {`{"broken`, "application/json", "decode"},
		"trailing data":  {g3Response + `{}`, "application/json", "decode"},
		"array":          {`[]`, "application/json", "decode"},
		"empty":          {``, "application/json", "decode"},
		"1 MiB":          {big, "application/json", "response_too_large"},
		"text/plain":     {g3Response, "text/plain", "content_type"},
		"no contenttype": {g3Response, "", "content_type"},
	}
	for name, cs := range cases {
		c := fakeRust(t, func(w http.ResponseWriter, _ *http.Request) {
			if cs.ct != "" {
				w.Header().Set("Content-Type", cs.ct)
			} else {
				w.Header()["Content-Type"] = nil // запретить автоопределение типа
			}
			w.WriteHeader(200)
			_, _ = io.WriteString(w, cs.body)
		})
		_, err := c.Calculate(context.Background(), g3)
		check, _ := ViolatedCheck(err)
		if !errors.Is(err, ErrBadGateway) || check != cs.check {
			t.Errorf("%s: err=%v check=%q, want %q", name, err, check, cs.check)
		}
	}
}

func TestVerifyMaxHorizon(t *testing.T) {
	// 601 точка, максимальные суммы при нулевой ставке (golden 9): сверка в копейках без переполнения.
	in := Input{InitialAmount: 1_000_000_000_00, PeriodicContribution: 1_000_000_00, Months: 600}
	points := make([]any, 0, 601)
	for m := 0; m <= 600; m++ {
		v := fmt.Sprintf("%d.00", 1_000_000_000+m*1_000_000)
		points = append(points, map[string]any{"month": m, "total_contributed": v, "estimated_value": v})
	}
	resp := map[string]any{"initial_amount": "1000000000.00", "periodic_contribution": "1000000.00", "months": 600,
		"annual_rate_percent": "0.0000", "total_contributed": "1600000000.00", "estimated_final_value": "1600000000.00", "points": points}
	c := fakeRust(t, respond(200, mustJSON(t, resp)))
	f, err := c.Calculate(context.Background(), in)
	if err != nil || len(f.Points) != 601 || f.TotalContributed.String() != "1600000000.00" {
		t.Fatalf("max horizon: %v", err)
	}
}
