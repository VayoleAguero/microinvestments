package calculation

import (
	"context"
	"errors"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// fakeCalc возвращает err и считает вызовы; gate (если задан) задерживает ответ.
type fakeCalc struct {
	calls atomic.Int32
	mu    sync.Mutex
	err   error
	gate  chan struct{}
}

func (f *fakeCalc) Calculate(ctx context.Context, _ Input) (Forecast, error) {
	f.calls.Add(1)
	if f.gate != nil {
		<-f.gate
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	return Forecast{}, f.err
}

func (f *fakeCalc) set(err error) {
	f.mu.Lock()
	f.err = err
	f.mu.Unlock()
}

type clock struct{ t time.Time }

func (c *clock) now() time.Time          { return c.t }
func (c *clock) advance(d time.Duration) { c.t = c.t.Add(d) }
func newTestBreaker(f *fakeCalc) (*Breaker, *clock) {
	c := &clock{t: time.Date(2026, 11, 16, 12, 0, 0, 0, time.UTC)}
	b := NewBreaker(f)
	b.now = c.now
	return b, c
}

var errDown = unavailable(errors.New("connection refused"))

func call(t *testing.T, b *Breaker) error {
	t.Helper()
	_, err := b.Calculate(context.Background(), Input{})
	return err
}

func TestBreakerOpensAfterThreshold(t *testing.T) {
	f := &fakeCalc{err: errDown}
	b, _ := newTestBreaker(f)
	for i := 0; i < FailureThreshold-1; i++ {
		if err := call(t, b); !errors.Is(err, ErrUnavailable) || errors.Is(err, ErrCircuitOpen) {
			t.Fatalf("call %d: %v", i+1, err)
		}
	}
	if b.state != stateClosed {
		t.Fatalf("после %d отказов state = %v", FailureThreshold-1, b.state)
	}
	_ = call(t, b) // 5-й отказ открывает breaker
	if b.state != stateOpen {
		t.Fatalf("state = %v, want open", b.state)
	}
	before := f.calls.Load()
	err := call(t, b)
	if !errors.Is(err, ErrCircuitOpen) || !errors.Is(err, ErrUnavailable) {
		t.Fatalf("open: %v", err)
	}
	if f.calls.Load() != before {
		t.Fatal("в состоянии open вызов дошёл до Rust")
	}
}

func TestBreakerHalfOpenProbe(t *testing.T) {
	f := &fakeCalc{err: errDown}
	b, c := newTestBreaker(f)
	for i := 0; i < FailureThreshold; i++ {
		_ = call(t, b)
	}
	c.advance(OpenDuration - time.Millisecond)
	if err := call(t, b); !errors.Is(err, ErrCircuitOpen) {
		t.Fatalf("до истечения OpenDuration: %v", err)
	}

	// Отказ пробного вызова снова открывает breaker на полный срок.
	c.advance(time.Millisecond)
	n := f.calls.Load()
	if err := call(t, b); errors.Is(err, ErrCircuitOpen) || f.calls.Load() != n+1 {
		t.Fatalf("пробный вызов не дошёл до Rust: %v", err)
	}
	if b.state != stateOpen {
		t.Fatalf("после отказа пробного state = %v", b.state)
	}
	c.advance(OpenDuration - time.Millisecond)
	if err := call(t, b); !errors.Is(err, ErrCircuitOpen) {
		t.Fatalf("срок open не перезапущен: %v", err)
	}

	// Успешный пробный вызов закрывает breaker.
	c.advance(time.Millisecond)
	f.set(nil)
	if err := call(t, b); err != nil {
		t.Fatalf("пробный: %v", err)
	}
	if b.state != stateClosed || b.failures != 0 {
		t.Fatalf("state = %v, failures = %d", b.state, b.failures)
	}
	// После закрытия снова нужно FailureThreshold отказов подряд.
	f.set(errDown)
	for i := 0; i < FailureThreshold-1; i++ {
		_ = call(t, b)
	}
	if b.state != stateClosed {
		t.Fatalf("state = %v", b.state)
	}
}

func TestBreakerLiveResponsesResetCount(t *testing.T) {
	for name, live := range map[string]error{
		"422": &ValidationError{Code: "OUT_OF_RANGE", Field: "months"},
		"502": violation("decode", nil),
		"200": nil,
	} {
		t.Run(name, func(t *testing.T) {
			f := &fakeCalc{err: errDown}
			b, _ := newTestBreaker(f)
			for i := 0; i < FailureThreshold-1; i++ {
				_ = call(t, b)
			}
			f.set(live)
			_ = call(t, b)
			f.set(errDown)
			for i := 0; i < FailureThreshold-1; i++ {
				_ = call(t, b)
			}
			if b.state != stateClosed {
				t.Fatalf("ответ %s не сбросил счётчик: state = %v", name, b.state)
			}
		})
	}
}

func TestBreakerIgnoresClientCancel(t *testing.T) {
	f := &fakeCalc{err: unavailable(context.Canceled)}
	b, _ := newTestBreaker(f)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	for i := 0; i < FailureThreshold*2; i++ {
		_, _ = b.Calculate(ctx, Input{})
	}
	if b.state != stateClosed || b.failures != 0 {
		t.Fatalf("отмена клиентом посчитана отказом: state = %v, failures = %d", b.state, b.failures)
	}
}

func TestBreakerSingleProbeConcurrent(t *testing.T) {
	f := &fakeCalc{err: errDown}
	b, c := newTestBreaker(f)
	for i := 0; i < FailureThreshold; i++ {
		_ = call(t, b)
	}
	c.advance(OpenDuration)
	f.set(nil)
	f.gate = make(chan struct{})
	before := f.calls.Load()

	const n = 50
	var wg sync.WaitGroup
	var rejected atomic.Int32
	probeStarted := make(chan struct{})
	wg.Add(1)
	go func() { // пробный вызов зависает на gate
		defer wg.Done()
		close(probeStarted)
		_ = call(t, b)
	}()
	<-probeStarted
	for f.calls.Load() == before {
		runtime.Gosched() // ждём, пока пробный вызов займёт слот
	}
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if errors.Is(call(t, b), ErrCircuitOpen) {
				rejected.Add(1)
			}
		}()
	}
	// Остальные вызовы не ждут пробного: они отклоняются сразу.
	for rejected.Load() < n {
		runtime.Gosched()
	}
	close(f.gate)
	wg.Wait()
	if got := f.calls.Load() - before; got != 1 {
		t.Fatalf("в half-open до Rust дошло %d вызовов, want 1", got)
	}
	if b.state != stateClosed {
		t.Fatalf("state = %v", b.state)
	}
}
