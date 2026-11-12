//go:build e2e

package e2e

import (
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

func (c *client) txCount(t *testing.T) string {
	t.Helper()
	return psql(t, "SELECT count(*) FROM virtual_transactions WHERE user_id='"+c.userID+"'")
}

func (c *client) attemptCount(t *testing.T) string {
	t.Helper()
	return psql(t, "SELECT count(*) FROM quiz_attempts WHERE user_id='"+c.userID+"'")
}

// Сценарий 4: без Idempotency-Key (или с невалидным) — 4xx, строк 0.
func TestNFR03_MissingIdempotencyKey(t *testing.T) {
	u := register(t)
	for _, key := range []string{"", "not-a-uuid", "   "} {
		r := u.contribute(t, "1500.00", key)
		if r.Status != 422 && r.Status != 400 {
			t.Errorf("взнос с ключом %q: ожидался 400/422, получен %d", key, r.Status)
		}
		r = u.do(t, "POST", "/api/v1/learning/modules/"+module1+"/attempts", answers(module1), key)
		if r.Status != 422 && r.Status != 400 {
			t.Errorf("попытка с ключом %q: ожидался 400/422, получен %d", key, r.Status)
		}
	}
	if n := u.txCount(t); n != "0" {
		t.Errorf("virtual_transactions: %s строк, ожидалось 0", n)
	}
	if n := u.attemptCount(t); n != "0" {
		t.Errorf("quiz_attempts: %s строк, ожидалось 0", n)
	}
	if u.total(t) != "0.00" {
		t.Error("баланс изменился")
	}
}

// Сценарий 5: тот же ключ + другое тело → 409, баланс и попытки прежние.
func TestNFR03_SameKeyDifferentBody409(t *testing.T) {
	u := register(t)
	key := newKey()
	expect(t, u.contribute(t, "1500.00", key), 201, "первый взнос")
	r := u.contribute(t, "1600.00", key)
	expect(t, r, 409, "тот же ключ, другая сумма")
	if code := r.ErrCode(t); code != "IDEMPOTENCY_CONFLICT" {
		t.Errorf("error.code = %q", code)
	}
	if got := u.total(t); got != "1500.00" {
		t.Errorf("баланс %s, ожидался 1500.00", got)
	}
	if n := u.txCount(t); n != "1" {
		t.Errorf("строк %s, ожидалась 1", n)
	}

	akey := newKey()
	expect(t, u.do(t, "POST", "/api/v1/learning/modules/"+module1+"/attempts", answers(module1), akey), 201, "попытка")
	bad := answers(module1)
	first := bad["answers"].([]map[string]string)[0]
	first["option_id"] = wrong[module1][first["question_id"]]
	r = u.do(t, "POST", "/api/v1/learning/modules/"+module1+"/attempts", bad, akey)
	expect(t, r, 409, "тот же ключ попытки, другие ответы")
	// тот же ключ на другой модуль — тоже другой запрос
	r = u.do(t, "POST", "/api/v1/learning/modules/"+module2+"/attempts", answers(module2), akey)
	expect(t, r, 409, "тот же ключ попытки, другой модуль")
	if n := u.attemptCount(t); n != "1" {
		t.Errorf("quiz_attempts: %s, ожидалась 1", n)
	}
}

// Сценарий 6: 10 конкурентных запросов с одним ключом → одна операция, один UUID.
func TestNFR03_TenConcurrentSameKey(t *testing.T) {
	u := register(t)
	key := newKey()
	const n = 10
	var wg sync.WaitGroup
	start := make(chan struct{})
	results := make([]resp, n)
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			results[i] = u.contribute(t, "1500.00", key)
		}()
	}
	close(start)
	wg.Wait()

	ids := map[string]bool{}
	created := 0
	for i, r := range results {
		switch r.Status {
		case 201:
			created++
		case 200:
		default:
			t.Errorf("запрос %d: %d %s", i, r.Status, r.Body)
			continue
		}
		tx := r.JSON(t)["transaction"].(map[string]any)
		ids[tx["id"].(string)] = true
	}
	if created != 1 {
		t.Errorf("201 получено %d раз, ожидался 1", created)
	}
	if len(ids) != 1 {
		t.Errorf("разных id операций: %d (%v)", len(ids), ids)
	}
	if c := u.txCount(t); c != "1" {
		t.Errorf("строк %s, ожидалась 1", c)
	}
	if got := u.total(t); got != "1500.00" {
		t.Errorf("баланс %s", got)
	}

	// То же для попыток урока: одна попытка, одно достижение.
	akey := newKey()
	aresults := make([]resp, n)
	start = make(chan struct{})
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			aresults[i] = u.do(t, "POST", "/api/v1/learning/modules/"+module1+"/attempts", answers(module1), akey)
		}()
	}
	close(start)
	wg.Wait()
	attemptIDs := map[string]bool{}
	for i, r := range aresults {
		if r.Status != 201 && r.Status != 200 {
			t.Errorf("попытка %d: %d %s", i, r.Status, r.Body)
			continue
		}
		attemptIDs[r.JSON(t)["attempt_id"].(string)] = true
	}
	if len(attemptIDs) != 1 {
		t.Errorf("разных attempt_id: %d", len(attemptIDs))
	}
	if c := u.attemptCount(t); c != "1" {
		t.Errorf("quiz_attempts: %s", c)
	}
	if c := psql(t, "SELECT count(*) FROM user_achievements WHERE user_id='"+u.userID+"'"); c != "1" {
		t.Errorf("user_achievements: %s, ожидалось 1", c)
	}
}

// Сценарий 7: ответ потерян (клиентский тайм-аут), повтор тем же ключом → ровно 1 строка.
// Тайм-ауты подобраны так, чтобы обрыв случался и до, и после COMMIT на сервере.
func TestNFR03_TimeoutThenRetrySameKey(t *testing.T) {
	u := register(t)
	outcomes := map[int]int{}
	for i, d := range []time.Duration{time.Millisecond, 5 * time.Millisecond, 15 * time.Millisecond,
		30 * time.Millisecond, 60 * time.Millisecond, 120 * time.Millisecond, 250 * time.Millisecond} {
		key := newKey()
		impatient := *u
		impatient.http = &http.Client{Timeout: d}
		lost := postIgnoringResponse(&impatient, "/api/v1/portfolios/"+u.portfolio+"/transactions",
			`{"amount":"10.00","operation_type":"CONTRIBUTION"}`, key) != nil

		time.Sleep(300 * time.Millisecond) // сервер мог завершить транзакцию после разрыва
		r := u.contribute(t, "10.00", key)
		if r.Status != 200 && r.Status != 201 {
			t.Fatalf("тайм-аут %v: повтор %d %s", d, r.Status, r.Body)
		}
		if !lost && r.Status != 200 {
			t.Errorf("тайм-аут %v: первый ответ получен, а повтор дал %d", d, r.Status)
		}
		outcomes[r.Status]++
		t.Logf("тайм-аут %-6v ответ потерян=%v → повтор %d", d, lost, r.Status)
		if c := psql(t, "SELECT count(*) FROM virtual_transactions WHERE idempotency_key='"+key+"'"); c != "1" {
			t.Errorf("тайм-аут %v: строк с ключом %s, ожидалась ровно 1", d, c)
		}
		r2 := u.contribute(t, "10.00", key)
		expect(t, r2, 200, "второй повтор")
		if r.JSON(t)["transaction"].(map[string]any)["id"] != r2.JSON(t)["transaction"].(map[string]any)["id"] {
			t.Error("повторы вернули разные операции")
		}
		if want := (i + 1) * 10; u.total(t) != fmtRub(want) {
			t.Errorf("баланс %s, ожидался %s", u.total(t), fmtRub(want))
		}
	}
	t.Logf("итог: повтор 201 (до COMMIT) — %d, 200 (после COMMIT/ответ дошёл) — %d", outcomes[201], outcomes[200])
}

func fmtRub(units int) string { return strconv.Itoa(units) + ".00" }

// Сценарий 7 (детерминированно): запрос отправлен целиком, соединение закрыто сразу —
// ответ гарантированно потерян. Сервер мог закоммитить или откатить; повтор → ровно 1 строка.
func TestNFR03_ConnectionDroppedAfterSend(t *testing.T) {
	u := register(t)
	host := strings.TrimPrefix(baseURL, "http://")
	for i := range 5 {
		key := newKey()
		body := `{"amount":"10.00","operation_type":"CONTRIBUTION"}`
		raw := "POST /api/v1/portfolios/" + u.portfolio + "/transactions HTTP/1.1\r\n" +
			"Host: " + host + "\r\nContent-Type: application/json\r\n" +
			"Authorization: Bearer " + u.token + "\r\nIdempotency-Key: " + key + "\r\n" +
			"Content-Length: " + strconv.Itoa(len(body)) + "\r\nConnection: close\r\n\r\n" + body
		conn, err := net.Dial("tcp", host)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := conn.Write([]byte(raw)); err != nil {
			t.Fatal(err)
		}
		if i%2 == 1 {
			time.Sleep(2 * time.Millisecond) // разные моменты разрыва
		}
		conn.Close()

		time.Sleep(300 * time.Millisecond)
		r := u.contribute(t, "10.00", key)
		if r.Status != 200 && r.Status != 201 {
			t.Fatalf("повтор: %d %s", r.Status, r.Body)
		}
		t.Logf("разрыв #%d → повтор %d", i+1, r.Status)
		if c := psql(t, "SELECT count(*) FROM virtual_transactions WHERE idempotency_key='"+key+"'"); c != "1" {
			t.Errorf("строк с ключом: %s, ожидалась ровно 1", c)
		}
	}
	if got, want := u.total(t), fmtRub(50); got != want {
		t.Errorf("баланс %s, ожидался %s", got, want)
	}
}

// postIgnoringResponse отправляет запрос клиентом с коротким тайм-аутом и возвращает
// ошибку сети (ожидаемо: тайм-аут), не валя тест.
func postIgnoringResponse(c *client, path, body, key string) error {
	req, err := http.NewRequest("POST", baseURL+path, strings.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Idempotency-Key", key)
	res, err := c.http.Do(req)
	if err != nil {
		return err // ожидаемо: тайм-аут клиента, сервер мог успеть или не успеть COMMIT
	}
	res.Body.Close()
	return nil
}

// Сценарий 8: повторная сдача урока разными ключами → одно достижение.
func TestFR08_RepeatLessonOneAchievement(t *testing.T) {
	u := register(t)
	for i := 1; i <= 3; i++ {
		r := u.do(t, "POST", "/api/v1/learning/modules/"+module1+"/attempts", answers(module1), newKey())
		expect(t, r, 201, "сдача урока")
		got := r.JSON(t)["new_achievements"].([]any)
		if i == 1 && len(got) != 1 {
			t.Errorf("первая сдача: new_achievements = %v", got)
		}
		if i > 1 && len(got) != 0 {
			t.Errorf("сдача %d: повторное достижение %v", i, got)
		}
	}
	if c := psql(t, "SELECT count(*) FROM user_achievements WHERE user_id='"+u.userID+"'"); c != "1" {
		t.Errorf("user_achievements: %s, ожидалось 1", c)
	}
	if c := u.attemptCount(t); c != "3" {
		t.Errorf("quiz_attempts: %s, ожидалось 3 (каждая попытка сохраняется)", c)
	}
	r := u.do(t, "GET", "/api/v1/learning/progress", nil, "")
	expect(t, r, 200, "progress")
	if p := r.JSON(t)["passed_modules"]; p != float64(1) {
		t.Errorf("passed_modules = %v", p)
	}
	// Три урока → ровно два достижения, без денежных наград.
	for _, m := range []string{module2, module3} {
		expect(t, u.do(t, "POST", "/api/v1/learning/modules/"+m+"/attempts", answers(m), newKey()), 201, "урок")
	}
	r = u.do(t, "GET", "/api/v1/achievements", nil, "")
	expect(t, r, 200, "achievements")
	unlocked := 0
	for _, a := range r.JSON(t)["items"].([]any) {
		if a.(map[string]any)["unlocked"] == true {
			unlocked++
		}
	}
	if unlocked != 2 {
		t.Errorf("получено достижений %d, ожидалось 2", unlocked)
	}
	if u.total(t) != "0.00" {
		t.Error("за обучение изменился виртуальный баланс — награды должны быть только учебными")
	}
}
