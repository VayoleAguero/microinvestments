package auth

import (
	"testing"
	"time"
)

func TestRateLimiterSixthRequestRejected(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	l := NewRateLimiter(5, time.Minute)
	l.now = func() time.Time { return now }
	for i := 1; i <= 5; i++ {
		if ok, _ := l.Allow("ip|a@b.org"); !ok {
			t.Fatalf("request %d rejected", i)
		}
	}
	ok, retry := l.Allow("ip|a@b.org")
	if ok || retry < 1 || retry > 60 {
		t.Fatalf("6th request: ok=%v retry=%d", ok, retry)
	}
	if ok, _ := l.Allow("ip|other@b.org"); !ok {
		t.Fatal("other key must not be limited")
	}
	now = now.Add(time.Minute)
	if ok, _ := l.Allow("ip|a@b.org"); !ok {
		t.Fatal("window must reset")
	}
}

func TestRateLimiterCleanup(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	l := NewRateLimiter(5, time.Minute)
	l.now = func() time.Time { return now }
	l.Allow("a")
	l.Allow("b")
	now = now.Add(2 * time.Minute)
	l.Allow("c")
	l.cleanup()
	if l.size() != 1 {
		t.Fatalf("expired windows not removed: %d", l.size())
	}
}
