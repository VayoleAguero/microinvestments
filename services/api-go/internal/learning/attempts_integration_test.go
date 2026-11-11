//go:build integration

package learning_test

import (
	"net/http"
	"testing"

	"github.com/google/uuid"

	"microinvest/api/internal/testutil"
)

func TestAttemptScoringAndReplay(t *testing.T) {
	s := testutil.NewTestServer(t)
	_, token := testutil.MustRegister(t, s)
	m := seedModules[0]
	key := keyOf(t, s, m)

	for correct, wantPassed := range map[int]bool{1: false, 2: true, 3: true} {
		r := submit(t, s, token, m, newKey(), answers(key, correct))
		if r.Status != http.StatusCreated {
			t.Fatalf("%d/3: %d %s", correct, r.Status, r.Body)
		}
		testutil.AssertNoForbiddenKeys(t, r.Body)
		b := r.JSON(t)
		if len(b) != 7 || b["score"] != float64(correct) || b["total"] != float64(3) || b["passed"] != wantPassed || b["module_id"] != m {
			t.Fatalf("%d/3: %s", correct, r.Body)
		}
		if _, ok := b["new_achievements"].([]any); !ok {
			t.Fatalf("new_achievements must be an array: %s", r.Body)
		}
	}

	k := newKey()
	first := submit(t, s, token, m, k, answers(key, 3))
	before := attemptsCount(t, s, token)
	// Повтор тем же ключом, ответы в другом порядке — тот же нормализованный payload.
	body := answers(key, 3)
	list := body["answers"].([]map[string]string)
	list[0], list[2] = list[2], list[0]
	again := submit(t, s, token, m, k, body)
	if first.Status != http.StatusCreated || again.Status != http.StatusOK {
		t.Fatalf("first %d, replay %d %s", first.Status, again.Status, again.Body)
	}
	f, a := first.JSON(t), again.JSON(t)
	for _, field := range []string{"attempt_id", "created_at", "score", "passed"} {
		if f[field] != a[field] {
			t.Fatalf("replay differs on %s: %v vs %v", field, f[field], a[field])
		}
	}
	if attemptsCount(t, s, token) != before {
		t.Fatal("replay created a new attempt")
	}

	// Тот же ключ, другие ответы → 409; тот же ключ, другой модуль → 409.
	r := submit(t, s, token, m, k, answers(key, 1))
	if code, _ := r.ErrorCode(t); r.Status != http.StatusConflict || code != "IDEMPOTENCY_CONFLICT" {
		t.Fatalf("other answers: %d %s", r.Status, r.Body)
	}
	m2 := seedModules[1]
	if r := submit(t, s, token, m2, k, answers(keyOf(t, s, m2), 3)); r.Status != http.StatusConflict {
		t.Fatalf("same key, other module: %d %s", r.Status, r.Body)
	}
	if attemptsCount(t, s, token) != before {
		t.Fatal("conflicts created attempts")
	}
	var answersRows int
	_ = s.DB.QueryRow(`SELECT count(*) FROM quiz_attempt_answers WHERE attempt_id = $1`, f["attempt_id"]).Scan(&answersRows)
	if answersRows != 3 {
		t.Fatalf("attempt answers = %d", answersRows)
	}
}

func TestAttemptValidationCreatesNothing(t *testing.T) {
	s := testutil.NewTestServer(t)
	_, token := testutil.MustRegister(t, s)
	m := seedModules[0]
	key := keyOf(t, s, m)
	other := keyOf(t, s, seedModules[1])

	ans := func(pairs ...[2]string) map[string]any {
		list := []map[string]string{}
		for _, p := range pairs {
			list = append(list, map[string]string{"question_id": p[0], "option_id": p[1]})
		}
		return map[string]any{"answers": list}
	}
	q0, q1, q2 := key[0], key[1], key[2]
	cases := []struct {
		name   string
		key    string
		body   any
		status int
		field  string
	}{
		{"no key", "", answers(key, 3), 422, "Idempotency-Key"},
		{"no answers", newKey(), map[string]any{}, 422, "answers"},
		{"empty answers", newKey(), ans(), 422, "answers"},
		{"not all questions", newKey(), ans([2]string{q0.question, q0.correct}, [2]string{q1.question, q1.correct}), 422, "answers"},
		{"duplicate", newKey(), ans([2]string{q0.question, q0.correct}, [2]string{q0.question, q0.wrong}, [2]string{q1.question, q1.correct}), 422, "answers[1].question_id"},
		{"foreign question", newKey(), ans([2]string{q0.question, q0.correct}, [2]string{other[0].question, other[0].correct}, [2]string{q2.question, q2.correct}), 422, "answers[1].question_id"},
		{"option of other question", newKey(), ans([2]string{q0.question, q1.correct}, [2]string{q1.question, q1.correct}, [2]string{q2.question, q2.correct}), 422, "answers[0].option_id"},
		{"option of other module", newKey(), ans([2]string{q0.question, q0.correct}, [2]string{q1.question, other[1].correct}, [2]string{q2.question, q2.correct}), 422, "answers[1].option_id"},
		{"bad uuid", newKey(), ans([2]string{"x", q0.correct}), 422, "answers[0].question_id"},
		{"score from client", newKey(), map[string]any{"answers": answers(key, 3)["answers"], "score": 3}, 422, "score"},
		{"passed from client", newKey(), map[string]any{"answers": answers(key, 0)["answers"], "passed": true}, 422, "passed"},
	}
	for _, c := range cases {
		r := submit(t, s, token, m, c.key, c.body)
		if r.Status != c.status {
			t.Errorf("%s: %d %s", c.name, r.Status, r.Body)
			continue
		}
		if code, field := r.ErrorCode(t); code != "VALIDATION_ERROR" || field != c.field {
			t.Errorf("%s: %s %q, want %q", c.name, code, field, c.field)
		}
	}
	for _, mod := range []string{uuid.NewString()} {
		if r := submit(t, s, token, mod, newKey(), answers(key, 3)); r.Status != http.StatusNotFound {
			t.Errorf("unknown module: %d", r.Status)
		}
	}
	if r := submit(t, s, "", m, newKey(), answers(key, 3)); r.Status != http.StatusUnauthorized {
		t.Errorf("no token: %d", r.Status)
	}
	if n := attemptsCount(t, s, token); n != 0 {
		t.Fatalf("invalid requests created %d attempts", n)
	}
}
