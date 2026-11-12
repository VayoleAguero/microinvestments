//go:build integration

package learning_test

import (
	"net/http"
	"testing"

	"microinvest/api/internal/testutil"
)

// Пользователь B не видит прогресс и достижения A, а ключ идемпотентности A для B — чужой:
// B получает собственную попытку, а не результат A (ключи уникальны в пределах user_id).
func TestLearningIsolation(t *testing.T) {
	s := testutil.NewTestServer(t)
	_, tokenA := testutil.MustRegister(t, s)
	_, tokenB := testutil.MustRegister(t, s)
	m := moduleIDs(t, s)[0]
	key := keyOf(t, s, m)

	k := newKey()
	ra := submit(t, s, tokenA, m, k, answers(key, 5))
	if ra.Status != http.StatusCreated {
		t.Fatalf("A: %d %s", ra.Status, ra.Body)
	}

	if p := progress(t, s, tokenB); p["passed_modules"] != float64(0) || p["progress_percent"] != float64(0) {
		t.Fatalf("B sees A progress: %v", p)
	}
	for _, it := range s.Do(t, http.MethodGet, achievementsPath, tokenB, nil).JSON(t)["items"].([]any) {
		if a := it.(map[string]any); a["unlocked"] != false || a["earned_at"] != nil {
			t.Fatalf("B sees A achievement: %v", a)
		}
	}
	for _, it := range s.Do(t, http.MethodGet, modulesPath+"?limit=100", tokenB, nil).JSON(t)["items"].([]any) {
		if it.(map[string]any)["status"] == "passed" {
			t.Fatalf("B sees A status: %v", it)
		}
	}
	if s.Do(t, http.MethodGet, modulesPath+"/"+m, tokenB, nil).JSON(t)["status"] != "not_started" {
		t.Fatal("B sees A module status")
	}

	// Тот же Idempotency-Key у B: новая попытка B (201), не попытка A и не 409.
	rb := submit(t, s, tokenB, m, k, answers(key, 1))
	if rb.Status != http.StatusCreated || rb.JSON(t)["attempt_id"] == ra.JSON(t)["attempt_id"] || rb.JSON(t)["passed"] != false {
		t.Fatalf("B with A's key: %d %s", rb.Status, rb.Body)
	}
	if attemptsCount(t, s, tokenA) != 1 || attemptsCount(t, s, tokenB) != 1 {
		t.Fatal("attempts leaked between users")
	}
	if userAchievements(t, s, tokenB) != 0 || userAchievements(t, s, tokenA) != 1 {
		t.Fatal("achievements leaked between users")
	}
	if p := progress(t, s, tokenA); p["passed_modules"] != float64(1) {
		t.Fatalf("A progress changed by B: %v", p)
	}
}
