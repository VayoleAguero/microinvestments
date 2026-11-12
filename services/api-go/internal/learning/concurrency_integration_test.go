//go:build integration

package learning_test

import (
	"net/http"
	"sync"
	"testing"

	"microinvest/api/internal/testutil"
)

// parallelPasses сдаёт модуль moduleID n раз одновременно (разные ключи) и возвращает,
// сколько раз выдан каждый код.
func parallelPasses(t *testing.T, s *testutil.Server, token, moduleID string, n int) map[string]int {
	t.Helper()
	key := keyOf(t, s, moduleID)
	results := make([]testutil.Response, n)
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			results[i] = submit(t, s, token, moduleID, newKey(), answers(key, questionsPerModule))
		}(i)
	}
	close(start)
	wg.Wait()
	awarded := map[string]int{}
	for i, r := range results {
		if r.Status != http.StatusCreated {
			t.Fatalf("request %d: %d %s", i, r.Status, r.Body)
		}
		for _, c := range codesOf(t, r) {
			awarded[c]++
		}
	}
	return awarded
}

// Модули открываются по очереди, поэтому конкурентно сдаётся один и тот же открытый модуль:
// блокировка строки пользователя сериализует подсчёт — порог «3 урока» и завершение раздела
// (последний урок раздела) выдаются ровно один раз, ничего не дублируется (§6.6, E1 §5).
func TestParallelPassesAwardOnce(t *testing.T) {
	s := testutil.NewTestServer(t)
	c := course(t, s)
	if c[3].lastInUnit != true || c[2].lastInUnit {
		t.Fatalf("тест рассчитан на первый раздел из 4 уроков: %+v", c[:4])
	}
	for round := 0; round < 3; round++ {
		_, token := testutil.MustRegister(t, s)
		passModules(t, s, token, []string{c[0].id, c[1].id})
		if got := parallelPasses(t, s, token, c[2].id, 5); got[ThreeLessons] != 1 || len(got) != 1 {
			t.Fatalf("round %d, third lesson: awarded %v", round, got)
		}
		unit := "UNIT_COMPLETED_" + upperSnake(c[3].unitSlug)
		if got := parallelPasses(t, s, token, c[3].id, 5); got[unit] != 1 || len(got) != 1 {
			t.Fatalf("round %d, last lesson of unit: awarded %v", round, got)
		}
		if n := userAchievements(t, s, token); n != 3 {
			t.Fatalf("round %d: %d achievements", round, n)
		}
	}
}

// Один ключ, 10 одновременных одинаковых запросов → одна попытка, один 201, награда одна,
// и все повторы возвращают тот же attempt_id и тот же new_achievements.
func TestParallelSameKeySingleAttempt(t *testing.T) {
	s := testutil.NewTestServer(t)
	_, token := testutil.MustRegister(t, s)
	m := moduleIDs(t, s)[0]
	key := keyOf(t, s, m)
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
			results[i] = submit(t, s, token, m, k, answers(key, questionsPerModule))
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
		if b["attempt_id"] != attemptID || !sameCodes(codesOf(t, r), FirstLesson) {
			t.Fatalf("request %d differs: %s", i, r.Body)
		}
	}
	if created != 1 || attemptsCount(t, s, token) != 1 || userAchievements(t, s, token) != 1 {
		t.Fatalf("created=%d attempts=%d achievements=%d", created, attemptsCount(t, s, token), userAchievements(t, s, token))
	}
}
