package learning

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"microinvest/api/internal/apperr"
	"microinvest/api/internal/repository"
)

// Service — сдача тестов. Оценку выполняет только сервер; score/passed клиента не принимаются.
type Service struct {
	repo        *Repository
	awarder     Awarder
	passPercent int
}

// NewService создаёт сервис; passPercent — PASS_PERCENT из конфигурации (по умолчанию 60).
func NewService(repo *Repository, awarder Awarder, passPercent int) *Service {
	return &Service{repo: repo, awarder: awarder, passPercent: passPercent}
}

// Submit оценивает и идемпотентно сохраняет попытку пользователя userID.
func (s *Service) Submit(ctx context.Context, userID, moduleID, key uuid.UUID, answers []Answer) (AttemptResult, error) {
	ak, err := s.repo.LoadKey(ctx, moduleID)
	if errors.Is(err, repository.ErrNotFound) {
		return AttemptResult{}, apperr.NotFound()
	}
	if err != nil {
		return AttemptResult{}, apperr.Internal(err)
	}
	score, total, err := ak.grade(answers)
	if err != nil {
		if _, ok := apperr.As(err); ok {
			return AttemptResult{}, err
		}
		return AttemptResult{}, apperr.Internal(err)
	}
	res, err := s.repo.RecordAttempt(ctx, AttemptRow{
		UserID:         userID,
		ModuleID:       moduleID,
		Answers:        answers,
		Score:          score,
		Total:          total,
		Passed:         isPassed(score, total, s.passPercent),
		IdempotencyKey: key,
		RequestHash:    attemptHash(userID, moduleID, answers),
	}, s.awarder)
	switch {
	case err == nil:
		return res, nil
	case errors.Is(err, ErrIdempotencyConflict):
		return AttemptResult{}, apperr.IdempotencyConflict()
	case errors.Is(err, ErrUserGone):
		return AttemptResult{}, apperr.Unauthenticated("Сессия недействительна или истекла, войдите снова")
	default:
		return AttemptResult{}, apperr.Internal(err)
	}
}
