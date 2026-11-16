package calculation

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"
)

// Calculator — то, что вызывают прогнозы: Client или Breaker вокруг него.
type Calculator interface {
	Calculate(ctx context.Context, in Input) (Forecast, error)
}

// Параметры circuit breaker по умолчанию (E6).
const (
	FailureThreshold = 5
	OpenDuration     = 5 * time.Second
)

// ErrCircuitOpen — вызов отклонён без обращения к Rust: breaker открыт или пробный вызов
// уже выполняется. Оборачивает ErrUnavailable, поэтому прогноз отвечает 503.
var ErrCircuitOpen = unavailable(errors.New("circuit_open"))

type circuitState int

const (
	stateClosed circuitState = iota
	stateOpen
	stateHalfOpen
)

func (s circuitState) String() string {
	switch s {
	case stateOpen:
		return "open"
	case stateHalfOpen:
		return "half_open"
	default:
		return "closed"
	}
}

// Breaker — circuit breaker вокруг Calculator. После FailureThreshold подряд ErrUnavailable он
// открывается и OpenDuration сразу отвечает ErrCircuitOpen, не занимая соединений и горутин
// ожиданием тайм-аута. Затем пропускает один пробный вызов: успех закрывает breaker, отказ
// открывает снова. Ответы живого сервиса (422, 502) сбрасывают счётчик; отмена запроса клиентом
// не считается отказом Rust.
type Breaker struct {
	next      Calculator
	threshold int
	openFor   time.Duration
	now       func() time.Time

	mu       sync.Mutex
	state    circuitState
	failures int
	openedAt time.Time
	probing  bool
}

// NewBreaker оборачивает next с параметрами FailureThreshold и OpenDuration.
func NewBreaker(next Calculator) *Breaker {
	return &Breaker{next: next, threshold: FailureThreshold, openFor: OpenDuration, now: time.Now}
}

// Calculate вызывает next, если breaker это разрешает.
func (b *Breaker) Calculate(ctx context.Context, in Input) (Forecast, error) {
	probe, ok := b.acquire()
	if !ok {
		return Forecast{}, ErrCircuitOpen
	}
	f, err := b.next.Calculate(ctx, in)
	b.record(ctx, probe, err)
	return f, err
}

// acquire решает, можно ли вызвать Rust; probe — вызов пробный (half-open).
func (b *Breaker) acquire() (probe, ok bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.state == stateOpen {
		if b.now().Sub(b.openedAt) < b.openFor {
			return false, false
		}
		b.setState(stateHalfOpen)
	}
	if b.state == stateHalfOpen {
		if b.probing {
			return false, false
		}
		b.probing = true
		return true, true
	}
	return false, true
}

func (b *Breaker) record(ctx context.Context, probe bool, err error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if probe {
		b.probing = false
	}
	failed := errors.Is(err, ErrUnavailable)
	if failed && ctx.Err() != nil {
		// Клиент ушёл или истёк его собственный срок — о здоровье Rust это ничего не говорит.
		return
	}
	switch {
	case probe && failed:
		b.trip()
	case probe:
		b.failures = 0
		b.setState(stateClosed)
	case b.state != stateClosed:
		// Вызов начался до открытия breaker: состоянием управляет пробный вызов.
	case failed:
		b.failures++
		if b.failures >= b.threshold {
			b.trip()
		}
	default:
		b.failures = 0
	}
}

func (b *Breaker) trip() {
	b.failures = 0
	b.openedAt = b.now()
	b.setState(stateOpen)
}

func (b *Breaker) setState(s circuitState) {
	if b.state == s {
		return
	}
	b.state = s
	// Только состояние: ни входа расчёта, ни данных пользователя.
	slog.Warn("calculation_circuit", "state", s.String())
}
