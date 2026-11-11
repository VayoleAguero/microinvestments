package projections

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/google/uuid"

	"microinvest/api/internal/apperr"
	"microinvest/api/internal/calculation"
	"microinvest/api/internal/goals"
	"microinvest/api/internal/repository"
)

type fakeCalc struct {
	calls int
	got   calculation.Input
	err   error
}

func (f *fakeCalc) Calculate(_ context.Context, in calculation.Input) (calculation.Forecast, error) {
	f.calls++
	f.got = in
	if f.err != nil {
		return calculation.Forecast{}, f.err
	}
	return calculation.Forecast{Input: in}, nil
}

type fakeGoals struct{ owner, goal uuid.UUID }

func (g fakeGoals) Get(_ context.Context, userID, id uuid.UUID) (goals.Goal, error) {
	if userID == g.owner && id == g.goal {
		return goals.Goal{ID: id, UserID: userID}, nil
	}
	return goals.Goal{}, repository.ErrNotFound
}

var (
	owner  = uuid.New()
	goalID = uuid.New()
)

func valid() Input {
	return Input{InitialAmount: "1000", PeriodicContribution: "500.5", Months: 12, AnnualRatePercent: "6"}
}

func kindField(err error) (apperr.Kind, string) {
	ae, ok := apperr.As(err)
	if !ok {
		return -1, ""
	}
	return ae.Kind, ae.Field
}

func TestProjectNormalizesInput(t *testing.T) {
	calc := &fakeCalc{}
	s := NewService(calc, fakeGoals{owner, goalID})
	if _, err := s.Project(context.Background(), owner, valid()); err != nil {
		t.Fatal(err)
	}
	if calc.got.InitialAmount != 100000 || calc.got.PeriodicContribution != 50050 || calc.got.Months != 12 || calc.got.AnnualRate != 60000 {
		t.Fatalf("input to Rust: %+v", calc.got)
	}
}

func TestProjectValidationDoesNotCallRust(t *testing.T) {
	mut := func(f func(*Input)) Input { in := valid(); f(&in); return in }
	cases := []struct {
		in    Input
		field string
	}{
		{mut(func(i *Input) { i.InitialAmount = "1000000000.01" }), "initial_amount"},
		{mut(func(i *Input) { i.InitialAmount = "-1" }), "initial_amount"},
		{mut(func(i *Input) { i.InitialAmount = "12.345" }), "initial_amount"},
		{mut(func(i *Input) { i.PeriodicContribution = "1000000.01" }), "periodic_contribution"},
		{mut(func(i *Input) { i.Months = 0 }), "months"},
		{mut(func(i *Input) { i.Months = 601 }), "months"},
		{mut(func(i *Input) { i.AnnualRatePercent = "50.0001" }), "annual_rate_percent"},
		{mut(func(i *Input) { i.AnnualRatePercent = "-50.0001" }), "annual_rate_percent"},
		{mut(func(i *Input) { i.AnnualRatePercent = "7.12345" }), "annual_rate_percent"},
		{mut(func(i *Input) { i.AnnualRatePercent = "NaN" }), "annual_rate_percent"},
	}
	for _, c := range cases {
		calc := &fakeCalc{}
		_, err := NewService(calc, fakeGoals{owner, goalID}).Project(context.Background(), owner, c.in)
		if k, f := kindField(err); k != apperr.KindValidation || f != c.field {
			t.Errorf("%+v: got %v", c.in, err)
		}
		if calc.calls != 0 {
			t.Errorf("%+v: Rust called on invalid input", c.in)
		}
	}
	// Границы допустимы.
	for _, in := range []Input{
		{InitialAmount: "0", PeriodicContribution: "0", Months: 1, AnnualRatePercent: "-50"},
		{InitialAmount: "1000000000.00", PeriodicContribution: "1000000.00", Months: 600, AnnualRatePercent: "50.0000"},
	} {
		if _, err := NewService(&fakeCalc{}, fakeGoals{}).Project(context.Background(), owner, in); err != nil {
			t.Errorf("boundary %+v: %v", in, err)
		}
	}
}

func TestProjectGoalOwnership(t *testing.T) {
	in := valid()
	other := uuid.New()
	in.GoalID = &other
	calc := &fakeCalc{}
	_, err := NewService(calc, fakeGoals{owner, goalID}).Project(context.Background(), owner, in)
	if k, _ := kindField(err); k != apperr.KindNotFound || calc.calls != 0 {
		t.Fatalf("foreign goal: %v, calls=%d", err, calc.calls)
	}
	in.GoalID = &goalID
	if _, err := NewService(calc, fakeGoals{owner, goalID}).Project(context.Background(), owner, in); err != nil || calc.calls != 1 {
		t.Fatalf("own goal: %v", err)
	}
}

func TestProjectMapsCalculationErrors(t *testing.T) {
	cases := []struct {
		err   error
		kind  apperr.Kind
		field string
	}{
		{&calculation.ValidationError{Code: "OUT_OF_RANGE"}, apperr.KindOutOfRange, ""},
		{&calculation.ValidationError{Code: "VALIDATION_ERROR", Field: "months"}, apperr.KindValidation, "months"},
		{&calculation.ValidationError{Code: "VALIDATION_ERROR"}, apperr.KindValidation, "body"},
		{fmt.Errorf("wrapped: %w", calculation.ErrUnavailable), apperr.KindCalculationUnavailable, ""},
		{fmt.Errorf("wrapped: %w", calculation.ErrBadGateway), apperr.KindBadGateway, ""},
		{errors.New("boom"), apperr.KindInternal, ""},
	}
	for _, c := range cases {
		_, err := NewService(&fakeCalc{err: c.err}, fakeGoals{}).Project(context.Background(), owner, valid())
		k, f := kindField(err)
		if k != c.kind || f != c.field {
			t.Errorf("%v: got kind %d field %q", c.err, k, f)
		}
		if ae, _ := apperr.As(err); ae != nil && c.kind == apperr.KindCalculationUnavailable &&
			ae.Message != "Расчёт временно недоступен, попробуйте позже" {
			t.Errorf("message: %q", ae.Message)
		}
	}
}
