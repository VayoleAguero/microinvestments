// Package transactions — журнал виртуальных операций портфеля и идемпотентная запись взноса
// (мастер-план §5.5, §6.4, §8.3). Никаких реальных платежей; Rust здесь не вызывается.
package transactions

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"

	"microinvest/api/internal/money"
	"microinvest/api/internal/repository"
)

// OperationContribution — единственный тип операции MVP.
const OperationContribution = "CONTRIBUTION"

// Transaction — виртуальная операция.
type Transaction struct {
	ID            uuid.UUID
	PortfolioID   uuid.UUID
	Amount        money.Kopecks
	OperationType string
	CreatedAt     time.Time
}

// Repository — SQL журнала операций.
type Repository struct {
	db *sql.DB
}

// NewRepository создаёт репозиторий.
func NewRepository(db *sql.DB) *Repository { return &Repository{db: db} }

type rowScanner interface {
	Scan(dest ...any) error
}

func scanTransaction(row rowScanner) (Transaction, error) {
	var t Transaction
	var amount string
	if err := row.Scan(&t.ID, &t.PortfolioID, &amount, &t.OperationType, &t.CreatedAt); err != nil {
		return Transaction{}, err
	}
	k, err := money.Parse(amount)
	if err != nil {
		return Transaction{}, fmt.Errorf("transaction %s amount %q: %w", t.ID, amount, err)
	}
	t.Amount = k
	return t, nil
}

// List — операции своего портфеля в порядке created_at DESC, id DESC.
// Чужой или несуществующий портфель — repository.ErrNotFound (а не пустой список).
func (r *Repository) List(ctx context.Context, userID, portfolioID uuid.UUID, limit, offset int) ([]Transaction, error) {
	var owned bool
	if err := r.db.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM portfolios WHERE id = $1 AND user_id = $2)`,
		portfolioID, userID).Scan(&owned); err != nil {
		return nil, fmt.Errorf("check portfolio owner: %w", err)
	}
	if !owned {
		return nil, repository.ErrNotFound
	}
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, portfolio_id, amount::text, operation_type, created_at
		 FROM virtual_transactions
		 WHERE portfolio_id = $1 AND user_id = $2
		 ORDER BY created_at DESC, id DESC
		 LIMIT $3 OFFSET $4`,
		portfolioID, userID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("select transactions: %w", err)
	}
	defer rows.Close()
	var out []Transaction
	for rows.Next() {
		t, err := scanTransaction(rows)
		if err != nil {
			return nil, fmt.Errorf("scan transaction: %w", err)
		}
		out = append(out, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate transactions: %w", err)
	}
	return out, nil
}
