//go:build integration

package learning_test

import (
	"net/http"
	"sync"
	"testing"
	"time"

	"microinvest/api/internal/testutil"
)

const streakPath = "/api/v1/learning/streak"

// 12:00 по Москве, 12 ноября 2026 (МСК = UTC+3 круглый год).
var noonMSK = time.Date(2026, 11, 12, 9, 0, 0, 0, time.UTC)

type streakUser struct {
	s     *testutil.Server
	clock *testutil.Clock
	token string
	first string // первый урок курса — его можно сдавать повторно (практика)
	key   []qa
}

func newStreakUser(t *testing.T) streakUser {
	t.Helper()
	clock := testutil.NewClock(noonMSK)
	s := testutil.NewTestServer(t, testutil.WithClock(clock))
	_, token := testutil.MustRegister(t, s)
	first := moduleIDs(t, s)[0]
	return streakUser{s: s, clock: clock, token: token, first: first, key: keyOf(t, s, first)}
}

// pass — успешная попытка первого урока; возвращает ответ.
func (u streakUser) pass(t *testing.T) testutil.Response {
	t.Helper()
	r := submit(t, u.s, u.token, u.first, newKey(), answers(u.key, questionsPerModule))
	if r.Status != http.StatusCreated {
		t.Fatalf("pass: %d %s", r.Status, r.Body)
	}
	return r
}

func attemptStreak(t *testing.T, r testutil.Response) (int, bool) {
	t.Helper()
	st := r.JSON(t)["streak"].(map[string]any)
	if len(st) != 2 {
		t.Fatalf("streak: %v", st)
	}
	return int(st["current_streak"].(float64)), st["extended_today"].(bool)
}

func (u streakUser) streak(t *testing.T) map[string]any {
	t.Helper()
	r := u.s.Do(t, http.MethodGet, streakPath, u.token, nil)
	if r.Status != http.StatusOK {
		t.Fatalf("streak: %d %s", r.Status, r.Body)
	}
	return r.JSON(t)
}

func (u streakUser) dayRows(t *testing.T) int {
	t.Helper()
	var n int
	if err := u.s.DB.QueryRow(`SELECT count(*) FROM learning_activity_days WHERE user_id = $1`,
		userIDOf(t, u.s, u.token)).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestStreakThreeDaysThenGap(t *testing.T) {
	u := newStreakUser(t)
	if st := u.streak(t); st["current_streak"] != float64(0) || st["last_activity_date"] != nil ||
		st["time_zone"] != "Europe/Moscow" || len(st["week"].([]any)) != 7 {
		t.Fatalf("new user: %v", st)
	}
	for day := 1; day <= 3; day++ {
		r := u.pass(t)
		n, ext := attemptStreak(t, r)
		if n != day || !ext {
			t.Fatalf("day %d: streak %d extended %v", day, n, ext)
		}
		got := codesOf(t, r)
		if day == 3 && !contains(got, "STREAK_3") {
			t.Fatalf("day 3: awarded %v", got)
		}
		if day < 3 && contains(got, "STREAK_3") {
			t.Fatalf("day %d: STREAK_3 too early", day)
		}
		st := u.streak(t)
		if st["current_streak"] != float64(day) || st["today_completed"] != true {
			t.Fatalf("day %d: %v", day, st)
		}
		u.clock.Advance(24 * time.Hour)
	}
	// Сегодня (4-й день) занятия ещё не было: серия жива, но «под угрозой».
	st := u.streak(t)
	if st["current_streak"] != float64(3) || st["today_completed"] != false || st["last_activity_date"] != "2026-11-14" {
		t.Fatalf("yesterday last: %v", st)
	}
	week := st["week"].([]any)
	if last := week[6].(map[string]any); last["date"] != "2026-11-15" || last["completed"] != false {
		t.Fatalf("week today: %v", week)
	}
	if prev := week[5].(map[string]any); prev["date"] != "2026-11-14" || prev["completed"] != true {
		t.Fatalf("week yesterday: %v", week)
	}
	// Пропуск дня: на следующий день серия 0, лучшая — 3; новое занятие начинает серию заново.
	u.clock.Advance(24 * time.Hour)
	st = u.streak(t)
	if st["current_streak"] != float64(0) || st["longest_streak"] != float64(3) {
		t.Fatalf("after gap: %v", st)
	}
	if n, ext := attemptStreak(t, u.pass(t)); n != 1 || !ext {
		t.Fatalf("restart: %d %v", n, ext)
	}
	if st := u.streak(t); st["longest_streak"] != float64(3) || st["current_streak"] != float64(1) {
		t.Fatalf("restart: %v", st)
	}
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

func TestStreakSameDayFailedAndReplay(t *testing.T) {
	u := newStreakUser(t)
	// Неуспешная попытка день не засчитывает.
	r := submit(t, u.s, u.token, u.first, newKey(), answers(u.key, 1))
	if n, ext := attemptStreak(t, r); r.Status != 201 || n != 0 || ext {
		t.Fatalf("fail: %d %s", r.Status, r.Body)
	}
	if u.dayRows(t) != 0 {
		t.Fatal("failed attempt created a day")
	}
	// Две успешные попытки в один день → одна строка, у второй extended_today = false.
	k := newKey()
	first := submit(t, u.s, u.token, u.first, k, answers(u.key, 5))
	u.clock.Advance(time.Hour)
	second := u.pass(t)
	if n, ext := attemptStreak(t, first); n != 1 || !ext {
		t.Fatalf("first: %d %v", n, ext)
	}
	if n, ext := attemptStreak(t, second); n != 1 || ext {
		t.Fatalf("second: %d %v", n, ext)
	}
	// Повтор по ключу на следующий день — тот же streak, строк не прибавилось.
	u.clock.Advance(24 * time.Hour)
	again := submit(t, u.s, u.token, u.first, k, answers(u.key, 5))
	if again.Status != http.StatusOK {
		t.Fatalf("replay: %d %s", again.Status, again.Body)
	}
	if n, ext := attemptStreak(t, again); n != 1 || !ext {
		t.Fatalf("replay: %d %v", n, ext)
	}
	if u.dayRows(t) != 1 {
		t.Fatalf("days: %d", u.dayRows(t))
	}
}

// Граница суток считается по поясу пользователя в момент попытки.
func TestStreakDayBoundaryByTimeZone(t *testing.T) {
	late := time.Date(2026, 11, 12, 20, 59, 0, 0, time.UTC) // 23:59 МСК, 06:59 (13-е) Владивосток
	early := time.Date(2026, 11, 12, 21, 1, 0, 0, time.UTC) // 00:01 МСК (13-е), 07:01 Владивосток
	for _, c := range []struct {
		tz   string
		days int
	}{{"Europe/Moscow", 2}, {"Asia/Vladivostok", 1}} {
		u := newStreakUser(t)
		if _, err := u.s.DB.Exec(`UPDATE users SET time_zone = $1 WHERE id = $2`, c.tz, userIDOf(t, u.s, u.token)); err != nil {
			t.Fatal(err)
		}
		u.clock.Set(late)
		u.pass(t)
		u.clock.Set(early)
		r := u.pass(t)
		if got := u.dayRows(t); got != c.days {
			t.Fatalf("%s: %d days, want %d", c.tz, got, c.days)
		}
		if n, _ := attemptStreak(t, r); n != c.days {
			t.Fatalf("%s: streak %d", c.tz, n)
		}
		if st := u.streak(t); st["time_zone"] != c.tz {
			t.Fatalf("%s: %v", c.tz, st)
		}
	}
}

// 10 параллельных успешных попыток в один день → одна строка, ровно у одной extended_today.
func TestStreakConcurrentSameDay(t *testing.T) {
	for round := 0; round < 3; round++ {
		u := newStreakUser(t)
		const n = 10
		results := make([]testutil.Response, n)
		var wg sync.WaitGroup
		start := make(chan struct{})
		for i := 0; i < n; i++ {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				<-start
				results[i] = submit(t, u.s, u.token, u.first, newKey(), answers(u.key, questionsPerModule))
			}(i)
		}
		close(start)
		wg.Wait()
		extended := 0
		for i, r := range results {
			if r.Status != http.StatusCreated {
				t.Fatalf("request %d: %d %s", i, r.Status, r.Body)
			}
			if c, ext := attemptStreak(t, r); ext {
				extended++
				if c != 1 {
					t.Fatalf("streak %d", c)
				}
			}
		}
		if extended != 1 || u.dayRows(t) != 1 {
			t.Fatalf("round %d: extended=%d days=%d", round, extended, u.dayRows(t))
		}
	}
}

func TestStreakIsolation(t *testing.T) {
	u := newStreakUser(t)
	_, other := testutil.MustRegister(t, u.s)
	u.pass(t)
	r := u.s.Do(t, http.MethodGet, streakPath, other, nil)
	if r.Status != http.StatusOK {
		t.Fatalf("%d %s", r.Status, r.Body)
	}
	if st := r.JSON(t); st["current_streak"] != float64(0) || st["today_completed"] != false || st["last_activity_date"] != nil {
		t.Fatalf("B sees A streak: %v", st)
	}
	if st := u.streak(t); st["current_streak"] != float64(1) {
		t.Fatalf("A: %v", st)
	}
	if r := u.s.Do(t, http.MethodGet, streakPath, "", nil); r.Status != http.StatusUnauthorized {
		t.Fatalf("no token: %d", r.Status)
	}
}
