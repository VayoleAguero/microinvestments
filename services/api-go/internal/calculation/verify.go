package calculation

import (
	"fmt"

	"microinvest/api/internal/money"
)

// verify строго проверяет ответ Rust против отправленного входа и преобразует его в Forecast.
// Любое нарушение — ErrBadGateway с именем проверки; частичного успеха не бывает.
//
//  1. эхо-поля равны отправленным (Go отправляет уже нормализованные строки);
//  2. ровно months+1 точек, points[i].month == i;
//  3. все суммы — MoneyOut (ровно 2 знака, без знака минус — значит, ≥ 0);
//  4. points[0] = (0, P0, P0);
//  5. независимая сверка в копейках: total_contributed[m] == P0 + m·C;
//  6. итоговые поля равны последней точке;
//  7. при нулевой ставке estimated_value[m] == total_contributed[m] (точный инвариант §7.2).
func verify(in Input, w wireResponse) (Forecast, error) {
	if w.InitialAmount != in.InitialAmount.String() {
		return Forecast{}, violation("echo_initial_amount", nil)
	}
	if w.PeriodicContribution != in.PeriodicContribution.String() {
		return Forecast{}, violation("echo_periodic_contribution", nil)
	}
	if w.Months != in.Months {
		return Forecast{}, violation("echo_months", nil)
	}
	if r, err := parseRateOut(w.AnnualRatePercent); err != nil || r != in.AnnualRate {
		return Forecast{}, violation("echo_annual_rate_percent", err)
	}
	if len(w.Points) != in.Months+1 {
		return Forecast{}, violation("points_count", fmt.Errorf("got %d, want %d", len(w.Points), in.Months+1))
	}

	f := Forecast{Input: in, Points: make([]Point, 0, len(w.Points))}
	var err error
	if f.TotalContributed, err = money.ParseOut(w.TotalContributed); err != nil {
		return Forecast{}, violation("total_contributed_format", err)
	}
	if f.EstimatedFinalValue, err = money.ParseOut(w.EstimatedFinalValue); err != nil {
		return Forecast{}, violation("estimated_final_value_format", err)
	}

	expected := in.InitialAmount // S_m = P0 + m·C, считается в Go независимо от Rust
	for i, p := range w.Points {
		if p.Month != i {
			return Forecast{}, violation("points_order", fmt.Errorf("point %d has month %d", i, p.Month))
		}
		tc, err := money.ParseOut(p.TotalContributed)
		if err != nil {
			return Forecast{}, violation("point_total_contributed_format", err)
		}
		ev, err := money.ParseOut(p.EstimatedValue)
		if err != nil {
			return Forecast{}, violation("point_estimated_value_format", err)
		}
		if i > 0 {
			if expected, err = money.Add(expected, in.PeriodicContribution); err != nil {
				return Forecast{}, violation("total_contributed_overflow", err)
			}
		}
		if tc != expected {
			return Forecast{}, violation("total_contributed_mismatch", fmt.Errorf("month %d", i))
		}
		if i == 0 && ev != in.InitialAmount {
			return Forecast{}, violation("point0_estimated_value", nil)
		}
		if in.AnnualRate == 0 && ev != tc {
			return Forecast{}, violation("zero_rate_invariant", fmt.Errorf("month %d", i))
		}
		f.Points = append(f.Points, Point{Month: p.Month, TotalContributed: tc, EstimatedValue: ev})
	}

	last := f.Points[len(f.Points)-1]
	if f.TotalContributed != last.TotalContributed {
		return Forecast{}, violation("total_contributed_final", nil)
	}
	if f.EstimatedFinalValue != last.EstimatedValue {
		return Forecast{}, violation("estimated_final_value_final", nil)
	}
	return f, nil
}
