package auth

import (
	"context"
	"sync"
	"time"
)

// RateLimiter — in-memory лимитер фиксированного окна для login/register.
// Допустим для одного инстанса Go API (мастер-план §4.4); при масштабировании нужен общий
// стор (ограничение зафиксировано в docs/SECURITY.md).
type RateLimiter struct {
	mu     sync.Mutex
	limit  int
	window time.Duration
	now    func() time.Time
	hits   map[string]*windowState
}

type windowState struct {
	start time.Time
	count int
}

// NewRateLimiter создаёт лимитер: не более limit попыток за window на ключ.
func NewRateLimiter(limit int, window time.Duration) *RateLimiter {
	return &RateLimiter{limit: limit, window: window, now: time.Now, hits: make(map[string]*windowState)}
}

// Allow регистрирует попытку. При превышении возвращает false и через сколько секунд повторить.
func (l *RateLimiter) Allow(key string) (bool, int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	st, ok := l.hits[key]
	if !ok || now.Sub(st.start) >= l.window {
		l.hits[key] = &windowState{start: now, count: 1}
		return true, 0
	}
	if st.count >= l.limit {
		retry := int((l.window - now.Sub(st.start) + time.Second - 1) / time.Second)
		if retry < 1 {
			retry = 1
		}
		return false, retry
	}
	st.count++
	return true, 0
}

// RunCleanup удаляет истёкшие окна раз в interval, пока ctx не отменён (TTL-очистка).
func (l *RateLimiter) RunCleanup(ctx context.Context, interval time.Duration) {
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			l.cleanup()
		}
	}
}

func (l *RateLimiter) cleanup() {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	for k, st := range l.hits {
		if now.Sub(st.start) >= l.window {
			delete(l.hits, k)
		}
	}
}

func (l *RateLimiter) size() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.hits)
}
