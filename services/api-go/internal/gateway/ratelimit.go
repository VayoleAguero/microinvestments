package gateway

import (
	"context"
	"math"
	"sync"
	"time"
)

// maxTrackedIPs — предел числа отслеживаемых адресов: защита памяти шлюза при флуде с многих IP.
// При переполнении новые адреса ограничиваются общим «переполненным» ведром.
const maxTrackedIPs = 100_000

// ipLimiter — token bucket на IP клиента: rate токенов в секунду, ёмкость burst.
type ipLimiter struct {
	mu      sync.Mutex
	rate    float64
	burst   float64
	buckets map[string]*bucket
	now     func() time.Time
}

type bucket struct {
	tokens float64
	last   time.Time
}

func newIPLimiter(perSec, burst int) *ipLimiter {
	return &ipLimiter{rate: float64(perSec), burst: float64(burst), buckets: map[string]*bucket{}, now: time.Now}
}

// Allow списывает токен. При отказе возвращает, через сколько секунд появится токен.
func (l *ipLimiter) Allow(ip string) (bool, int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	if len(l.buckets) >= maxTrackedIPs {
		if _, ok := l.buckets[ip]; !ok {
			ip = "overflow"
		}
	}
	b, ok := l.buckets[ip]
	if !ok {
		b = &bucket{tokens: l.burst, last: now}
		l.buckets[ip] = b
	}
	b.tokens = math.Min(l.burst, b.tokens+now.Sub(b.last).Seconds()*l.rate)
	b.last = now
	if b.tokens >= 1 {
		b.tokens--
		return true, 0
	}
	return false, int(math.Ceil((1 - b.tokens) / l.rate))
}

// RunCleanup удаляет ведра, которые успели наполниться (адрес давно не обращался).
func (l *ipLimiter) RunCleanup(ctx context.Context, every time.Duration) {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			l.mu.Lock()
			now := l.now()
			full := time.Duration(l.burst / l.rate * float64(time.Second))
			for ip, b := range l.buckets {
				if now.Sub(b.last) > full {
					delete(l.buckets, ip)
				}
			}
			l.mu.Unlock()
		}
	}
}
