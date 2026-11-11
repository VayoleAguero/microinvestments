//go:build integration

package repository

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func testUsers(t *testing.T) *Users {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("НЕ ЗАПУСКАЛОСЬ: TEST_DATABASE_URL не задан")
	}
	if !strings.Contains(dsn, "_test") {
		t.Fatal("TEST_DATABASE_URL должен указывать на *_test БД")
	}
	db, err := Open(context.Background(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return NewUsers(db)
}

const testHash = "$argon2id$v=19$m=1024,t=1,p=1$c2FsdHNhbHRzYWx0$a2V5a2V5a2V5a2V5a2V5a2V5a2V5a2V5"

// Принудительная ошибка второго INSERT (валюта ≠ RUB нарушает CHECK) должна откатить пользователя.
func TestCreateWithPortfolioRollsBackUserOnPortfolioFailure(t *testing.T) {
	u := testUsers(t)
	u.insertPortfolioSQL = `INSERT INTO portfolios (user_id, base_currency) VALUES ($1, 'USD')`
	email := "rollback-" + uuid.NewString()[:8] + "@example.org"

	if _, err := u.CreateWithPortfolio(context.Background(), email, testHash); err == nil {
		t.Fatal("expected portfolio insert failure")
	}
	if _, err := u.ByEmail(context.Background(), email); !errors.Is(err, ErrNotFound) {
		t.Fatalf("user must be rolled back, got err=%v", err)
	}
}

func TestCreateWithPortfolioDuplicate(t *testing.T) {
	u := testUsers(t)
	email := "dup-" + uuid.NewString()[:8] + "@example.org"
	if _, err := u.CreateWithPortfolio(context.Background(), email, testHash); err != nil {
		t.Fatal(err)
	}
	if _, err := u.CreateWithPortfolio(context.Background(), email, testHash); !errors.Is(err, ErrEmailTaken) {
		t.Fatalf("want ErrEmailTaken, got %v", err)
	}
}
