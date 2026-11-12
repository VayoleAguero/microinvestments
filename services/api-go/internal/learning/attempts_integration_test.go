//go:build integration

package learning_test

import (
	"net/http"
	"testing"

	"github.com/google/uuid"

	"microinvest/api/internal/testutil"
)

func TestAttemptScoringResultsAndReplay(t *testing.T) {
	s := testutil.NewTestServer(t)
	_, token := testutil.MustRegister(t, s)
	ids := moduleIDs(t, s)
	m := ids[0]
	key := keyOf(t, s, m)

	// PASS_PERCENT = 60: 3/5 — проходит, 2/5 — нет.
	for correct, wantPassed := range map[int]bool{0: false, 2: false, 3: true, 5: true} {
		r := submit(t, s, token, m, newKey(), answers(key, correct))
		if r.Status != http.StatusCreated {
			t.Fatalf("%d/5: %d %s", correct, r.Status, r.Body)
		}
		testutil.AssertNoForbiddenKeysOutside(t, r.Body, "results")
		b := r.JSON(t)
		if len(b) != 8 || b["score"] != float64(correct) || b["total"] != float64(questionsPerModule) || b["passed"] != wantPassed || b["module_id"] != m {
			t.Fatalf("%d/5: %s", correct, r.Body)
		}
		if _, ok := b["new_achievements"].([]any); !ok {
			t.Fatalf("new_achievements must be an array: %s", r.Body)
		}
		// Разбор: по вопросу в порядке модуля, выбранный и верный вариант, пояснение.
		results := b["results"].([]any)
		if len(results) != questionsPerModule {
			t.Fatalf("results: %s", r.Body)
		}
		for i, x := range results {
			res := x.(map[string]any)
			wantCorrect := i < correct
			wantSelected := key[i].wrong
			if wantCorrect {
				wantSelected = key[i].correct
			}
			if len(res) != 5 || res["question_id"] != key[i].question || res["correct"] != wantCorrect ||
				res["selected_option_id"] != wantSelected || res["correct_option_id"] != key[i].correct || res["explanation"] == "" {
				t.Fatalf("%d/5 result %d: %v", correct, i, res)
			}
		}
	}

	k := newKey()
	first := submit(t, s, token, m, k, answers(key, 5))
	before := attemptsCount(t, s, token)
	// Повтор тем же ключом, ответы в другом порядке — тот же нормализованный payload.
	body := answers(key, 5)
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
	if res := a["results"].([]any); len(res) != questionsPerModule || res[0].(map[string]any)["question_id"] != key[0].question {
		t.Fatalf("replay results: %s", again.Body)
	}
	if attemptsCount(t, s, token) != before {
		t.Fatal("replay created a new attempt")
	}

	// Тот же ключ, другие ответы → 409; тот же ключ, другой (уже открытый) модуль → 409.
	r := submit(t, s, token, m, k, answers(key, 1))
	if code, _ := r.ErrorCode(t); r.Status != http.StatusConflict || code != "IDEMPOTENCY_CONFLICT" {
		t.Fatalf("other answers: %d %s", r.Status, r.Body)
	}
	m2 := ids[1]
	r = submit(t, s, token, m2, k, answers(keyOf(t, s, m2), 5))
	if code, _ := r.ErrorCode(t); r.Status != http.StatusConflict || code != "IDEMPOTENCY_CONFLICT" {
		t.Fatalf("same key, other module: %d %s", r.Status, r.Body)
	}
	if attemptsCount(t, s, token) != before {
		t.Fatal("conflicts created attempts")
	}
	var answersRows int
	_ = s.DB.QueryRow(`SELECT count(*) FROM quiz_attempt_answers WHERE attempt_id = $1`, f["attempt_id"]).Scan(&answersRows)
	if answersRows != questionsPerModule {
		t.Fatalf("attempt answers = %d", answersRows)
	}
}

// Модуль открывается только после прохождения предыдущего; FAIL предыдущего не открывает.
// Отказ 409 MODULE_LOCKED проверяется до оценки и ничего не сохраняет.
func TestLockedModuleRejected(t *testing.T) {
	s := testutil.NewTestServer(t)
	_, token := testutil.MustRegister(t, s)
	ids := moduleIDs(t, s)
	locked := func(id string) {
		t.Helper()
		// Даже заведомо невалидный набор ответов: блокировка проверяется раньше оценки.
		bogus := map[string]any{"answers": []map[string]string{{"question_id": uuid.NewString(), "option_id": uuid.NewString()}}}
		r := submit(t, s, token, id, newKey(), bogus)
		if code, _ := r.ErrorCode(t); r.Status != http.StatusConflict || code != "MODULE_LOCKED" {
			t.Fatalf("%s: %d %s", id, r.Status, r.Body)
		}
	}
	locked(ids[1])
	locked(ids[courseModules-1])
	if r := submit(t, s, token, ids[0], newKey(), answers(keyOf(t, s, ids[0]), 2)); r.Status != http.StatusCreated || r.JSON(t)["passed"] != false {
		t.Fatalf("fail first: %d %s", r.Status, r.Body)
	}
	locked(ids[1])
	if n := attemptsCount(t, s, token); n != 1 {
		t.Fatalf("locked submissions created attempts: %d", n)
	}
	passModules(t, s, token, ids[:2])
	locked(ids[3])
	if st := s.Do(t, http.MethodGet, modulesPath+"/"+ids[2], token, nil).JSON(t)["status"]; st != "not_started" {
		t.Fatalf("third module after two passes: %v", st)
	}
}

func TestAttemptValidationCreatesNothing(t *testing.T) {
	s := testutil.NewTestServer(t)
	_, token := testutil.MustRegister(t, s)
	ids := moduleIDs(t, s)
	m := ids[0]
	key := keyOf(t, s, m)
	other := keyOf(t, s, ids[1])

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
		{"no key", "", answers(key, 5), 422, "Idempotency-Key"},
		{"no answers", newKey(), map[string]any{}, 422, "answers"},
		{"empty answers", newKey(), ans(), 422, "answers"},
		{"not all questions", newKey(), ans([2]string{q0.question, q0.correct}, [2]string{q1.question, q1.correct}), 422, "answers"},
		{"duplicate", newKey(), ans([2]string{q0.question, q0.correct}, [2]string{q0.question, q0.wrong}, [2]string{q1.question, q1.correct}), 422, "answers[1].question_id"},
		{"foreign question", newKey(), ans([2]string{q0.question, q0.correct}, [2]string{other[0].question, other[0].correct}, [2]string{q2.question, q2.correct}), 422, "answers[1].question_id"},
		{"option of other question", newKey(), ans([2]string{q0.question, q1.correct}, [2]string{q1.question, q1.correct}, [2]string{q2.question, q2.correct}), 422, "answers[0].option_id"},
		{"option of other module", newKey(), ans([2]string{q0.question, q0.correct}, [2]string{q1.question, other[1].correct}, [2]string{q2.question, q2.correct}), 422, "answers[1].option_id"},
		{"bad uuid", newKey(), ans([2]string{"x", q0.correct}), 422, "answers[0].question_id"},
		{"score from client", newKey(), map[string]any{"answers": answers(key, 5)["answers"], "score": 5}, 422, "score"},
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
	if r := submit(t, s, token, uuid.NewString(), newKey(), answers(key, 5)); r.Status != http.StatusNotFound {
		t.Errorf("unknown module: %d", r.Status)
	}
	if r := submit(t, s, "", m, newKey(), answers(key, 5)); r.Status != http.StatusUnauthorized {
		t.Errorf("no token: %d", r.Status)
	}
	if n := attemptsCount(t, s, token); n != 0 {
		t.Fatalf("invalid requests created %d attempts", n)
	}
}
