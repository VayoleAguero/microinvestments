//go:build integration

package learning_test

import (
	"net/http"
	"testing"

	"github.com/google/uuid"

	"microinvest/api/internal/testutil"
)

type qa struct{ question, correct, wrong string }

// keyOf читает ключ модуля прямо из БД (только тест): по вопросу — верный и один неверный вариант.
func keyOf(t testing.TB, s *testutil.Server, moduleID string) []qa {
	t.Helper()
	rows, err := s.DB.Query(`SELECT q.id,
			(SELECT o.id FROM quiz_options o WHERE o.question_id = q.id AND o.is_correct),
			(SELECT o.id FROM quiz_options o WHERE o.question_id = q.id AND NOT o.is_correct ORDER BY o.display_order LIMIT 1)
		FROM quiz_questions q WHERE q.module_id = $1 ORDER BY q.display_order`, moduleID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []qa
	for rows.Next() {
		var x qa
		if err := rows.Scan(&x.question, &x.correct, &x.wrong); err != nil {
			t.Fatal(err)
		}
		out = append(out, x)
	}
	if len(out) != 3 {
		t.Fatalf("module %s: %d questions", moduleID, len(out))
	}
	return out
}

// answers формирует тело попытки с correct верными ответами из трёх.
func answers(key []qa, correct int) map[string]any {
	list := make([]map[string]string, 0, len(key))
	for i, x := range key {
		opt := x.wrong
		if i < correct {
			opt = x.correct
		}
		list = append(list, map[string]string{"question_id": x.question, "option_id": opt})
	}
	return map[string]any{"answers": list}
}

func attemptsPath(moduleID string) string { return modulesPath + "/" + moduleID + "/attempts" }

func submit(t testing.TB, s *testutil.Server, token, moduleID, key string, body any) testutil.Response {
	t.Helper()
	var h map[string]string
	if key != "" {
		h = map[string]string{"Idempotency-Key": key}
	}
	return s.DoWithHeaders(t, http.MethodPost, attemptsPath(moduleID), token, h, body)
}

func newKey() string { return uuid.NewString() }

func attemptsCount(t testing.TB, s *testutil.Server, token string) int {
	t.Helper()
	var n int
	if err := s.DB.QueryRow(`SELECT count(*) FROM quiz_attempts WHERE user_id = $1`, userIDOf(t, s, token)).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func userIDOf(t testing.TB, s *testutil.Server, token string) string {
	t.Helper()
	return s.Do(t, http.MethodGet, "/api/v1/me", token, nil).JSON(t)["id"].(string)
}
