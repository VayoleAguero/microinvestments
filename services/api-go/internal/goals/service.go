// Package goals — цели накопления пользователя (мастер-план §5.2, §6.3).
// Цель — только учебный план накопления, а не перевод денег. Владелец берётся из JWT.
package goals

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"

	"microinvest/api/internal/apperr"
	"microinvest/api/internal/money"
	"microinvest/api/internal/repository"
)

// Ограничения полей цели (§4.2, §5.2).
const (
	MaxTitleRunes   = 100
	MinPeriodMonths = 1
	MaxPeriodMonths = 600
)

// Goal — цель накопления.
type Goal struct {
	ID                 uuid.UUID
	UserID             uuid.UUID
	Title              string
	TargetAmount       money.Kopecks
	ContributionAmount money.Kopecks
	PeriodMonths       int
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

// Fields — проверенные значения для создания цели.
type Fields struct {
	Title              string
	TargetAmount       money.Kopecks
	ContributionAmount money.Kopecks
	PeriodMonths       int
}

// Changes — проверенные значения для частичного изменения; nil — поле не меняется.
type Changes struct {
	Title              *string
	TargetAmount       *money.Kopecks
	ContributionAmount *money.Kopecks
	PeriodMonths       *int
}

// Store — SQL-доступ к целям. Каждый метод фильтрует по user_id.
type Store interface {
	Create(ctx context.Context, userID uuid.UUID, f Fields) (Goal, error)
	List(ctx context.Context, userID uuid.UUID, limit, offset int) ([]Goal, error)
	Get(ctx context.Context, userID, id uuid.UUID) (Goal, error)
	Patch(ctx context.Context, userID, id uuid.UUID, c Changes) (Goal, error)
}

// CreateInput — сырые значения из запроса (деньги — строки).
type CreateInput struct {
	Title              string
	TargetAmount       string
	ContributionAmount string
	PeriodMonths       int
}

// PatchInput — сырые значения частичного изменения; nil — поле не передано.
type PatchInput struct {
	Title              *string
	TargetAmount       *string
	ContributionAmount *string
	PeriodMonths       *int
}

// Service — правила целей.
type Service struct {
	store Store
}

// NewService создаёт сервис.
func NewService(store Store) *Service { return &Service{store: store} }

// Create проверяет и сохраняет цель пользователя userID.
func (s *Service) Create(ctx context.Context, userID uuid.UUID, in CreateInput) (Goal, error) {
	var f Fields
	var err error
	if f.Title, err = normalizeTitle(in.Title); err != nil {
		return Goal{}, err
	}
	if f.TargetAmount, err = parseTarget(in.TargetAmount); err != nil {
		return Goal{}, err
	}
	if f.ContributionAmount, err = parseContribution(in.ContributionAmount); err != nil {
		return Goal{}, err
	}
	if f.PeriodMonths, err = checkPeriod(in.PeriodMonths); err != nil {
		return Goal{}, err
	}
	g, err := s.store.Create(ctx, userID, f)
	if err != nil {
		return Goal{}, storeError(err)
	}
	return g, nil
}

// List возвращает до limit+1 целей пользователя (лишняя — признак has_more).
func (s *Service) List(ctx context.Context, userID uuid.UUID, limit, offset int) ([]Goal, error) {
	gs, err := s.store.List(ctx, userID, limit+1, offset)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	return gs, nil
}

// Get возвращает свою цель; чужая или несуществующая — 404.
func (s *Service) Get(ctx context.Context, userID, id uuid.UUID) (Goal, error) {
	g, err := s.store.Get(ctx, userID, id)
	if err != nil {
		return Goal{}, storeError(err)
	}
	return g, nil
}

// Patch меняет только переданные поля своей цели. Пустой набор изменений — 422.
func (s *Service) Patch(ctx context.Context, userID, id uuid.UUID, in PatchInput) (Goal, error) {
	var c Changes
	if in.Title != nil {
		t, err := normalizeTitle(*in.Title)
		if err != nil {
			return Goal{}, err
		}
		c.Title = &t
	}
	if in.TargetAmount != nil {
		k, err := parseTarget(*in.TargetAmount)
		if err != nil {
			return Goal{}, err
		}
		c.TargetAmount = &k
	}
	if in.ContributionAmount != nil {
		k, err := parseContribution(*in.ContributionAmount)
		if err != nil {
			return Goal{}, err
		}
		c.ContributionAmount = &k
	}
	if in.PeriodMonths != nil {
		p, err := checkPeriod(*in.PeriodMonths)
		if err != nil {
			return Goal{}, err
		}
		c.PeriodMonths = &p
	}
	if c.Title == nil && c.TargetAmount == nil && c.ContributionAmount == nil && c.PeriodMonths == nil {
		return Goal{}, apperr.ValidationMsg("body", "Укажите хотя бы одно изменяемое поле")
	}
	g, err := s.store.Patch(ctx, userID, id, c)
	if err != nil {
		return Goal{}, storeError(err)
	}
	return g, nil
}

func storeError(err error) error {
	if errors.Is(err, repository.ErrNotFound) {
		return apperr.NotFound()
	}
	if repository.IntegrityViolation(err) {
		// Валидация должна была отсечь такие данные; CHECK БД — вторая линия защиты.
		return apperr.Validation("body")
	}
	return apperr.Internal(err)
}

// normalizeTitle обрезает пробелы по краям; 1..100 символов, без управляющих символов.
func normalizeTitle(raw string) (string, error) {
	t := strings.TrimSpace(raw)
	if t == "" {
		return "", apperr.ValidationMsg("title", "Укажите название цели")
	}
	if !utf8.ValidString(t) || utf8.RuneCountInString(t) > MaxTitleRunes {
		return "", apperr.ValidationMsg("title", "Название — не более 100 символов")
	}
	for _, r := range t {
		if unicode.IsControl(r) {
			return "", apperr.ValidationMsg("title", "Название содержит недопустимые символы")
		}
	}
	return t, nil
}

func parseTarget(s string) (money.Kopecks, error) {
	k, err := money.Parse(s)
	if err != nil || !k.InRange(money.MinGoalTarget, money.MaxGoalTarget) {
		return 0, apperr.ValidationMsg("target_amount", "Целевая сумма — от 1.00 до 1000000000.00")
	}
	return k, nil
}

func parseContribution(s string) (money.Kopecks, error) {
	k, err := money.Parse(s)
	if err != nil || !k.InRange(money.MinContribution, money.MaxContribution) {
		return 0, apperr.ValidationMsg("contribution_amount", "Ежемесячный взнос — от 0.01 до 1000000.00")
	}
	return k, nil
}

func checkPeriod(p int) (int, error) {
	if p < MinPeriodMonths || p > MaxPeriodMonths {
		return 0, apperr.ValidationMsg("period_months", "Срок — от 1 до 600 месяцев")
	}
	return p, nil
}
