//go:build integration

package learning_test

import (
	"net/http"
	"testing"

	"github.com/google/uuid"

	"microinvest/api/internal/testutil"
)

const (
	questionsPerModule = 5
	// courseModules, courseUnits — первый курс «Финансовая грамотность»; allModules — все курсы (E5).
	courseModules = 17
	courseUnits   = 5
	allModules    = 45
	allUnits      = 12
	// mastersModules — второй курс «Уроки великих инвесторов» (E5); третий — «Практика инвестирования» (E8).
	mastersModules = 16
)

type qa struct{ question, correct, wrong string }

// courseModule — модуль курса в порядке прохождения (только для тестов, из БД).
type courseModule struct {
	id, unitSlug, courseID    string
	lastInUnit, firstInCourse bool
}

// allCourseModules — опубликованные модули всех курсов в порядке display_order.
func allCourseModules(t testing.TB, s *testutil.Server) []courseModule {
	t.Helper()
	rows, err := s.DB.Query(`SELECT m.id, u.slug, u.course_id,
			m.display_order = max(m.display_order) OVER (PARTITION BY m.unit_id),
			m.display_order = min(m.display_order) OVER (PARTITION BY u.course_id)
		FROM learning_modules m JOIN learning_units u ON u.id = m.unit_id
		WHERE m.is_published ORDER BY m.display_order`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []courseModule
	for rows.Next() {
		var m courseModule
		if err := rows.Scan(&m.id, &m.unitSlug, &m.courseID, &m.lastInUnit, &m.firstInCourse); err != nil {
			t.Fatal(err)
		}
		out = append(out, m)
	}
	if len(out) != allModules {
		t.Fatalf("courses: %d modules", len(out))
	}
	return out
}

// course — модули первого курса (по нему идут сценарии P6/E1) в порядке прохождения.
func course(t testing.TB, s *testutil.Server) []courseModule {
	t.Helper()
	all := allCourseModules(t, s)
	var out []courseModule
	for _, m := range all {
		if m.courseID == all[0].courseID {
			out = append(out, m)
		}
	}
	if len(out) != courseModules {
		t.Fatalf("course: %d modules", len(out))
	}
	return out
}

// moduleIDs — идентификаторы модулей курса по порядку.
func moduleIDs(t testing.TB, s *testutil.Server) []string {
	t.Helper()
	var ids []string
	for _, m := range course(t, s) {
		ids = append(ids, m.id)
	}
	return ids
}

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
	if len(out) != questionsPerModule {
		t.Fatalf("module %s: %d questions", moduleID, len(out))
	}
	return out
}

// answers формирует тело попытки: первые correct ответов верные, остальные — нет.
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

// passModules последовательно сдаёт (на 5/5) модули ids и возвращает ответы.
func passModules(t testing.TB, s *testutil.Server, token string, ids []string) []testutil.Response {
	t.Helper()
	out := make([]testutil.Response, 0, len(ids))
	for _, id := range ids {
		r := submit(t, s, token, id, newKey(), answers(keyOf(t, s, id), questionsPerModule))
		if r.Status != http.StatusCreated || r.JSON(t)["passed"] != true {
			t.Fatalf("pass %s: %d %s", id, r.Status, r.Body)
		}
		out = append(out, r)
	}
	return out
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
