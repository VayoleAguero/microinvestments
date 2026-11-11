//go:build integration

package learning_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"

	"microinvest/api/internal/testutil"
)

const modulesPath = "/api/v1/learning/modules"

// Модули seed (db/seeds/001_learning.sql).
var seedModules = []string{
	"10000000-0000-4000-8000-000000000001",
	"10000000-0000-4000-8000-000000000002",
	"10000000-0000-4000-8000-000000000003",
}

func TestListModules(t *testing.T) {
	s := testutil.NewTestServer(t)
	_, token := testutil.MustRegister(t, s)
	resp := s.Do(t, http.MethodGet, modulesPath, token, nil)
	if resp.Status != http.StatusOK {
		t.Fatalf("%d %s", resp.Status, resp.Body)
	}
	testutil.AssertNoForbiddenKeys(t, resp.Body)
	page := resp.JSON(t)
	items := page["items"].([]any)
	if len(items) != 3 || page["has_more"] != false {
		t.Fatalf("modules: %s", resp.Body)
	}
	for i, it := range items {
		m := it.(map[string]any)
		if len(m) != 5 || m["id"] != seedModules[i] || m["display_order"] != float64(i+1) || m["status"] != "not_started" {
			t.Fatalf("module %d: %v", i, m)
		}
	}
	if r := s.Do(t, http.MethodGet, modulesPath+"?limit=2", token, nil).JSON(t); len(r["items"].([]any)) != 2 || r["has_more"] != true {
		t.Fatalf("pagination: %v", r)
	}
	if r := s.Do(t, http.MethodGet, modulesPath, "", nil); r.Status != http.StatusUnauthorized {
		t.Fatalf("no token: %d", r.Status)
	}
}

func TestGetModuleHasNoAnswerKeys(t *testing.T) {
	s := testutil.NewTestServer(t)
	_, token := testutil.MustRegister(t, s)
	for _, id := range seedModules {
		resp := s.Do(t, http.MethodGet, modulesPath+"/"+id, token, nil)
		if resp.Status != http.StatusOK {
			t.Fatalf("%s: %d %s", id, resp.Status, resp.Body)
		}
		testutil.AssertNoForbiddenKeys(t, resp.Body)
		if strings.Contains(strings.ToLower(string(resp.Body)), "correct") {
			t.Fatalf("body mentions correctness: %s", resp.Body)
		}
		m := resp.JSON(t)
		if len(m) != 7 || m["body"] == "" || m["status"] != "not_started" {
			t.Fatalf("module: %v", m)
		}
		qs := m["questions"].([]any)
		if len(qs) != 3 {
			t.Fatalf("questions: %d", len(qs))
		}
		for qi, q := range qs {
			qm := q.(map[string]any)
			if len(qm) != 4 || qm["display_order"] != float64(qi+1) {
				t.Fatalf("question: %v", qm)
			}
			opts := qm["options"].([]any)
			if len(opts) != 3 {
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

func TestUnpublishedAndUnknownModules(t *testing.T) {
	s := testutil.NewTestServer(t)
	_, token := testutil.MustRegister(t, s)
	hidden := uuid.New()
	if _, err := s.DB.Exec(`INSERT INTO learning_modules (id, slug, title, body, display_order, is_published)
		VALUES ($1, $2, 'Черновик', 'текст', 1000 + floor(random()*100000)::int, false)`, hidden, "draft-"+hidden.String()[:8]); err != nil {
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
