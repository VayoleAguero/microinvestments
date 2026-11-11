//go:build integration

package transactions_test

import (
	"fmt"
	"net/http"
	"sort"
	"testing"
	"time"

	"github.com/google/uuid"

	"microinvest/api/internal/testutil"
)

// portfolioOf возвращает id единственного портфеля пользователя.
func portfolioOf(t *testing.T, s *testutil.Server, token string) string {
	t.Helper()
	resp := s.Do(t, http.MethodGet, "/api/v1/portfolios", token, nil)
	items, _ := resp.JSON(t)["items"].([]any)
	if resp.Status != http.StatusOK || len(items) != 1 {
		t.Fatalf("portfolios: %d %s", resp.Status, resp.Body)
	}
	return items[0].(map[string]any)["id"].(string)
}

func txPath(portfolioID string) string { return "/api/v1/portfolios/" + portfolioID + "/transactions" }

type seeded struct {
	id        string
	createdAt time.Time
}

func TestTransactionHistoryOrderAndPagination(t *testing.T) {
	s := testutil.NewTestServer(t)
	_, token := testutil.MustRegister(t, s)
	pid := portfolioOf(t, s, token)

	// 7 операций; у трёх одинаковый created_at — порядок между ними задаёт id DESC.
	base := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)
	stamps := []time.Time{base, base.Add(time.Minute), base.Add(2 * time.Minute), base.Add(2 * time.Minute),
		base.Add(2 * time.Minute), base.Add(3 * time.Minute), base.Add(4 * time.Minute)}
	var rows []seeded
	for i, ts := range stamps {
		var id string
		err := s.DB.QueryRow(`INSERT INTO virtual_transactions
			(portfolio_id, user_id, amount, operation_type, idempotency_key, request_hash, created_at)
			SELECT p.id, p.user_id, $2::numeric, 'CONTRIBUTION', $3, repeat('b', 64), $4
			FROM portfolios p WHERE p.id = $1 RETURNING id`,
			pid, fmt.Sprintf("%d.00", 100+i), uuid.New(), ts).Scan(&id)
		if err != nil {
			t.Fatal(err)
		}
		rows = append(rows, seeded{id, ts})
	}
	sort.Slice(rows, func(i, j int) bool {
		if !rows[i].createdAt.Equal(rows[j].createdAt) {
			return rows[i].createdAt.After(rows[j].createdAt)
		}
		return rows[i].id > rows[j].id // uuid.String() — шестнадцатеричный, порядок совпадает с uuid в PostgreSQL
	})

	var got []string
	for offset := 0; ; offset += 3 {
		resp := s.Do(t, http.MethodGet, fmt.Sprintf("%s?limit=3&offset=%d", txPath(pid), offset), token, nil)
		if resp.Status != http.StatusOK {
			t.Fatalf("list: %d %s", resp.Status, resp.Body)
		}
		page := resp.JSON(t)
		for _, it := range page["items"].([]any) {
			tx := it.(map[string]any)
			if len(tx) != 5 || tx["portfolio_id"] != pid || tx["operation_type"] != "CONTRIBUTION" {
				t.Fatalf("bad item: %v", tx)
			}
			got = append(got, tx["id"].(string))
		}
		if page["has_more"] != true {
			break
		}
	}
	if len(got) != len(rows) {
		t.Fatalf("got %d items, want %d", len(got), len(rows))
	}
	for i := range rows {
		if got[i] != rows[i].id {
			t.Fatalf("order mismatch at %d: got %v, want %v", i, got, rows)
		}
	}

	first := s.Do(t, http.MethodGet, txPath(pid)+"?limit=1", token, nil).JSON(t)["items"].([]any)[0].(map[string]any)
	if first["amount"] != "106.00" || first["created_at"] != "2026-11-01T10:04:00Z" {
		t.Fatalf("first item: %v", first)
	}
}

func TestTransactionHistoryEmptyAndIsolation(t *testing.T) {
	s := testutil.NewTestServer(t)
	_, tokenA := testutil.MustRegister(t, s)
	_, tokenB := testutil.MustRegister(t, s)
	pidA := portfolioOf(t, s, tokenA)

	resp := s.Do(t, http.MethodGet, txPath(pidA), tokenA, nil)
	if resp.Status != http.StatusOK || string(resp.Body) != `{"items":[],"limit":20,"offset":0,"has_more":false}` {
		t.Fatalf("empty history: %d %s", resp.Status, resp.Body)
	}

	for _, p := range []string{pidA, uuid.NewString()} {
		r := s.Do(t, http.MethodGet, txPath(p), tokenB, nil)
		if r.Status != http.StatusNotFound {
			t.Errorf("B reads history of %s: %d %s", p, r.Status, r.Body)
		}
	}
	r := s.Do(t, http.MethodGet, txPath("zzz"), tokenA, nil)
	if _, field := r.ErrorCode(t); r.Status != http.StatusUnprocessableEntity || field != "id" {
		t.Errorf("bad uuid: %d %s", r.Status, r.Body)
	}
	if r := s.Do(t, http.MethodGet, txPath(pidA), "", nil); r.Status != http.StatusUnauthorized {
		t.Errorf("no token: %d", r.Status)
	}
	if r := s.Do(t, http.MethodGet, txPath(pidA)+"?offset=-5", tokenA, nil); r.Status != http.StatusUnprocessableEntity {
		t.Errorf("offset=-5: %d", r.Status)
	}
}
