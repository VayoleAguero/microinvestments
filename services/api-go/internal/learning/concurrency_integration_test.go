//go:build integration

package learning_test

import (
	"net/http"
	"sync"
	"testing"

	"microinvest/api/internal/testutil"
)

// Три модуля сдаются параллельно: блокировка строки пользователя сериализует подсчёт,
// поэтому THREE_LESSONS_PASSED не теряется и ничего не дублируется (§6.6).
func TestParallelPassesAwardBothOnce(t *testing.T) {
	s := testutil.NewTestServer(t)
	for round := 0; round < 5; round++ {
		_, token := testutil.MustRegister(t, s)
		keys := make([][]qa, 3)
		for i, m := range seedModules {
			keys[i] = keyOf(t, s, m)
		}
		results := make([]testutil.Response, 3)
		var wg sync.WaitGroup
		start := make(chan struct{})
		for i, m := range seedModules {
			wg.Add(1)
			go func(i int, m string) {
				defer wg.Done()
				<-start
				results[i] = submit(t, s, token, m, newKey(), answers(keys[i], 3))
			}(i, m)
		}
		close(start)
		wg.Wait()

		awarded := map[string]int{}
		for i, r := range results {
			if r.Status != http.StatusCreated {
				t.Fatalf("round %d module %d: %d %s", round, i, r.Status, r.Body)
			}
			for _, c := range codesOf(t, r) {
				awarded[c]++
			}
		}
		if awarded["FIRST_LESSON_PASSED"] != 1 || awarded["THREE_LESSONS_PASSED"] != 1 || len(awarded) != 2 {
			t.Fatalf("round %d: awarded %v", round, awarded)
		}
		if n := userAchievements(t, s, token); n != 2 {
			t.Fatalf("round %d: %d achievements", round, n)
		}
	}
}

// Один ключ, 10 одновременных одинаковых запросов → одна попытка, один 201, награда одна,
// и все повторы возвращают тот же attempt_id и тот же new_achievements.
func TestParallelSameKeySingleAttempt(t *testing.T) {
	s := testutil.NewTestServer(t)
	_, token := testutil.MustRegister(t, s)
	key := keyOf(t, s, seedModules[0])
	k := newKey()
	const n = 10
	results := make([]testutil.Response, n)
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			results[i] = submit(t, s, token, seedModules[0], k, answers(key, 3))
		}(i)
	}
	close(start)
	wg.Wait()

	created := 0
	var attemptID any
	for i, r := range results {
		switch r.Status {
		case http.StatusCreated:
			created++
		case http.StatusOK:
		default:
			t.Fatalf("request %d: %d %s", i, r.Status, r.Body)
		}
		b := r.JSON(t)
		if attemptID == nil {
			attemptID = b["attempt_id"]
		}
		if b["attempt_id"] != attemptID || !sameCodes(codesOf(t, r), "FIRST_LESSON_PASSED") {
			t.Fatalf("request %d differs: %s", i, r.Body)
		}
	}
	if created != 1 || attemptsCount(t, s, token) != 1 || userAchievements(t, s, token) != 1 {
		t.Fatalf("created=%d attempts=%d achievements=%d", created, attemptsCount(t, s, token), userAchievements(t, s, token))
	}
}
