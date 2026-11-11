// Package projections — учебные расчётные сценарии (мастер-план §6.5, §8.4).
// Go проверяет вход и владение goal_id, вызывает stateless Rust через calculation.Client
// и отображает его отказы в контролируемые 422/502/503. Расчёт не пишет в БД.
package projections

import (
	"context"
	"errors"
	"log/slog"

	"github.com/google/uuid"

	"microinvest/api/internal/apperr"
	"microinvest/api/internal/calculation"
	"microinvest/api/internal/goals"
	"microinvest/api/internal/httpx"
	"microinvest/api/internal/money"
	"microinvest/api/internal/repository"
)

// Disclaimer — обязательное предупреждение для расчётных экранов (§1, §9.2).
const Disclaimer = "Учебный сценарий, а не гарантия доходности"

// Ограничения входа (§4.2).
const (
	MinMonths = 1
	MaxMonths = 600
	// MaxInitial — стартовый капитал до 1 000 000 000.00; периодический взнос до 1 000 000.00.
	MaxInitial      = money.MaxGoalTarget
	MaxContribution = money.MaxContribution
)

// Calculator — расчётный сервис.
type Calculator interface {
	Calculate(ctx context.Context, in calculation.Input) (calculation.Forecast, error)
}

// GoalStore — проверка владения целью (goals.Repository).
type GoalStore interface {
	Get(ctx context.Context, userID, id uuid.UUID) (goals.Goal, error)
}

// Input — сырые значения запроса.
type Input struct {
	InitialAmount        string
	PeriodicContribution string
	Months               int
	AnnualRatePercent    string
	GoalID               *uuid.UUID
}

// Service — сценарий прогноза.
type Service struct {
	calc  Calculator
	goals GoalStore
}

// NewService создаёт сервис.
func NewService(calc Calculator, goals GoalStore) *Service {
	return &Service{calc: calc, goals: goals}
}

// Project проверяет вход (до Rust), владение goal_id (если передан) и выполняет расчёт.
// Значения цели не подставляются: параметры расчёта всегда явные.
func (s *Service) Project(ctx context.Context, userID uuid.UUID, in Input) (calculation.Forecast, error) {
	ci, err := validate(in)
	if err != nil {
		return calculation.Forecast{}, err
	}
	if in.GoalID != nil {
		if _, err := s.goals.Get(ctx, userID, *in.GoalID); err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return calculation.Forecast{}, apperr.NotFound()
			}
			return calculation.Forecast{}, apperr.Internal(err)
		}
	}
	f, err := s.calc.Calculate(ctx, ci)
	if err != nil {
		return calculation.Forecast{}, mapCalcError(ctx, err)
	}
	return f, nil
}

func validate(in Input) (calculation.Input, error) {
	initial, err := money.Parse(in.InitialAmount)
	if err != nil || !initial.InRange(0, MaxInitial) {
		return calculation.Input{}, apperr.ValidationMsg("initial_amount", "Стартовая сумма — от 0.00 до 1000000000.00")
	}
	contribution, err := money.Parse(in.PeriodicContribution)
	if err != nil || !contribution.InRange(0, MaxContribution) {
		return calculation.Input{}, apperr.ValidationMsg("periodic_contribution", "Ежемесячный взнос — от 0.00 до 1000000.00")
	}
	if in.Months < MinMonths || in.Months > MaxMonths {
		return calculation.Input{}, apperr.ValidationMsg("months", "Срок — от 1 до 600 месяцев")
	}
	rate, err := calculation.ParseRate(in.AnnualRatePercent)
	if err != nil || rate < calculation.MinRate || rate > calculation.MaxRate {
		return calculation.Input{}, apperr.ValidationMsg("annual_rate_percent", "Условная ставка — от -50.0000 до 50.0000 %, не более 4 знаков")
	}
	return calculation.Input{InitialAmount: initial, PeriodicContribution: contribution, Months: in.Months, AnnualRate: rate}, nil
}

// mapCalcError: тексты Rust клиенту не передаются — только собственные сообщения Go.
func mapCalcError(ctx context.Context, err error) error {
	var ve *calculation.ValidationError
	switch {
	case errors.As(err, &ve):
		if ve.Code == "OUT_OF_RANGE" {
			return apperr.OutOfRange("")
		}
		field := ve.Field
		if field == "" {
			field = "body"
		}
		return apperr.Validation(field)
	case errors.Is(err, calculation.ErrBadGateway):
		check, _ := calculation.ViolatedCheck(err)
		slog.WarnContext(ctx, "calculation_contract_violation",
			"request_id", httpx.RequestID(ctx), "check", check)
		return apperr.BadGateway(err)
	case errors.Is(err, calculation.ErrUnavailable):
		return apperr.CalculationUnavailable(err)
	default:
		return apperr.Internal(err)
	}
}
