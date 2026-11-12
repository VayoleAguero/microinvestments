//go:build integration

package learning_test

import (
	"net/http"
	"sort"
	"strings"
	"testing"

	"microinvest/api/internal/testutil"
)

const (
	achievementsPath = "/api/v1/achievements"
	progressPath     = "/api/v1/learning/progress"

	FirstLesson     = "FIRST_LESSON_PASSED"
	ThreeLessons    = "THREE_LESSONS_PASSED"
	HalfCourse      = "HALF_COURSE"
	CourseCompleted = "COURSE_COMPLETED"
)

func upperSnake(slug string) string { return strings.ToUpper(strings.ReplaceAll(slug, "-", "_")) }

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

// sameCodes сравнивает наборы кодов; new_achievements упорядочен по code.
func sameCodes(a []string, b ...string) bool {
	sort.Strings(b)
	return strings.Join(a, ",") == strings.Join(b, ",")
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

// Весь курс по порядку: на каждом шаге — ожидаемые новые достижения и прогресс.
func TestAchievementsAndProgressThroughCourse(t *testing.T) {
	s := testutil.NewTestServer(t)
	_, token := testutil.MustRegister(t, s)
	c := course(t, s)

	wantProgress := func(passed, passedUnits int) {
		t.Helper()
		p := progress(t, s, token)
		if len(p) != 5 || p["total_modules"] != float64(courseModules) || p["passed_modules"] != float64(passed) ||
			p["progress_percent"] != float64(passed*100/courseModules) ||
			p["total_units"] != float64(courseUnits) || p["passed_units"] != float64(passedUnits) {
			t.Fatalf("progress = %v, want %d modules, %d units", p, passed, passedUnits)
		}
	}
	wantProgress(0, 0)

	// Справочник нового пользователя: 4 за уроки и курс + 3 за серии + 5 за разделы, все заблокированы.
	list := s.Do(t, http.MethodGet, achievementsPath, token, nil)
	if list.Status != http.StatusOK {
		t.Fatalf("%d %s", list.Status, list.Body)
	}
	items := list.JSON(t)["items"].([]any)
	if len(items) != 7+courseUnits {
		t.Fatalf("achievements: %s", list.Body)
	}
	for i, it := range items {
		a := it.(map[string]any)
		if len(a) != 5 || a["unlocked"] != false || a["earned_at"] != nil {
			t.Fatalf("achievement %d: %v", i, a)
		}
	}

	m1, k1 := c[0].id, keyOf(t, s, c[0].id)
	// FAIL не даёт наград и прогресса.
	if r := submit(t, s, token, m1, newKey(), answers(k1, 2)); r.Status != 201 || len(codesOf(t, r)) != 0 {
		t.Fatalf("fail: %d %s", r.Status, r.Body)
	}
	if n := userAchievements(t, s, token); n != 0 {
		t.Fatalf("FAIL awarded %d", n)
	}
	wantProgress(0, 0)

	// Первая успешная сдача → FIRST_LESSON_PASSED; повтор по ключу → тот же список и earned_at.
	k := newKey()
	first := submit(t, s, token, m1, k, answers(k1, 5))
	if first.Status != 201 || !sameCodes(codesOf(t, first), FirstLesson) {
		t.Fatalf("first pass: %d %s", first.Status, first.Body)
	}
	replay := submit(t, s, token, m1, k, answers(k1, 5))
	earnedAt := func(r testutil.Response) any {
		return r.JSON(t)["new_achievements"].([]any)[0].(map[string]any)["earned_at"]
	}
	if replay.Status != 200 || !sameCodes(codesOf(t, replay), FirstLesson) || earnedAt(replay) != earnedAt(first) {
		t.Fatalf("replay: %d %s", replay.Status, replay.Body)
	}
	wantProgress(1, 0)

	// Повторная успешная сдача модуля 1 новым ключом — без новых наград.
	if r := submit(t, s, token, m1, newKey(), answers(k1, 3)); r.Status != 201 || len(codesOf(t, r)) != 0 {
		t.Fatalf("re-pass: %d %s", r.Status, r.Body)
	}
	wantProgress(1, 0)

	// Остальные уроки по порядку.
	sources := map[string]string{FirstLesson: first.JSON(t)["attempt_id"].(string)}
	passedUnits := 0
	for i := 1; i < len(c); i++ {
		r := passModules(t, s, token, []string{c[i].id})[0]
		passed := i + 1
		var want []string
		switch passed {
		case 3:
			want = append(want, ThreeLessons)
		case 9:
			want = append(want, HalfCourse)
		case courseModules:
			want = append(want, CourseCompleted)
		}
		if c[i].lastInUnit {
			want = append(want, "UNIT_COMPLETED_"+upperSnake(c[i].unitSlug))
			passedUnits++
		}
		if got := codesOf(t, r); !sameCodes(got, want...) {
			t.Fatalf("lesson %d (%s): awarded %v, want %v", passed, c[i].unitSlug, got, want)
		}
		for _, code := range want {
			sources[code] = r.JSON(t)["attempt_id"].(string)
		}
		wantProgress(passed, passedUnits)
	}
	if passedUnits != courseUnits {
		t.Fatalf("units completed: %d", passedUnits)
	}

	// source_attempt_id указывает на выдавшие попытки; earned_at стабилен между запросами.
	for code, attempt := range sources {
		var src string
		_ = s.DB.QueryRow(`SELECT source_attempt_id FROM user_achievements WHERE user_id = $1 AND achievement_code = $2`,
			userIDOf(t, s, token), code).Scan(&src)
		if src != attempt {
			t.Fatalf("%s source_attempt_id = %s, want %s", code, src, attempt)
		}
	}
	a1 := s.Do(t, http.MethodGet, achievementsPath, token, nil)
	a2 := s.Do(t, http.MethodGet, achievementsPath, token, nil)
	if string(a1.Body) != string(a2.Body) {
		t.Fatal("achievements list unstable")
	}
	for _, it := range a1.JSON(t)["items"].([]any) {
		a := it.(map[string]any)
		if strings.HasPrefix(a["code"].(string), "STREAK_") {
			continue // серии — за дни подряд, здесь весь курс за один день
		}
		if a["unlocked"] != true || a["earned_at"] == nil {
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
