package projections

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/uuid"

	"microinvest/api/internal/calculation"
	"microinvest/api/internal/httpx"
	"microinvest/api/internal/money"
)

// goldenPath — общие golden-кейсы Rust (P2) и Go (P5), мастер-план §7.3.
var goldenPath = filepath.Join("..", "..", "..", "..", "contracts", "fixtures", "projection_golden.json")

// GoldenCase — кейс fixture; input хранится как есть (числа/строки/null), чтобы проверять разбор.
type GoldenCase struct {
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
	ExpectStatus int    `json:"expect_status"`
	ExpectCode   string `json:"expect_code"`
}

// Golden — содержимое fixture.
type Golden struct {
	Valid      []GoldenCase `json:"valid"`
	OutOfRange []GoldenCase `json:"out_of_range"`
	Invalid    []GoldenCase `json:"invalid"`
}

func loadGolden(t *testing.T) Golden {
	t.Helper()
	raw, err := os.ReadFile(goldenPath)
	if err != nil {
		t.Fatalf("read golden fixture: %v", err)
	}
	var g Golden
	if err := json.Unmarshal(raw, &g); err != nil {
		t.Fatalf("parse golden fixture: %v", err)
	}
	if len(g.Valid) < 10 || len(g.Invalid) < 20 || len(g.OutOfRange) < 1 {
		t.Fatalf("fixture looks truncated: %d/%d/%d", len(g.Valid), len(g.Invalid), len(g.OutOfRange))
	}
	return g
}

// recordingCalc запоминает вход Rust и отвечает «как Rust» только суммой взносов.
type recordingCalc struct {
	got   *calculation.Input
	calls int
}

func (r *recordingCalc) Calculate(_ context.Context, in calculation.Input) (calculation.Forecast, error) {
	r.calls++
	r.got = &in
	return calculation.Forecast{Input: in}, nil
}

func callHandler(t *testing.T, calc Calculator, body []byte) *httptest.ResponseRecorder {
	t.Helper()
	h := NewHandler(NewService(calc, fakeGoals{}))
	req := httptest.NewRequest(http.MethodPost, "/api/v1/projections", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req = req.WithContext(httpx.WithUserID(req.Context(), uuid.New()))
	rec := httptest.NewRecorder()
	h.Create(rec, req)
	return rec
}

// TestGoldenGoSide: каждый допустимый кейс проходит валидацию Go, нормализуется в те же
// эхо-значения, что ожидаются от Rust, и сумма взносов P0+n·C, посчитанная Go в копейках,
// совпадает с expect.total_contributed. Каждый недопустимый кейс отклоняется Go с 4xx
// и ожидаемым полем — до обращения к Rust.
func TestGoldenGoSide(t *testing.T) {
	g := loadGolden(t)
	for _, c := range append(append([]GoldenCase{}, g.Valid...), g.OutOfRange...) {
		calc := &recordingCalc{}
		rec := callHandler(t, calc, c.Input)
		if rec.Code != http.StatusOK || calc.got == nil {
			t.Errorf("%s: Go rejected valid input: %d %s", c.Name, rec.Code, rec.Body)
			continue
		}
		in := *calc.got
		if c.Expect.InitialAmount != "" {
			if in.InitialAmount.String() != c.Expect.InitialAmount || in.PeriodicContribution.String() != c.Expect.PeriodicContribution ||
				in.Months != c.Expect.Months || in.AnnualRate.String() != c.Expect.AnnualRatePercent {
				t.Errorf("%s: normalized input %+v differs from expected echo", c.Name, in)
			}
			total := in.InitialAmount + money.Kopecks(in.Months)*in.PeriodicContribution
			if total.String() != c.Expect.TotalContributed {
				t.Errorf("%s: P0+n*C = %s, want %s", c.Name, total, c.Expect.TotalContributed)
			}
		}
	}
	for _, c := range g.Invalid {
		calc := &recordingCalc{}
		rec := callHandler(t, calc, c.Input)
		var body struct {
			Error struct {
				Code    string `json:"code"`
				Details struct {
					Field string `json:"field"`
				} `json:"details"`
			} `json:"error"`
		}
		_ = json.Unmarshal(rec.Body.Bytes(), &body)
		if rec.Code != http.StatusUnprocessableEntity || body.Error.Code != "VALIDATION_ERROR" || body.Error.Details.Field != c.Field {
			t.Errorf("%s: %d %s, want 422 on %s", c.Name, rec.Code, rec.Body, c.Field)
		}
		if calc.calls != 0 {
			t.Errorf("%s: Rust called for invalid input", c.Name)
		}
	}
}
