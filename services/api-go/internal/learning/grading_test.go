package learning

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/google/uuid"

	"microinvest/api/internal/apperr"
)

// testKey — модуль из 3 вопросов по 3 варианта; верный — первый вариант каждого вопроса.
func testKey() (answerKey, [3]uuid.UUID, [3][3]uuid.UUID) {
	k := newAnswerKey()
	var qs [3]uuid.UUID
	var os [3][3]uuid.UUID
	for i := range qs {
		qs[i] = uuid.New()
		for j := range os[i] {
			os[i][j] = uuid.New()
			k.add(qs[i], os[i][j], j == 0)
		}
	}
	return k, qs, os
}

func answersWithCorrect(qs [3]uuid.UUID, os [3][3]uuid.UUID, correct int) []Answer {
	out := make([]Answer, 3)
	for i := range qs {
		opt := os[i][1] // неверный
		if i < correct {
			opt = os[i][0]
		}
		out[i] = Answer{QuestionID: qs[i], OptionID: opt}
	}
	return out
}

func TestGradeScoresAndPassThreshold(t *testing.T) {
	k, qs, os := testKey()
	for correct, wantPassed := range map[int]bool{0: false, 1: false, 2: true, 3: true} {
		score, total, err := k.grade(answersWithCorrect(qs, os, correct))
		if err != nil || score != correct || total != 3 {
			t.Fatalf("correct=%d: score=%d total=%d err=%v", correct, score, total, err)
		}
		if got := isPassed(score, total, 60); got != wantPassed {
			t.Errorf("%d/3 passed=%v, want %v", correct, got, wantPassed)
		}
	}
}

func TestIsPassedBoundary(t *testing.T) {
	// score*100 >= total*60: 3/5 = 60% проходит, 5/9 ≈ 55.6% — нет, 6/10 — да, 59/100 — нет.
	cases := []struct {
		score, total int
		want         bool
	}{{3, 5, true}, {2, 5, false}, {5, 9, false}, {6, 10, true}, {59, 100, false}, {60, 100, true}, {2, 3, true}, {1, 3, false}}
	for _, c := range cases {
		if got := isPassed(c.score, c.total, 60); got != c.want {
			t.Errorf("%d/%d: %v, want %v", c.score, c.total, got, c.want)
		}
	}
	if isPassed(2, 3, 70) {
		t.Error("PASS_PERCENT=70: 2/3 must fail")
	}
}

func TestGradeValidation(t *testing.T) {
	k, qs, os := testKey()
	foreign := uuid.New()
	cases := []struct {
		name    string
		answers []Answer
		field   string
	}{
		{"empty", nil, "answers"},
		{"missing one", []Answer{{qs[0], os[0][0]}, {qs[1], os[1][0]}}, "answers"},
		{"duplicate question", []Answer{{qs[0], os[0][0]}, {qs[0], os[0][1]}, {qs[1], os[1][0]}}, "answers[1].question_id"},
		{"foreign question", []Answer{{qs[0], os[0][0]}, {foreign, os[1][0]}, {qs[2], os[2][0]}}, "answers[1].question_id"},
		{"unknown option", []Answer{{qs[0], os[0][0]}, {qs[1], foreign}, {qs[2], os[2][0]}}, "answers[1].option_id"},
		{"option of other question", []Answer{{qs[0], os[0][0]}, {qs[1], os[1][0]}, {qs[2], os[0][1]}}, "answers[2].option_id"},
		{"too many", append(answersWithCorrect(qs, os, 3), Answer{qs[0], os[0][0]}), "answers[3].question_id"},
	}
	for _, c := range cases {
		_, _, err := k.grade(c.answers)
		ae, ok := apperr.As(err)
		if !ok || ae.Kind != apperr.KindValidation || ae.Field != c.field {
			t.Errorf("%s: got %v, want 422 on %s", c.name, err, c.field)
		}
	}
}

func TestAttemptHash(t *testing.T) {
	_, qs, os := testKey()
	user, module := uuid.New(), uuid.New()
	a := answersWithCorrect(qs, os, 2)
	reversed := []Answer{a[2], a[1], a[0]}
	h := attemptHash(user, module, a)
	if len(h) != 64 || attemptHash(user, module, reversed) != h {
		t.Fatal("hash must not depend on answer order")
	}
	if attemptHash(user, module, answersWithCorrect(qs, os, 3)) == h {
		t.Error("hash ignores answers")
	}
	if attemptHash(uuid.New(), module, a) == h || attemptHash(user, uuid.New(), a) == h {
		t.Error("hash ignores user or module")
	}
}

func TestPublicDTOsHaveNoCorrectnessField(t *testing.T) {
	// Структурная гарантия: в публичных типах нет полей о правильности, а внутренний
	// gradingOption при сериализации не раскрывает ничего (нет экспортируемых полей).
	for _, typ := range []reflect.Type{reflect.TypeOf(PublicOption{}), reflect.TypeOf(PublicQuestion{}),
		reflect.TypeOf(ModuleDetail{}), reflect.TypeOf(ModuleSummary{})} {
		for i := 0; i < typ.NumField(); i++ {
			if tag := typ.Field(i).Tag.Get("json"); tag == "is_correct" || tag == "correct" {
				t.Fatalf("%s exposes %s", typ.Name(), tag)
			}
		}
	}
	b, _ := json.Marshal(gradingOption{questionID: uuid.New(), isCorrect: true})
	if string(b) != "{}" {
		t.Fatalf("gradingOption serialized as %s", b)
	}
}

func TestResultsFollowQuestionOrder(t *testing.T) {
	k, qs, os := testKey()
	k.explain(qs[1], "потому что")
	// Ответы в обратном порядке: разбор всё равно в порядке вопросов модуля.
	ans := answersWithCorrect(qs, os, 2)
	ans[0], ans[2] = ans[2], ans[0]
	res := k.results(ans)
	if len(res) != 3 {
		t.Fatalf("results: %v", res)
	}
	for i, r := range res {
		if r.QuestionID != qs[i].String() || r.CorrectOptionID != os[i][0].String() || r.Correct != (i < 2) {
			t.Errorf("result %d: %+v", i, r)
		}
	}
	if res[1].Explanation != "потому что" || res[2].SelectedOptionID != os[2][1].String() {
		t.Errorf("results: %+v", res)
	}
}

func TestModuleStatus(t *testing.T) {
	yes, no := true, false
	cases := []struct {
		passed bool
		prev   *bool
		want   string
	}{{false, nil, StatusNotStarted}, {true, nil, StatusPassed}, {false, &yes, StatusNotStarted}, {false, &no, StatusLocked}, {true, &no, StatusPassed}}
	for _, c := range cases {
		if got := moduleStatus(c.passed, c.prev); got != c.want {
			t.Errorf("moduleStatus(%v, %v) = %s, want %s", c.passed, c.prev, got, c.want)
		}
	}
}
