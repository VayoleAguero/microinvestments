//go:build integration

package learning_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"

	"microinvest/api/internal/testutil"
)

const (
	modulesPath = "/api/v1/learning/modules"
	coursePath  = "/api/v1/learning/course"
)

func TestListModulesSequentialLock(t *testing.T) {
	s := testutil.NewTestServer(t)
	_, token := testutil.MustRegister(t, s)
	all := allCourseModules(t, s)
	resp := s.Do(t, http.MethodGet, modulesPath+"?limit=100", token, nil)
	if resp.Status != http.StatusOK {
		t.Fatalf("%d %s", resp.Status, resp.Body)
	}
	testutil.AssertNoForbiddenKeys(t, resp.Body)
	page := resp.JSON(t)
	items := page["items"].([]any)
	if len(items) != allModules || page["has_more"] != false {
		t.Fatalf("modules: %s", resp.Body)
	}
	for i, it := range items {
		m := it.(map[string]any)
		want := "locked" // первый модуль каждого курса открыт (E5)
		if all[i].firstInCourse {
			want = "not_started"
		}
		if len(m) != 9 || m["id"] != all[i].id || m["course_id"] != all[i].courseID || m["display_order"] != float64(i+1) || m["status"] != want ||
			m["unit_id"] == "" || m["summary"] == "" || m["estimated_minutes"].(float64) < 1 {
			t.Fatalf("module %d: %v", i, m)
		}
	}
	if r := s.Do(t, http.MethodGet, modulesPath+"?limit=2", token, nil).JSON(t); len(r["items"].([]any)) != 2 || r["has_more"] != true {
		t.Fatalf("pagination: %v", r)
	}

	// После сдачи первого урока: первый passed, второй открыт, третий заблокирован —
	// в том числе на второй странице (статус считается до LIMIT/OFFSET).
	passModules(t, s, token, []string{all[0].id})
	statuses := func(path string) []string {
		var out []string
		for _, it := range s.Do(t, http.MethodGet, path, token, nil).JSON(t)["items"].([]any) {
			out = append(out, it.(map[string]any)["status"].(string))
		}
		return out
	}
	if got := statuses(modulesPath + "?limit=3"); strings.Join(got, ",") != "passed,not_started,locked" {
		t.Fatalf("after first pass: %v", got)
	}
	if got := statuses(modulesPath + "?limit=1&offset=1"); strings.Join(got, ",") != "not_started" {
		t.Fatalf("second page: %v", got)
	}
	if r := s.Do(t, http.MethodGet, modulesPath, "", nil); r.Status != http.StatusUnauthorized {
		t.Fatalf("no token: %d", r.Status)
	}
}

func TestGetModuleHasNoAnswerKeys(t *testing.T) {
	s := testutil.NewTestServer(t)
	_, token := testutil.MustRegister(t, s)
	for i, id := range moduleIDs(t, s) {
		resp := s.Do(t, http.MethodGet, modulesPath+"/"+id, token, nil)
		if resp.Status != http.StatusOK {
			t.Fatalf("%s: %d %s", id, resp.Status, resp.Body)
		}
		testutil.AssertNoForbiddenKeys(t, resp.Body)
		lower := strings.ToLower(string(resp.Body))
		if strings.Contains(lower, "correct") || strings.Contains(lower, "explanation") {
			t.Fatalf("body mentions correctness or explanations: %s", resp.Body)
		}
		m := resp.JSON(t)
		wantStatus := "locked" // заблокированный урок читать можно, сдавать — нет
		if i == 0 {
			wantStatus = "not_started"
		}
		if len(m) != 12 || m["course_id"] == "" || m["body"] == "" || m["status"] != wantStatus {
			t.Fatalf("module %d: %v", i, m)
		}
		cards := m["cards"].([]any)
		if len(cards) < 4 {
			t.Fatalf("cards: %d", len(cards))
		}
		for ci, c := range cards {
			cm := c.(map[string]any)
			if len(cm) != 5 || cm["display_order"] != float64(ci+1) || cm["body"] == "" {
				t.Fatalf("card: %v", cm)
			}
		}
		qs := m["questions"].([]any)
		if len(qs) != questionsPerModule {
			t.Fatalf("questions: %d", len(qs))
		}
		for qi, q := range qs {
			qm := q.(map[string]any)
			if len(qm) != 4 || qm["display_order"] != float64(qi+1) {
				t.Fatalf("question: %v", qm)
			}
			opts := qm["options"].([]any)
			if len(opts) < 3 || len(opts) > 4 {
				t.Fatalf("options: %v", opts)
			}
			for _, o := range opts {
				if len(o.(map[string]any)) != 2 { // только id и label
					t.Fatalf("option fields: %v", o)
				}
			}
		}
	}
}

func TestCourse(t *testing.T) {
	s := testutil.NewTestServer(t)
	_, token := testutil.MustRegister(t, s)
	ids := moduleIDs(t, s)
	passModules(t, s, token, ids[:2])

	r := s.Do(t, http.MethodGet, coursePath, token, nil)
	if r.Status != http.StatusOK {
		t.Fatalf("%d %s", r.Status, r.Body)
	}
	testutil.AssertNoForbiddenKeys(t, r.Body)
	c := r.JSON(t)
	units := c["units"].([]any)
	if len(c) != 7 || c["slug"] != "financial-literacy" || len(units) != courseUnits || c["total_modules"] != float64(courseModules) || c["passed_modules"] != float64(2) {
		t.Fatalf("course: %s", r.Body)
	}
	var flat []string
	var statuses []string
	for ui, u := range units {
		um := u.(map[string]any)
		mods := um["modules"].([]any)
		if len(um) != 8 || um["display_order"] != float64(ui+1) || um["title"] == "" || um["total_modules"] != float64(len(mods)) {
			t.Fatalf("unit %d: %v", ui, um)
		}
		for _, m := range mods {
			mm := m.(map[string]any)
			if mm["unit_id"] != um["id"] {
				t.Fatalf("module %v in unit %v", mm["id"], um["id"])
			}
			flat = append(flat, mm["id"].(string))
			statuses = append(statuses, mm["status"].(string))
		}
	}
	if strings.Join(flat, ",") != strings.Join(ids, ",") {
		t.Fatalf("course order differs from modules order")
	}
	if strings.Join(statuses[:4], ",") != "passed,passed,not_started,locked" {
		t.Fatalf("statuses: %v", statuses[:4])
	}
	if units[0].(map[string]any)["passed_modules"] != float64(2) {
		t.Fatalf("unit 1: %v", units[0])
	}
	if r := s.Do(t, http.MethodGet, coursePath, "", nil); r.Status != http.StatusUnauthorized {
		t.Fatalf("no token: %d", r.Status)
	}
}

func TestUnpublishedAndUnknownModules(t *testing.T) {
	s := testutil.NewTestServer(t)
	_, token := testutil.MustRegister(t, s)
	hidden := uuid.New()
	if _, err := s.DB.Exec(`INSERT INTO learning_modules (id, slug, title, body, display_order, is_published)
		VALUES ($1, $2, 'Черновик', 'текст', 5000 + floor(random()*100000)::int, false)`, hidden, "draft-"+hidden.String()[:8]); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = s.DB.Exec(`DELETE FROM learning_modules WHERE id = $1`, hidden) })

	for _, it := range s.Do(t, http.MethodGet, modulesPath+"?limit=100", token, nil).JSON(t)["items"].([]any) {
		if it.(map[string]any)["id"] == hidden.String() {
			t.Fatal("unpublished module listed")
		}
	}
	for _, id := range []string{hidden.String(), uuid.NewString()} {
		if r := s.Do(t, http.MethodGet, modulesPath+"/"+id, token, nil); r.Status != http.StatusNotFound {
			t.Errorf("%s: %d", id, r.Status)
		}
	}
	r := s.Do(t, http.MethodGet, modulesPath+"/abc", token, nil)
	if _, f := r.ErrorCode(t); r.Status != http.StatusUnprocessableEntity || f != "id" {
		t.Errorf("bad uuid: %d %s", r.Status, r.Body)
	}
}

// E5: список курсов со сводным прогрессом и выбор курса параметром course_id.
func TestCoursesListAndSelection(t *testing.T) {
	s := testutil.NewTestServer(t)
	_, token := testutil.MustRegister(t, s)
	all := allCourseModules(t, s)
	passModules(t, s, token, moduleIDs(t, s)[:1])

	r := s.Do(t, http.MethodGet, "/api/v1/learning/courses", token, nil)
	if r.Status != http.StatusOK {
		t.Fatalf("%d %s", r.Status, r.Body)
	}
	testutil.AssertNoForbiddenKeys(t, r.Body)
	items := r.JSON(t)["items"].([]any)
	perCourse := map[string]int{}
	for _, m := range all {
		perCourse[m.courseID]++
	}
	if len(items) != len(perCourse) {
		t.Fatalf("courses: %s", r.Body)
	}
	total := 0
	for i, it := range items {
		c := it.(map[string]any)
		wantPassed := 0.0
		if i == 0 {
			wantPassed = 1
		}
		if len(c) != 9 || c["display_order"] != float64(i+1) || c["total_modules"] != float64(perCourse[c["id"].(string)]) ||
			c["passed_modules"] != wantPassed || c["total_units"].(float64) < 1 || c["passed_units"] != float64(0) {
			t.Fatalf("course %d: %v", i, c)
		}
		total += int(c["total_modules"].(float64))

		// Курс по id совпадает с элементом списка.
		cr := s.Do(t, http.MethodGet, coursePath+"?course_id="+c["id"].(string), token, nil)
		body := cr.JSON(t)
		if cr.Status != http.StatusOK || body["id"] != c["id"] || body["total_modules"] != c["total_modules"] {
			t.Fatalf("course %v: %d %s", c["id"], cr.Status, cr.Body)
		}
	}
	if total != allModules {
		t.Fatalf("sum of course modules %d, want %d", total, allModules)
	}
	if first := s.Do(t, http.MethodGet, coursePath, token, nil).JSON(t); first["id"] != items[0].(map[string]any)["id"] {
		t.Fatalf("default course: %v", first["id"])
	}
	if r := s.Do(t, http.MethodGet, coursePath+"?course_id="+uuid.NewString(), token, nil); r.Status != http.StatusNotFound {
		t.Fatalf("unknown course: %d", r.Status)
	}
	for _, bad := range []string{"abc", "", "60000000-0000-4000-8000-000000000001&course_id=60000000-0000-4000-8000-000000000001"} {
		r := s.Do(t, http.MethodGet, coursePath+"?course_id="+bad, token, nil)
		if _, f := r.ErrorCode(t); r.Status != http.StatusUnprocessableEntity || f != "course_id" {
			t.Errorf("course_id=%q: %d %s", bad, r.Status, r.Body)
		}
	}
	if r := s.Do(t, http.MethodGet, "/api/v1/learning/courses", "", nil); r.Status != http.StatusUnauthorized {
		t.Fatalf("no token: %d", r.Status)
	}
}
