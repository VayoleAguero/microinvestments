//go:build integration

package transactions_test

import (
	"net/http"
	"testing"

	"github.com/google/uuid"

	"microinvest/api/internal/testutil"
)

func contribution(amount string) map[string]any {
	return map[string]any{"amount": amount, "operation_type": "CONTRIBUTION"}
}

func post(t testing.TB, s *testutil.Server, token, pid, key string, body any) testutil.Response {
	t.Helper()
	var h map[string]string
	if key != "" {
		h = map[string]string{"Idempotency-Key": key}
	}
	return s.DoWithHeaders(t, http.MethodPost, txPath(pid), token, h, body)
}

func txCount(t testing.TB, s *testutil.Server, pid string) int {
	t.Helper()
	var n int
	if err := s.DB.QueryRow(`SELECT count(*) FROM virtual_transactions WHERE portfolio_id = $1`, pid).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func portfolioTotal(t testing.TB, s *testutil.Server, token, pid string) string {
	t.Helper()
	return s.Do(t, http.MethodGet, "/api/v1/portfolios/"+pid, token, nil).JSON(t)["total_contributed"].(string)
}

func txOf(t testing.TB, r testutil.Response) map[string]any {
	t.Helper()
	body := r.JSON(t)
	tx, ok := body["transaction"].(map[string]any)
	if !ok || len(body) != 2 || len(tx) != 5 {
		t.Fatalf("unexpected response shape: %s", r.Body)
	}
	return tx
}

func TestContributionCreateAndReplay(t *testing.T) {
	s := testutil.NewTestServer(t)
	_, token := testutil.MustRegister(t, s)
	pid := portfolioOf(t, s, token)
	key := uuid.NewString()

	first := post(t, s, token, pid, key, contribution("1500.00"))
	if first.Status != http.StatusCreated {
		t.Fatalf("first: %d %s", first.Status, first.Body)
	}
	tx1 := txOf(t, first)
	if tx1["amount"] != "1500.00" || tx1["portfolio_id"] != pid || tx1["operation_type"] != "CONTRIBUTION" ||
		first.JSON(t)["current_total_contributed"] != "1500.00" {
		t.Fatalf("first body: %s", first.Body)
	}

	// Повтор тем же ключом и телом → 200, та же операция, строка одна.
	again := post(t, s, token, pid, key, contribution("1500.00"))
	if again.Status != http.StatusOK {
		t.Fatalf("replay: %d %s", again.Status, again.Body)
	}
	tx2 := txOf(t, again)
	if tx2["id"] != tx1["id"] || tx2["created_at"] != tx1["created_at"] || tx2["amount"] != "1500.00" {
		t.Fatalf("replay returned another operation: %v vs %v", tx2, tx1)
	}
	if n := txCount(t, s, pid); n != 1 {
		t.Fatalf("rows = %d, want 1", n)
	}

	// Другой ключ — новая операция; ответ на повтор первого показывает ТЕКУЩИЙ баланс.
	if r := post(t, s, token, pid, uuid.NewString(), contribution("3000")); r.Status != http.StatusCreated ||
		r.JSON(t)["current_total_contributed"] != "4500.00" {
		t.Fatalf("second contribution: %d %s", r.Status, r.Body)
	}
	replay := post(t, s, token, pid, key, contribution("1500.00"))
	if replay.Status != http.StatusOK || txOf(t, replay)["id"] != tx1["id"] || replay.JSON(t)["current_total_contributed"] != "4500.00" {
		t.Fatalf("replay after other contribution: %d %s", replay.Status, replay.Body)
	}
	if total := portfolioTotal(t, s, token, pid); total != "4500.00" {
		t.Fatalf("portfolio total = %s", total)
	}
}

func TestContributionAmountNormalization(t *testing.T) {
	s := testutil.NewTestServer(t)
	_, token := testutil.MustRegister(t, s)
	pid := portfolioOf(t, s, token)
	key := uuid.NewString()

	first := post(t, s, token, pid, key, contribution("15"))
	if first.Status != http.StatusCreated || txOf(t, first)["amount"] != "15.00" {
		t.Fatalf("first: %d %s", first.Status, first.Body)
	}
	for _, a := range []string{"15.0", "15.00"} {
		r := post(t, s, token, pid, key, contribution(a))
		if r.Status != http.StatusOK || txOf(t, r)["id"] != txOf(t, first)["id"] {
			t.Fatalf("%q: %d %s", a, r.Status, r.Body)
		}
	}
	if n := txCount(t, s, pid); n != 1 {
		t.Fatalf("rows = %d", n)
	}
}

func TestContributionIdempotencyConflict(t *testing.T) {
	s := testutil.NewTestServer(t)
	_, token := testutil.MustRegister(t, s)
	pid := portfolioOf(t, s, token)
	key := uuid.NewString()

	if r := post(t, s, token, pid, key, contribution("100.00")); r.Status != http.StatusCreated {
		t.Fatalf("first: %d %s", r.Status, r.Body)
	}
	r := post(t, s, token, pid, key, contribution("100.01"))
	if r.Status != http.StatusConflict {
		t.Fatalf("other amount: %d %s", r.Status, r.Body)
	}
	if code, _ := r.ErrorCode(t); code != "IDEMPOTENCY_CONFLICT" {
		t.Fatalf("code = %s", code)
	}
	if total := portfolioTotal(t, s, token, pid); total != "100.00" || txCount(t, s, pid) != 1 {
		t.Fatalf("balance changed after 409: %s", total)
	}

	// Тот же ключ, другой (тоже свой) портфель → 409: портфель входит в хэш.
	var pid2 string
	if err := s.DB.QueryRow(`INSERT INTO portfolios (user_id, title)
		SELECT user_id, 'Второй' FROM portfolios WHERE id = $1 RETURNING id`, pid).Scan(&pid2); err != nil {
		t.Fatal(err)
	}
	r = post(t, s, token, pid2, key, contribution("100.00"))
	if r.Status != http.StatusConflict || txCount(t, s, pid2) != 0 {
		t.Fatalf("same key, other portfolio: %d %s", r.Status, r.Body)
	}

	// Ключ одного пользователя не мешает другому: уникальность — (user_id, key).
	_, tokenB := testutil.MustRegister(t, s)
	pidB := portfolioOf(t, s, tokenB)
	if r := post(t, s, tokenB, pidB, key, contribution("100.00")); r.Status != http.StatusCreated {
		t.Fatalf("same key for other user: %d %s", r.Status, r.Body)
	}
}

func TestContributionValidationWritesNothing(t *testing.T) {
	s := testutil.NewTestServer(t)
	_, token := testutil.MustRegister(t, s)
	pid := portfolioOf(t, s, token)

	cases := []struct {
		name   string
		key    string
		body   any
		status int
		field  string
	}{
		{"no key", "", contribution("10.00"), 422, "Idempotency-Key"},
		{"key not uuid", "abc", contribution("10.00"), 422, "Idempotency-Key"},
		{"amount as number", uuid.NewString(), map[string]any{"amount": 10, "operation_type": "CONTRIBUTION"}, 422, "amount"},
		{"amount missing", uuid.NewString(), map[string]any{"operation_type": "CONTRIBUTION"}, 422, "amount"},
		{"amount zero", uuid.NewString(), contribution("0.00"), 422, "amount"},
		{"amount too big", uuid.NewString(), contribution("1000000.01"), 422, "amount"},
		{"amount negative", uuid.NewString(), contribution("-5"), 422, "amount"},
		{"amount 3 decimals", uuid.NewString(), contribution("1.005"), 422, "amount"},
		{"amount exp", uuid.NewString(), contribution("1e3"), 422, "amount"},
		{"amount NaN", uuid.NewString(), contribution("NaN"), 422, "amount"},
		{"op missing", uuid.NewString(), map[string]any{"amount": "10.00"}, 422, "operation_type"},
		{"op other", uuid.NewString(), map[string]any{"amount": "10.00", "operation_type": "WITHDRAWAL"}, 422, "operation_type"},
		{"op lowercase", uuid.NewString(), map[string]any{"amount": "10.00", "operation_type": "contribution"}, 422, "operation_type"},
		{"user_id in body", uuid.NewString(), map[string]any{"amount": "10.00", "operation_type": "CONTRIBUTION", "user_id": uuid.NewString()}, 422, "user_id"},
		{"malformed", uuid.NewString(), `{"amount":`, 400, ""},
	}
	for _, c := range cases {
		r := post(t, s, token, pid, c.key, c.body)
		if r.Status != c.status {
			t.Errorf("%s: %d, want %d: %s", c.name, r.Status, c.status, r.Body)
			continue
		}
		if code, field := r.ErrorCode(t); code != "VALIDATION_ERROR" || field != c.field {
			t.Errorf("%s: code=%s field=%q, want %q", c.name, code, field, c.field)
		}
	}
	if r := post(t, s, token, "nope", uuid.NewString(), contribution("1.00")); r.Status != http.StatusUnprocessableEntity {
		t.Errorf("bad portfolio uuid: %d", r.Status)
	}
	if r := post(t, s, token, pid, uuid.NewString(), map[string]any{"amount": "1.00", "operation_type": "CONTRIBUTION", "x": 1}); r.Status != 422 {
		t.Errorf("unknown field: %d", r.Status)
	}
	// Без токена — 401 до любой записи.
	if r := post(t, s, "", pid, uuid.NewString(), contribution("1.00")); r.Status != http.StatusUnauthorized {
		t.Errorf("no token: %d", r.Status)
	}
	if n := txCount(t, s, pid); n != 0 {
		t.Fatalf("invalid requests wrote %d rows", n)
	}
	// Границы диапазона допустимы.
	for _, a := range []string{"0.01", "1000000.00"} {
		if r := post(t, s, token, pid, uuid.NewString(), contribution(a)); r.Status != http.StatusCreated {
			t.Errorf("boundary %s: %d %s", a, r.Status, r.Body)
		}
	}
}
