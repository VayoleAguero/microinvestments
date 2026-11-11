package transactions

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"microinvest/api/internal/apperr"
	"microinvest/api/internal/money"
	"microinvest/api/internal/repository"
)

// Store — SQL-операции журнала.
type Store interface {
	List(ctx context.Context, userID, portfolioID uuid.UUID, limit, offset int) ([]Transaction, error)
	Contribute(ctx context.Context, in ContributionRow) (ContributionResult, error)
}

// ContributionInput — сырые значения тела запроса.
type ContributionInput struct {
	Amount        string
	OperationType string
}

// Service — правила журнала операций.
type Service struct {
	store Store
}

// NewService создаёт сервис.
func NewService(store Store) *Service { return &Service{store: store} }

// List возвращает до limit+1 операций своего портфеля (лишняя — признак has_more).
func (s *Service) List(ctx context.Context, userID, portfolioID uuid.UUID, limit, offset int) ([]Transaction, error) {
	ts, err := s.store.List(ctx, userID, portfolioID, limit+1, offset)
	if err != nil {
		return nil, storeError(err)
	}
	return ts, nil
}

// Contribute проверяет и нормализует взнос, считает канонический хэш и идемпотентно
// записывает операцию. userID — только из JWT.
func (s *Service) Contribute(ctx context.Context, userID, portfolioID, key uuid.UUID, in ContributionInput) (ContributionResult, error) {
	amount, err := money.Parse(in.Amount)
	if err != nil || !amount.InRange(money.MinContribution, money.MaxContribution) {
		return ContributionResult{}, apperr.ValidationMsg("amount", "Сумма взноса — от 0.01 до 1000000.00")
	}
	if in.OperationType != OperationContribution {
		return ContributionResult{}, apperr.ValidationMsg("operation_type", "Допустим только тип CONTRIBUTION")
	}
	res, err := s.store.Contribute(ctx, ContributionRow{
		UserID:         userID,
		PortfolioID:    portfolioID,
		Amount:         amount,
		OperationType:  OperationContribution,
		IdempotencyKey: key,
		RequestHash:    RequestHash(userID, portfolioID, OperationContribution, amount),
	})
	if err != nil {
		return ContributionResult{}, storeError(err)
	}
	return res, nil
}

func storeError(err error) error {
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return apperr.NotFound()
	case errors.Is(err, ErrIdempotencyConflict):
		return apperr.IdempotencyConflict()
	case repository.IntegrityViolation(err):
		return apperr.Validation("amount")
	default:
		return apperr.Internal(err)
	}
}
