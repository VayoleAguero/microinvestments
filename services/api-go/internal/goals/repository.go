package goals

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"microinvest/api/internal/money"
	"microinvest/api/internal/repository"
)

// Repository — SQL целей. Деньги передаются строкой с явным ::numeric и читаются как ::text,
// чтобы ни на одном шаге не участвовал float.
type Repository struct {
	db *sql.DB
}

// NewRepository создаёт репозиторий.
func NewRepository(db *sql.DB) *Repository { return &Repository{db: db} }

const goalColumns = `id, user_id, title, target_amount::text, contribution_amount::text, period_months, created_at, updated_at`

type rowScanner interface {
	Scan(dest ...any) error
}

func scanGoal(row rowScanner) (Goal, error) {
	var g Goal
	var target, contribution string
	if err := row.Scan(&g.ID, &g.UserID, &g.Title, &target, &contribution, &g.PeriodMonths, &g.CreatedAt, &g.UpdatedAt); err != nil {
		return Goal{}, err
	}
	var err error
	if g.TargetAmount, err = money.Parse(target); err != nil {
		return Goal{}, fmt.Errorf("goal %s target_amount %q: %w", g.ID, target, err)
	}
	if g.ContributionAmount, err = money.Parse(contribution); err != nil {
		return Goal{}, fmt.Errorf("goal %s contribution_amount %q: %w", g.ID, contribution, err)
	}
	return g, nil
}

// Create вставляет цель пользователя.
func (r *Repository) Create(ctx context.Context, userID uuid.UUID, f Fields) (Goal, error) {
	g, err := scanGoal(r.db.QueryRowContext(ctx,
		`INSERT INTO goals (user_id, title, target_amount, contribution_amount, period_months)
		 VALUES ($1, $2, $3::numeric, $4::numeric, $5)
		 RETURNING `+goalColumns,
		userID, f.Title, f.TargetAmount.String(), f.ContributionAmount.String(), f.PeriodMonths))
	if err != nil {
		return Goal{}, fmt.Errorf("insert goal: %w", err)
	}
	return g, nil
}

// List — цели пользователя в порядке created_at DESC, id DESC.
func (r *Repository) List(ctx context.Context, userID uuid.UUID, limit, offset int) ([]Goal, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT `+goalColumns+` FROM goals
		 WHERE user_id = $1
		 ORDER BY created_at DESC, id DESC
		 LIMIT $2 OFFSET $3`,
		userID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("select goals: %w", err)
	}
	defer rows.Close()
	var out []Goal
	for rows.Next() {
		g, err := scanGoal(rows)
		if err != nil {
			return nil, fmt.Errorf("scan goal: %w", err)
		}
		out = append(out, g)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate goals: %w", err)
	}
	return out, nil
}

// Get — своя цель; иначе repository.ErrNotFound.
func (r *Repository) Get(ctx context.Context, userID, id uuid.UUID) (Goal, error) {
	g, err := scanGoal(r.db.QueryRowContext(ctx,
		`SELECT `+goalColumns+` FROM goals WHERE id = $1 AND user_id = $2`, id, userID))
	if errors.Is(err, sql.ErrNoRows) {
		return Goal{}, repository.ErrNotFound
	}
	if err != nil {
		return Goal{}, fmt.Errorf("select goal: %w", err)
	}
	return g, nil
}

// Patch обновляет только переданные поля (NULL-параметр — оставить значение) и updated_at.
func (r *Repository) Patch(ctx context.Context, userID, id uuid.UUID, c Changes) (Goal, error) {
	var title, target, contribution sql.NullString
	var period sql.NullInt32
	if c.Title != nil {
		title = sql.NullString{String: *c.Title, Valid: true}
	}
	if c.TargetAmount != nil {
		target = sql.NullString{String: c.TargetAmount.String(), Valid: true}
	}
	if c.ContributionAmount != nil {
		contribution = sql.NullString{String: c.ContributionAmount.String(), Valid: true}
	}
	if c.PeriodMonths != nil {
		period = sql.NullInt32{Int32: int32(*c.PeriodMonths), Valid: true}
	}
	g, err := scanGoal(r.db.QueryRowContext(ctx,
		`UPDATE goals SET
		     title               = COALESCE($3::varchar, title),
		     target_amount       = COALESCE($4::numeric, target_amount),
		     contribution_amount = COALESCE($5::numeric, contribution_amount),
		     period_months       = COALESCE($6::int, period_months),
		     updated_at          = now()
		 WHERE id = $1 AND user_id = $2
		 RETURNING `+goalColumns,
		id, userID, title, target, contribution, period))
	if errors.Is(err, sql.ErrNoRows) {
		return Goal{}, repository.ErrNotFound
	}
	if err != nil {
		return Goal{}, fmt.Errorf("update goal: %w", err)
	}
	return g, nil
}
