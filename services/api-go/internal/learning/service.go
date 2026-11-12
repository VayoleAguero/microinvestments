package learning

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"microinvest/api/internal/apperr"
	"microinvest/api/internal/repository"
)

// Service — сдача тестов. Оценку выполняет только сервер; score/passed клиента не принимаются.
type Service struct {
	repo        *Repository
	awarder     Awarder
	tracker     StreakTracker
	passPercent int
	now         func() time.Time
}

// NewService создаёт сервис; passPercent — PASS_PERCENT из конфигурации (по умолчанию 60),
// now — часы (в проде time.Now; в тестах фиксированные, чтобы проверять границы суток).
func NewService(repo *Repository, awarder Awarder, tracker StreakTracker, passPercent int, now func() time.Time) *Service {
	return &Service{repo: repo, awarder: awarder, tracker: tracker, passPercent: passPercent, now: now}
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
	if err := s.checkUnlocked(ctx, userID, moduleID, key); err != nil {
		return AttemptResult{}, err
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
		At:             s.now(),
	}, s.awarder, s.tracker)
	switch {
	case err == nil:
		res.Results = ak.results(answers)
		return res, nil
	case errors.Is(err, ErrIdempotencyConflict):
		return AttemptResult{}, apperr.IdempotencyConflict()
	case errors.Is(err, ErrUserGone):
		return AttemptResult{}, apperr.Unauthenticated("Сессия недействительна или истекла, войдите снова")
	default:
		return AttemptResult{}, apperr.Internal(err)
	}
}

// checkUnlocked — сдавать можно только открытый модуль (последовательное прохождение курса, E1).
// Исключение — идемпотентный повтор уже сохранённой попытки: его результат возвращается
// всегда (RecordAttempt сверит хэш ответов). Модуль не может стать заблокированным после
// открытия — прохождения только добавляются, поэтому гонка возможна лишь в сторону
// «открылся чуть позже», и тогда клиент просто повторит запрос.
func (s *Service) checkUnlocked(ctx context.Context, userID, moduleID, key uuid.UUID) error {
	status, err := s.repo.ModuleStatus(ctx, userID, moduleID)
	if errors.Is(err, repository.ErrNotFound) {
		return apperr.NotFound()
	}
	if err != nil {
		return apperr.Internal(err)
	}
	if status != StatusLocked {
		return nil
	}
	exists, err := s.repo.AttemptExists(ctx, userID, key)
	if err != nil {
		return apperr.Internal(err)
	}
	if exists {
		return nil
	}
	return apperr.ModuleLocked()
}
