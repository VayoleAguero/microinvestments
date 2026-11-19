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
		if len(p) != 5 || p["total_modules"] != float64(allModules) || p["passed_modules"] != float64(passed) ||
			p["progress_percent"] != float64(passed*100/allModules) ||
			p["total_units"] != float64(allUnits) || p["passed_units"] != float64(passedUnits) {
			t.Fatalf("progress = %v, want %d modules, %d units", p, passed, passedUnits)
		}
	}
	wantProgress(0, 0)

	// Справочник нового пользователя: 3 за число уроков + 2 за курсы + по одному за раздел, все заблокированы.
	list := s.Do(t, http.MethodGet, achievementsPath, token, nil)
	if list.Status != http.StatusOK {
		t.Fatalf("%d %s", list.Status, list.Body)
	}
	items := list.JSON(t)["items"].([]any)
	if len(items) != 5+allUnits {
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
	// Открыты ровно достижения первого курса; награды курса инвестирования (E5) ещё закрыты.
	for _, it := range a1.JSON(t)["items"].([]any) {
		a := it.(map[string]any)
		_, earned := sources[a["code"].(string)]
		if a["unlocked"] != earned || (a["earned_at"] != nil) != earned {
			t.Fatalf("achievement %v: unlocked=%v, want %v", a["code"], a["unlocked"], earned)
		}
	}
	if len(sources) != 4+courseUnits {
		t.Fatalf("earned %d achievements, want %d", len(sources), 4+courseUnits)
	}
	if r := s.Do(t, http.MethodGet, achievementsPath, "", nil); r.Status != http.StatusUnauthorized {
		t.Fatalf("no token: %d", r.Status)
	}
	if r := s.Do(t, http.MethodGet, progressPath, "", nil); r.Status != http.StatusUnauthorized {
		t.Fatalf("no token: %d", r.Status)
	}
}

// E5: у курса инвестирования своя цепочка открытия — его можно пройти целиком, не начиная
// первый курс; за него выдаются достижения разделов и COURSE_COMPLETED_INVESTING_MASTERS,
// а COURSE_COMPLETED первого курса — нет.
func TestInvestingCourseIndependentChain(t *testing.T) {
	s := testutil.NewTestServer(t)
	_, token := testutil.MustRegister(t, s)
	var inv []courseModule
	all := allCourseModules(t, s)
	second := all[courseModules].courseID
	for _, m := range all {
		if m.courseID == second {
			inv = append(inv, m)
		}
	}
	if len(inv) != mastersModules || !inv[0].firstInCourse {
		t.Fatalf("investing course: %d modules", len(inv))
	}
	// Второй урок закрыт, пока не пройден первый урок этого курса.
	r := submit(t, s, token, inv[1].id, newKey(), answers(keyOf(t, s, inv[1].id), 5))
	if code, _ := r.ErrorCode(t); r.Status != http.StatusConflict || code != "MODULE_LOCKED" {
		t.Fatalf("locked second lesson: %d %s", r.Status, r.Body)
	}
	var got []string
	for i, m := range inv {
		resp := passModules(t, s, token, []string{m.id})[0]
		got = append(got, codesOf(t, resp)...)
		if i == len(inv)-1 && !sameCodes(codesOf(t, resp), "COURSE_COMPLETED_INVESTING_MASTERS", "UNIT_COMPLETED_"+upperSnake(m.unitSlug)) {
			t.Fatalf("last lesson: %s", resp.Body)
		}
	}
	for _, code := range got {
		if code == CourseCompleted {
			t.Fatalf("COURSE_COMPLETED выдан за другой курс: %v", got)
		}
	}
	// Первый курс не затронут: его первый урок открыт, второй — закрыт.
	first := course(t, s)
	statuses := map[string]string{}
	for _, it := range s.Do(t, http.MethodGet, modulesPath+"?limit=100", token, nil).JSON(t)["items"].([]any) {
		m := it.(map[string]any)
		statuses[m["id"].(string)] = m["status"].(string)
	}
	if statuses[first[0].id] != "not_started" || statuses[first[1].id] != "locked" {
		t.Fatalf("first course statuses: %s, %s", statuses[first[0].id], statuses[first[1].id])
	}
}
