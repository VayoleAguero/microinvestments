package calculation

import (
	"microinvest/api/internal/money"
)

// verify преобразует ответ Rust в Forecast, строго разбирая денежные строки (MoneyOut).
func verify(in Input, w wireResponse) (Forecast, error) {
	f := Forecast{Input: in, Points: make([]Point, 0, len(w.Points))}
	var err error
	if f.TotalContributed, err = money.ParseOut(w.TotalContributed); err != nil {
		return Forecast{}, violation("total_contributed_format", err)
	}
	if f.EstimatedFinalValue, err = money.ParseOut(w.EstimatedFinalValue); err != nil {
		return Forecast{}, violation("estimated_final_value_format", err)
	}
	for _, p := range w.Points {
		tc, err := money.ParseOut(p.TotalContributed)
		if err != nil {
			return Forecast{}, violation("point_total_contributed_format", err)
		}
		ev, err := money.ParseOut(p.EstimatedValue)
		if err != nil {
			return Forecast{}, violation("point_estimated_value_format", err)
		}
		f.Points = append(f.Points, Point{Month: p.Month, TotalContributed: tc, EstimatedValue: ev})
	}
	return f, nil
}
