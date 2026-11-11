package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// ErrNotFound — запись не найдена (или принадлежит другому пользователю).
var ErrNotFound = errors.New("not found")

// ErrEmailTaken — email уже зарегистрирован (users_email_key).
var ErrEmailTaken = errors.New("email already registered")

// User — строка таблицы users.
type User struct {
	ID           uuid.UUID
	Email        string
	PasswordHash string
	CreatedAt    time.Time
}

// Users — доступ к users/portfolios.
type Users struct {
	db *sql.DB
	// insertPortfolioSQL вынесен в поле, чтобы integration-тест мог вызвать реальную ошибку
	// второго INSERT и проверить откат пользователя.
	insertPortfolioSQL string
}

const defaultInsertPortfolioSQL = `INSERT INTO portfolios (user_id) VALUES ($1)`

// NewUsers создаёт репозиторий.
func NewUsers(db *sql.DB) *Users {
	return &Users{db: db, insertPortfolioSQL: defaultInsertPortfolioSQL}
}

// CreateWithPortfolio в одной транзакции создаёт пользователя и его учебный портфель.
func (u *Users) CreateWithPortfolio(ctx context.Context, email, passwordHash string) (User, error) {
	var user User
	err := WithTx(ctx, u.db, func(tx *sql.Tx) error {
		err := tx.QueryRowContext(ctx,
			`INSERT INTO users (email, password_hash) VALUES ($1, $2) RETURNING id, email, created_at`,
			email, passwordHash,
		).Scan(&user.ID, &user.Email, &user.CreatedAt)
		if err != nil {
			if c, ok := UniqueViolation(err); ok && c == "users_email_key" {
				return ErrEmailTaken
			}
			return fmt.Errorf("insert user: %w", err)
		}
		if _, err := tx.ExecContext(ctx, u.insertPortfolioSQL, user.ID); err != nil {
			return fmt.Errorf("insert portfolio: %w", err)
		}
		return nil
	})
	if err != nil {
		return User{}, err
	}
	return user, nil
}

// ByEmail возвращает пользователя по нормализованному email.
func (u *Users) ByEmail(ctx context.Context, email string) (User, error) {
	var user User
	err := u.db.QueryRowContext(ctx,
		`SELECT id, email, password_hash, created_at FROM users WHERE email = $1`, email,
	).Scan(&user.ID, &user.Email, &user.PasswordHash, &user.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrNotFound
	}
	if err != nil {
		return User{}, fmt.Errorf("select user by email: %w", err)
	}
	return user, nil
}

// ByID возвращает пользователя (без хэша пароля).
func (u *Users) ByID(ctx context.Context, id uuid.UUID) (User, error) {
	var user User
	err := u.db.QueryRowContext(ctx,
		`SELECT id, email, created_at FROM users WHERE id = $1`, id,
	).Scan(&user.ID, &user.Email, &user.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrNotFound
	}
	if err != nil {
		return User{}, fmt.Errorf("select user by id: %w", err)
	}
	return user, nil
}
