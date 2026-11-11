//go:build integration

package transactions_test

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"microinvest/api/internal/testutil"
)

const workers = 10

// race запускает workers одновременных POST с одним ключом; общий старт через закрытие канала.
func race(t *testing.T, s *testutil.Server, token, pid, key string, body func(i int) any) []testutil.Response {
	t.Helper()
	start := make(chan struct{})
	out := make([]testutil.Response, workers)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			out[i] = post(t, s, token, pid, key, body(i))
		}(i)
	}
	close(start)
	wg.Wait()
	return out
}

func TestConcurrentSameKeySameBody(t *testing.T) {
	s := testutil.NewTestServer(t)
	_, token := testutil.MustRegister(t, s)
	pid := portfolioOf(t, s, token)
	key := uuid.NewString()

	resps := race(t, s, token, pid, key, func(int) any { return contribution("1500.00") })
	var created, replayed int
	ids := map[string]bool{}
	for _, r := range resps {
		switch r.Status {
		case http.StatusCreated:
			created++
		case http.StatusOK:
			replayed++
		default:
			t.Fatalf("unexpected status %d: %s", r.Status, r.Body)
		}
		ids[txOf(t, r)["id"].(string)] = true
	}
	if created != 1 || replayed != workers-1 || len(ids) != 1 {
		t.Fatalf("created=%d replayed=%d distinct ids=%d", created, replayed, len(ids))
	}
	if n := txCount(t, s, pid); n != 1 {
		t.Fatalf("rows = %d, want 1", n)
	}
	if total := portfolioTotal(t, s, token, pid); total != "1500.00" {
		t.Fatalf("total = %s", total)
	}
}

func TestConcurrentSameKeyDifferentBodies(t *testing.T) {
	s := testutil.NewTestServer(t)
	_, token := testutil.MustRegister(t, s)
	pid := portfolioOf(t, s, token)
	key := uuid.NewString()

	resps := race(t, s, token, pid, key, func(i int) any { return contribution(fmt.Sprintf("%d.00", 100+i)) })
	var created, conflicts int
	var winner string
	for _, r := range resps {
		switch r.Status {
		case http.StatusCreated:
			created++
			winner = txOf(t, r)["amount"].(string)
		case http.StatusConflict:
			conflicts++
			if code, _ := r.ErrorCode(t); code != "IDEMPOTENCY_CONFLICT" {
				t.Fatalf("code %s", code)
			}
		default:
			// 200 невозможен: все тела различны, совпасть с победителем может только он сам.
			t.Fatalf("unexpected status %d: %s", r.Status, r.Body)
		}
	}
	if created != 1 || conflicts != workers-1 {
		t.Fatalf("created=%d conflicts=%d", created, conflicts)
	}
	if n := txCount(t, s, pid); n != 1 {
		t.Fatalf("rows = %d, want 1", n)
	}
	if total := portfolioTotal(t, s, token, pid); total != winner {
		t.Fatalf("total %s != winner amount %s", total, winner)
	}
}

func TestConcurrentDifferentKeysAllCreated(t *testing.T) {
	s := testutil.NewTestServer(t)
	_, token := testutil.MustRegister(t, s)
	pid := portfolioOf(t, s, token)

	start := make(chan struct{})
	var wg sync.WaitGroup
	statuses := make([]int, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			statuses[i] = post(t, s, token, pid, uuid.NewString(), contribution("10.00")).Status
		}(i)
	}
	close(start)
	wg.Wait()
	for _, st := range statuses {
		if st != http.StatusCreated {
			t.Fatalf("statuses %v", statuses)
		}
	}
	if total := portfolioTotal(t, s, token, pid); total != "100.00" || txCount(t, s, pid) != workers {
		t.Fatalf("total = %s", total)
	}
}

// TestLostResponseRetry: клиент не получил ответ (обрыв/тайм-аут) и повторяет тот же запрос
// с тем же ключом — в журнале ровно одна операция.
func TestLostResponseRetry(t *testing.T) {
	s := testutil.NewTestServer(t)
	_, token := testutil.MustRegister(t, s)
	pid := portfolioOf(t, s, token)
	body := []byte(`{"amount":"700.00","operation_type":"CONTRIBUTION"}`)

	send := func(ctx context.Context, key string) (*http.Response, error) {
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.URL+txPath(pid), bytes.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Idempotency-Key", key)
		return s.Client().Do(req)
	}

	// 1) Ответ получен на уровне TCP, но тело не прочитано — клиент «не знает» результата.
	key := uuid.NewString()
	resp, err := send(context.Background(), key)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	r := post(t, s, token, pid, key, string(body))
	if r.Status != http.StatusOK || txCount(t, s, pid) != 1 {
		t.Fatalf("retry after unread response: %d %s", r.Status, r.Body)
	}

	// 2) Клиентский тайм-аут прерывает запрос; запрос мог как закоммититься, так и откатиться.
	// Повторы с тем же ключом до успеха дают ровно одну новую операцию.
	key2 := uuid.NewString()
	ctx, cancel := context.WithTimeout(context.Background(), time.Millisecond)
	if resp, err := send(ctx, key2); err == nil {
		_ = resp.Body.Close()
	}
	cancel()
	var final testutil.Response
	for i := 0; i < 3; i++ {
		final = post(t, s, token, pid, key2, string(body))
		if final.Status == http.StatusOK || final.Status == http.StatusCreated {
			break
		}
	}
	if final.Status != http.StatusOK && final.Status != http.StatusCreated {
		t.Fatalf("retry after timeout: %d %s", final.Status, final.Body)
	}
	if n := txCount(t, s, pid); n != 2 {
		t.Fatalf("rows = %d, want 2 (one per key)", n)
	}
}
