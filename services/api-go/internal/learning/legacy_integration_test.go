//go:build integration

package learning_test

import (
	"net/http"
	"testing"

	"microinvest/api/internal/testutil"
)

// Пользователь сдал модуль первой версии курса (модуль 1, теперь 11-й по порядку) до
// миграции 000002: попытка ссылается на сохранённые id модуля и вопросов. После обновления
// модуль по-прежнему passed и засчитан в прогресс, хотя предыдущие уроки ещё не пройдены.
func TestLegacyPassSurvivesCourseUpgrade(t *testing.T) {
	s := testutil.NewTestServer(t)
	_, token := testutil.MustRegister(t, s)
	const legacy = "10000000-0000-4000-8000-000000000001"
	uid := userIDOf(t, s, token)
	var attempt string
	if err := s.DB.QueryRow(`INSERT INTO quiz_attempts (user_id, module_id, score, total, passed, idempotency_key, request_hash)
		VALUES ($1, $2, 3, 3, true, gen_random_uuid(), repeat('a', 64)) RETURNING id`, uid, legacy).Scan(&attempt); err != nil {
		t.Fatal(err)
	}
	// Ответы старой попытки ссылаются на вопросы и варианты, сохранённые в новом seed.
	if _, err := s.DB.Exec(`INSERT INTO quiz_attempt_answers (attempt_id, question_id, option_id) VALUES
		($1, '20000000-0000-4000-8000-000000000011', '30000000-0000-4000-8000-000000000112'),
		($1, '20000000-0000-4000-8000-000000000012', '30000000-0000-4000-8000-000000000121'),
		($1, '20000000-0000-4000-8000-000000000013', '30000000-0000-4000-8000-000000000133')`, attempt); err != nil {
		t.Fatal(err)
	}
	m := s.Do(t, http.MethodGet, modulesPath+"/"+legacy, token, nil)
	if m.Status != http.StatusOK || m.JSON(t)["status"] != "passed" {
		t.Fatalf("legacy module: %d %s", m.Status, m.Body)
	}
	if p := progress(t, s, token); p["passed_modules"] != float64(1) {
		t.Fatalf("progress: %v", p)
	}
	// Следующий за ним урок открыт, а первые уроки курса — по обычным правилам.
	ids := moduleIDs(t, s)
	statuses := map[string]string{}
	for _, it := range s.Do(t, http.MethodGet, modulesPath+"?limit=100", token, nil).JSON(t)["items"].([]any) {
		mm := it.(map[string]any)
		statuses[mm["id"].(string)] = mm["status"].(string)
	}
	for i, id := range ids {
		if id == legacy && (i+1 >= len(ids) || statuses[ids[i+1]] != "not_started") {
			t.Fatalf("module after legacy: %v", statuses[ids[i+1]])
		}
	}
	if statuses[ids[0]] != "not_started" || statuses[ids[1]] != "locked" {
		t.Fatalf("course start: %s %s", statuses[ids[0]], statuses[ids[1]])
	}
}
