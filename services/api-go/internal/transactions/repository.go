// Package transactions — журнал виртуальных операций портфеля и идемпотентная запись взноса
// (мастер-план §5.5, §6.4, §8.3). Никаких реальных платежей; Rust здесь не вызывается.
package transactions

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

// ErrIdempotencyConflict — ключ уже связан с операцией с другим нормализованным payload.
var ErrIdempotencyConflict = errors.New("idempotency key reused with different payload")

// errKeyRace — UNIQUE (user_id, idempotency_key) сработал не через ON CONFLICT (страховка);
// транзакция прервана, её нужно повторить целиком.
var errKeyRace = errors.New("idempotency key race")

// ContributionRow — входные данные записи взноса (уже проверенные и нормализованные).
type ContributionRow struct {
	UserID         uuid.UUID
	PortfolioID    uuid.UUID
	Amount         money.Kopecks
	OperationType  string
	IdempotencyKey uuid.UUID
	RequestHash    string
}

// ContributionResult — итог записи: операция, признак новой вставки и текущая сумма взносов.
type ContributionResult struct {
	Transaction      Transaction
	Created          bool
	TotalContributed money.Kopecks
}

// Contribute идемпотентно записывает взнос (§8.3). Алгоритм в одной транзакции READ COMMITTED:
//  1. владение портфелем (FOR SHARE — портфель не удалится до COMMIT); нет → ErrNotFound;
//  2. INSERT … ON CONFLICT (user_id, idempotency_key) DO NOTHING. Если конкурент с тем же ключом
//     ещё не закоммитил вставку, оператор ждёт его завершения;
//  3. вставки не было → прочитать существующую строку (новый оператор — новый снимок, строка
//     конкурента видна): другой request_hash → ErrIdempotencyConflict (откат, баланс не меняется),
//     тот же → вернуть прежнюю операцию;
//  4. текущая сумма взносов портфеля в той же транзакции.
//
// Проверка ключа до транзакции не используется: единственная защита — UNIQUE в БД.
func (r *Repository) Contribute(ctx context.Context, in ContributionRow) (ContributionResult, error) {
	const attempts = 2
	var res ContributionResult
	var err error
	for i := 0; i < attempts; i++ {
		res, err = r.contributeOnce(ctx, in)
		if !errors.Is(err, errKeyRace) {
			return res, err
		}
	}
	return ContributionResult{}, fmt.Errorf("contribute: %w", err)
}

func (r *Repository) contributeOnce(ctx context.Context, in ContributionRow) (ContributionResult, error) {
	var res ContributionResult
	err := repository.WithTx(ctx, r.db, func(tx *sql.Tx) error {
		var one int
		err := tx.QueryRowContext(ctx,
			`SELECT 1 FROM portfolios WHERE id = $1 AND user_id = $2 FOR SHARE`,
			in.PortfolioID, in.UserID).Scan(&one)
		if errors.Is(err, sql.ErrNoRows) {
			return repository.ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("lock portfolio: %w", err)
		}

		res.Transaction, err = scanTransaction(tx.QueryRowContext(ctx,
			`INSERT INTO virtual_transactions
			     (portfolio_id, user_id, amount, operation_type, idempotency_key, request_hash)
			 VALUES ($1, $2, $3::numeric, $4, $5, $6)
			 ON CONFLICT (user_id, idempotency_key) DO NOTHING
			 RETURNING id, portfolio_id, amount::text, operation_type, created_at`,
			in.PortfolioID, in.UserID, in.Amount.String(), in.OperationType, in.IdempotencyKey, in.RequestHash))
		switch {
		case err == nil:
			res.Created = true
		case errors.Is(err, sql.ErrNoRows):
			var storedHash string
			row := tx.QueryRowContext(ctx,
				`SELECT id, portfolio_id, amount::text, operation_type, created_at, request_hash
				 FROM virtual_transactions WHERE user_id = $1 AND idempotency_key = $2`,
				in.UserID, in.IdempotencyKey)
			var t Transaction
			var amount string
			if err := row.Scan(&t.ID, &t.PortfolioID, &amount, &t.OperationType, &t.CreatedAt, &storedHash); err != nil {
				if errors.Is(err, sql.ErrNoRows) {
					// Конфликтующая строка исчезла (каскадное удаление) — повторить с начала.
					return errKeyRace
				}
				return fmt.Errorf("select existing transaction: %w", err)
			}
			if storedHash != in.RequestHash {
				return ErrIdempotencyConflict
			}
			if t.Amount, err = money.Parse(amount); err != nil {
				return fmt.Errorf("transaction %s amount %q: %w", t.ID, amount, err)
			}
			res.Transaction = t
		default:
			if c, ok := repository.UniqueViolation(err); ok && c == "vt_user_idempotency_key" {
				return errKeyRace
			}
			return fmt.Errorf("insert transaction: %w", err)
		}

		var total string
		if err := tx.QueryRowContext(ctx,
			`SELECT COALESCE(SUM(amount), 0)::numeric(16,2)::text
			 FROM virtual_transactions WHERE portfolio_id = $1 AND user_id = $2`,
			res.Transaction.PortfolioID, in.UserID).Scan(&total); err != nil {
			return fmt.Errorf("sum contributions: %w", err)
		}
		if res.TotalContributed, err = money.ParseTotal(total); err != nil {
			return fmt.Errorf("total %q: %w", total, err)
		}
		return nil
	})
	if err != nil {
		return ContributionResult{}, err
	}
	return res, nil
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
