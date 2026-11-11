// Package portfolios — учебные портфели пользователя и агрегат виртуальных взносов
// (мастер-план §5.3, §6.4). Баланс не хранится: он всегда вычисляется SUM по журналу операций.
package portfolios

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"microinvest/api/internal/money"
	"microinvest/api/internal/repository"
)

// Portfolio — портфель с агрегатами по его операциям.
type Portfolio struct {
	ID               uuid.UUID
	Title            string
	BaseCurrency     string
	CreatedAt        time.Time
	TotalContributed money.Kopecks
	TransactionCount int64
}

// Repository — SQL портфелей.
type Repository struct {
	db *sql.DB
}

// NewRepository создаёт репозиторий.
func NewRepository(db *sql.DB) *Repository { return &Repository{db: db} }

// Агрегат по LEFT JOIN: пустой журнал даёт "0.00" и 0. Условие t.user_id = p.user_id
// избыточно при составном FK, но явно фиксирует, что считаются только операции владельца.
const portfolioSelect = `
SELECT p.id, p.title, p.base_currency, p.created_at,
       COALESCE(SUM(t.amount), 0)::numeric(16,2)::text AS total_contributed,
       COUNT(t.id) AS transaction_count
FROM portfolios p
LEFT JOIN virtual_transactions t ON t.portfolio_id = p.id AND t.user_id = p.user_id`

type rowScanner interface {
	Scan(dest ...any) error
}

func scanPortfolio(row rowScanner) (Portfolio, error) {
	var p Portfolio
	var total string
	if err := row.Scan(&p.ID, &p.Title, &p.BaseCurrency, &p.CreatedAt, &total, &p.TransactionCount); err != nil {
		return Portfolio{}, err
	}
	k, err := money.ParseTotal(total)
	if err != nil {
		return Portfolio{}, fmt.Errorf("portfolio %s total %q: %w", p.ID, total, err)
	}
	p.TotalContributed = k
	return p, nil
}

// List — портфели пользователя в порядке created_at, id.
func (r *Repository) List(ctx context.Context, userID uuid.UUID, limit, offset int) ([]Portfolio, error) {
	rows, err := r.db.QueryContext(ctx, portfolioSelect+`
		WHERE p.user_id = $1
		GROUP BY p.id
		ORDER BY p.created_at, p.id
		LIMIT $2 OFFSET $3`, userID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("select portfolios: %w", err)
	}
	defer rows.Close()
	var out []Portfolio
	for rows.Next() {
		p, err := scanPortfolio(rows)
		if err != nil {
			return nil, fmt.Errorf("scan portfolio: %w", err)
		}
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate portfolios: %w", err)
	}
	return out, nil
}

// Get — свой портфель; иначе repository.ErrNotFound.
func (r *Repository) Get(ctx context.Context, userID, id uuid.UUID) (Portfolio, error) {
	p, err := scanPortfolio(r.db.QueryRowContext(ctx, portfolioSelect+`
		WHERE p.id = $1 AND p.user_id = $2
		GROUP BY p.id`, id, userID))
	if errors.Is(err, sql.ErrNoRows) {
		return Portfolio{}, repository.ErrNotFound
	}
	if err != nil {
		return Portfolio{}, fmt.Errorf("select portfolio: %w", err)
	}
	return p, nil
}
