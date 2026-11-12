package streak

import (
	"testing"
	"time"
)

func day(s string) time.Time {
	t, err := time.Parse(dateLayout, s)
	if err != nil {
		panic(err)
	}
	return t
}

func TestCurrentFrom(t *testing.T) {
	today := day("2026-11-12")
	cases := []struct {
		name string
		days []string
		want int
	}{
		{"нет дней", nil, 0},
		{"только сегодня", []string{"2026-11-12"}, 1},
		{"три подряд до сегодня", []string{"2026-11-12", "2026-11-11", "2026-11-10"}, 3},
		{"до вчера — серия жива", []string{"2026-11-11", "2026-11-10"}, 2},
		{"последний — позавчера", []string{"2026-11-10", "2026-11-09"}, 0},
		{"разрыв", []string{"2026-11-12", "2026-11-11", "2026-11-09"}, 2},
	}
	for _, c := range cases {
		var desc []time.Time
		for _, s := range c.days {
			desc = append(desc, day(s))
		}
		if got := currentFrom(desc, today); got != c.want {
			t.Errorf("%s: %d, want %d", c.name, got, c.want)
		}
	}
	if got := currentFrom([]time.Time{day("2026-11-01"), day("2026-10-31")}, day("2026-11-01")); got != 2 {
		t.Errorf("month boundary: %d", got)
	}
}

func TestCivilDateByTimeZone(t *testing.T) {
	msk, _ := Location("Europe/Moscow")
	vvo, _ := Location("Asia/Vladivostok")
	// 20:59 UTC = 23:59 МСК = 06:59 следующего дня во Владивостоке.
	at := time.Date(2026, 11, 12, 20, 59, 0, 0, time.UTC)
	if got := civilDate(at, msk).Format(dateLayout); got != "2026-11-12" {
		t.Errorf("msk: %s", got)
	}
	if got := civilDate(at, vvo).Format(dateLayout); got != "2026-11-13" {
		t.Errorf("vvo: %s", got)
	}
}

func TestValidTimeZone(t *testing.T) {
	for name, want := range map[string]bool{
		"Europe/Moscow": true, "Asia/Vladivostok": true, "UTC": true,
		"": false, "Local": false, "Mars/Olympus": false, "../etc/passwd": false,
	} {
		if got := ValidTimeZone(name); got != want {
			t.Errorf("%q: %v", name, got)
		}
	}
}
