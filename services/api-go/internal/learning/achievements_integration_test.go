//go:build integration

package learning_test

import (
	"net/http"
	"testing"

	"microinvest/api/internal/testutil"
)

const (
	achievementsPath = "/api/v1/achievements"
	progressPath     = "/api/v1/learning/progress"
)

func codesOf(t testing.TB, r testutil.Response) []string {
	t.Helper()
	out := []string{}
	for _, a := range r.JSON(t)["new_achievements"].([]any) {
		m := a.(map[string]any)
		if len(m) != 4 || m["title"] == "" || m["earned_at"] == "" {
			t.Fatalf("earned achievement: %v", m)
		}
		out = append(out, m["code"].(string))
	}
	return out
}

func sameCodes(a []string, b ...string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func userAchievements(t testing.TB, s *testutil.Server, token string) int {
	t.Helper()
	var n int
	if err := s.DB.QueryRow(`SELECT count(*) FROM user_achievements WHERE user_id = $1`, userIDOf(t, s, token)).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func progress(t testing.TB, s *testutil.Server, token string) map[string]any {
	t.Helper()
	r := s.Do(t, http.MethodGet, progressPath, token, nil)
	if r.Status != http.StatusOK {
		t.Fatalf("progress: %d %s", r.Status, r.Body)
	}
	testutil.AssertNoForbiddenKeys(t, r.Body)
	return r.JSON(t)
}

func TestAchievementsAndProgress(t *testing.T) {
	s := testutil.NewTestServer(t)
	_, token := testutil.MustRegister(t, s)

	wantProgress := func(passed, percent int) {
		t.Helper()
		p := progress(t, s, token)
		if len(p) != 3 || p["total_modules"] != float64(3) || p["passed_modules"] != float64(passed) || p["progress_percent"] != float64(percent) {
			t.Fatalf("progress = %v, want %d/%d%%", p, passed, percent)
		}
	}
	wantProgress(0, 0)

	// Список достижений нового пользователя: оба заблокированы, earned_at = null.
	list := s.Do(t, http.MethodGet, achievementsPath, token, nil)
	if list.Status != http.StatusOK {
		t.Fatalf("%d %s", list.Status, list.Body)
	}
	items := list.JSON(t)["items"].([]any)
	if len(items) != 2 {
		t.Fatalf("achievements: %s", list.Body)
	}
	for i, code := range []string{"FIRST_LESSON_PASSED", "THREE_LESSONS_PASSED"} {
		a := items[i].(map[string]any)
		if len(a) != 5 || a["code"] != code || a["unlocked"] != false || a["earned_at"] != nil {
			t.Fatalf("achievement %d: %v", i, a)
		}
	}

	m1, m2, m3 := seedModules[0], seedModules[1], seedModules[2]
	k1, k2, k3 := keyOf(t, s, m1), keyOf(t, s, m2), keyOf(t, s, m3)

	// FAIL не даёт наград и прогресса.
	if r := submit(t, s, token, m1, newKey(), answers(k1, 1)); r.Status != 201 || len(codesOf(t, r)) != 0 {
		t.Fatalf("fail: %d %s", r.Status, r.Body)
	}
	if n := userAchievements(t, s, token); n != 0 {
		t.Fatalf("FAIL awarded %d", n)
	}
	wantProgress(0, 0)

	// Первая успешная сдача → FIRST_LESSON_PASSED; повтор по ключу → тот же список.
	k := newKey()
	first := submit(t, s, token, m1, k, answers(k1, 3))
	if first.Status != 201 || !sameCodes(codesOf(t, first), "FIRST_LESSON_PASSED") {
		t.Fatalf("first pass: %d %s", first.Status, first.Body)
	}
	replay := submit(t, s, token, m1, k, answers(k1, 3))
	if replay.Status != 200 || !sameCodes(codesOf(t, replay), "FIRST_LESSON_PASSED") ||
		replay.JSON(t)["new_achievements"].([]any)[0].(map[string]any)["earned_at"] != first.JSON(t)["new_achievements"].([]any)[0].(map[string]any)["earned_at"] {
		t.Fatalf("replay: %d %s", replay.Status, replay.Body)
	}
	wantProgress(1, 33)

	// Повторная успешная сдача модуля 1 новым ключом — без новых наград.
	if r := submit(t, s, token, m1, newKey(), answers(k1, 2)); r.Status != 201 || len(codesOf(t, r)) != 0 {
		t.Fatalf("re-pass: %d %s", r.Status, r.Body)
	}
	if n := userAchievements(t, s, token); n != 1 {
		t.Fatalf("achievements = %d", n)
	}
	wantProgress(1, 33)

	if r := submit(t, s, token, m2, newKey(), answers(k2, 2)); r.Status != 201 || len(codesOf(t, r)) != 0 {
		t.Fatalf("module 2: %d %s", r.Status, r.Body)
	}
	wantProgress(2, 66)
	third := submit(t, s, token, m3, newKey(), answers(k3, 3))
	if third.Status != 201 || !sameCodes(codesOf(t, third), "THREE_LESSONS_PASSED") {
		t.Fatalf("module 3: %d %s", third.Status, third.Body)
	}
	wantProgress(3, 100)

	// source_attempt_id указывает на выдавшие попытки; earned_at стабилен между запросами.
	var src1, src3 string
	_ = s.DB.QueryRow(`SELECT source_attempt_id FROM user_achievements WHERE user_id = $1 AND achievement_code = 'FIRST_LESSON_PASSED'`, userIDOf(t, s, token)).Scan(&src1)
	_ = s.DB.QueryRow(`SELECT source_attempt_id FROM user_achievements WHERE user_id = $1 AND achievement_code = 'THREE_LESSONS_PASSED'`, userIDOf(t, s, token)).Scan(&src3)
	if src1 != first.JSON(t)["attempt_id"] || src3 != third.JSON(t)["attempt_id"] {
		t.Fatalf("source_attempt_id: %s %s", src1, src3)
	}
	a1 := s.Do(t, http.MethodGet, achievementsPath, token, nil)
	a2 := s.Do(t, http.MethodGet, achievementsPath, token, nil)
	if string(a1.Body) != string(a2.Body) {
		t.Fatal("achievements list unstable")
	}
	for _, it := range a1.JSON(t)["items"].([]any) {
		if a := it.(map[string]any); a["unlocked"] != true || a["earned_at"] == nil {
			t.Fatalf("not unlocked: %v", a)
		}
	}
	if r := s.Do(t, http.MethodGet, achievementsPath, "", nil); r.Status != http.StatusUnauthorized {
		t.Fatalf("no token: %d", r.Status)
	}
	if r := s.Do(t, http.MethodGet, progressPath, "", nil); r.Status != http.StatusUnauthorized {
		t.Fatalf("no token: %d", r.Status)
	}
}
