//go:build integration

package users_test

import (
	"net/http"
	"sync"
	"testing"
	"time"

	"microinvest/api/internal/testutil"
)

const mePath = "/api/v1/me"

func patchTZ(t *testing.T, s *testutil.Server, token, tz string) testutil.Response {
	t.Helper()
	return s.Do(t, http.MethodPatch, mePath, token, map[string]string{"time_zone": tz})
}

func TestPatchMeTimeZone(t *testing.T) {
	clock := testutil.NewClock(time.Date(2026, 11, 12, 9, 0, 0, 0, time.UTC))
	s := testutil.NewTestServer(t, testutil.WithClock(clock))
	_, token := testutil.MustRegister(t, s)

	if me := s.Do(t, http.MethodGet, mePath, token, nil).JSON(t); me["time_zone"] != "Europe/Moscow" {
		t.Fatalf("default: %v", me)
	}
	// Невалидные запросы ничего не меняют.
	for _, c := range []struct {
		body  any
		field string
	}{
		{map[string]string{"time_zone": "Mars/Olympus"}, "time_zone"},
		{map[string]string{"time_zone": ""}, "time_zone"},
		{map[string]string{"time_zone": "Local"}, "time_zone"},
		{map[string]any{}, "time_zone"},
		{map[string]any{"time_zone": "UTC", "email": "x@example.org"}, "email"},
	} {
		r := s.Do(t, http.MethodPatch, mePath, token, c.body)
		if code, f := r.ErrorCode(t); r.Status != http.StatusUnprocessableEntity || code != "VALIDATION_ERROR" || f != c.field {
			t.Errorf("%v: %d %s", c.body, r.Status, r.Body)
		}
	}
	// Первая смена — 200; тот же пояс — 200 и не считается сменой.
	r := patchTZ(t, s, token, "Asia/Vladivostok")
	if r.Status != http.StatusOK || r.JSON(t)["time_zone"] != "Asia/Vladivostok" {
		t.Fatalf("first change: %d %s", r.Status, r.Body)
	}
	clock.Advance(time.Hour)
	if r := patchTZ(t, s, token, "Asia/Vladivostok"); r.Status != http.StatusOK {
		t.Fatalf("same zone: %d %s", r.Status, r.Body)
	}
	// Вторая смена раньше чем через 24 ч → 429 с Retry-After (осталось 23 ч).
	r = patchTZ(t, s, token, "Europe/Kaliningrad")
	if code, _ := r.ErrorCode(t); r.Status != http.StatusTooManyRequests || code != "TIME_ZONE_CHANGE_LIMIT" {
		t.Fatalf("too soon: %d %s", r.Status, r.Body)
	}
	if ra := r.Header.Get("Retry-After"); ra != "82800" {
		t.Fatalf("Retry-After: %q", ra)
	}
	if me := s.Do(t, http.MethodGet, mePath, token, nil).JSON(t); me["time_zone"] != "Asia/Vladivostok" {
		t.Fatalf("changed despite 429: %v", me)
	}
	// Через 24 ч после первой смены — можно; серия видит новый пояс.
	clock.Advance(23 * time.Hour)
	if r := patchTZ(t, s, token, "Europe/Kaliningrad"); r.Status != http.StatusOK || r.JSON(t)["time_zone"] != "Europe/Kaliningrad" {
		t.Fatalf("after 24h: %d %s", r.Status, r.Body)
	}
	if st := s.Do(t, http.MethodGet, "/api/v1/learning/streak", token, nil).JSON(t); st["time_zone"] != "Europe/Kaliningrad" {
		t.Fatalf("streak tz: %v", st)
	}
	if r := patchTZ(t, s, "", "UTC"); r.Status != http.StatusUnauthorized {
		t.Fatalf("no token: %d", r.Status)
	}
}

// Параллельные смены на разные пояса: блокировка строки — проходит ровно одна.
func TestPatchMeConcurrentLimit(t *testing.T) {
	s := testutil.NewTestServer(t)
	_, token := testutil.MustRegister(t, s)
	zones := []string{"Asia/Vladivostok", "Asia/Tokyo", "Europe/Kaliningrad", "Asia/Yekaterinburg", "UTC"}
	results := make([]int, len(zones))
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i, z := range zones {
		wg.Add(1)
		go func(i int, z string) {
			defer wg.Done()
			<-start
			results[i] = patchTZ(t, s, token, z).Status
		}(i, z)
	}
	close(start)
	wg.Wait()
	ok := 0
	for _, st := range results {
		switch st {
		case http.StatusOK:
			ok++
		case http.StatusTooManyRequests:
		default:
			t.Fatalf("status %d", st)
		}
	}
	if ok != 1 {
		t.Fatalf("succeeded %d times: %v", ok, results)
	}
}
