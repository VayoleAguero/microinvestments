//go:build e2e

package e2e

import (
	"encoding/json"
	"strings"
	"testing"
)

// Сценарий 9: тело больше 64 KiB → 413 на всех write-эндпоинтах, без записей.
func TestNFR04_BodyTooLarge413(t *testing.T) {
	u := register(t)
	big := `{"title":"` + strings.Repeat("я", 36*1024) + `","target_amount":"1.00","contribution_amount":"1.00","period_months":1}` // ≈ 72 KiB
	if len(big) < 70*1024 {
		t.Fatalf("тело %d байт — меньше 70 KiB", len(big))
	}
	cases := []struct{ path, key string }{
		{"/api/v1/auth/register", ""},
		{"/api/v1/auth/login", ""},
		{"/api/v1/goals", ""},
		{"/api/v1/portfolios/" + u.portfolio + "/transactions", newKey()},
		{"/api/v1/projections", ""},
		{"/api/v1/learning/modules/" + module1 + "/attempts", newKey()},
	}
	for _, tc := range cases {
		c := u
		if strings.HasPrefix(tc.path, "/api/v1/auth/") {
			c = anon()
		}
		r := c.do(t, "POST", tc.path, big, tc.key)
		if r.Status != 413 {
			t.Errorf("POST %s: ожидался 413, получен %d", tc.path, r.Status)
		} else if code := r.ErrCode(t); code != "PAYLOAD_TOO_LARGE" {
			t.Errorf("POST %s: error.code = %q", tc.path, code)
		}
	}
	r := u.do(t, "PATCH", "/api/v1/goals/"+u.createGoal(t, "g")["id"].(string), big, "")
	if r.Status != 413 {
		t.Errorf("PATCH goal: ожидался 413, получен %d", r.Status)
	}
	if n := psql(t, "SELECT count(*) FROM goals WHERE user_id='"+u.userID+"'"); n != "1" {
		t.Errorf("goals: %s, ожидалась 1 (только контрольная)", n)
	}
	if n := u.txCount(t); n != "0" {
		t.Errorf("virtual_transactions: %s", n)
	}
}

// Сценарий 10: неверный JSON → 400, неверный тип/лишнее поле/неверная сумма → 422 с полем.
func TestNFR04_MalformedAndWrongTypes(t *testing.T) {
	u := register(t)
	tx := "/api/v1/portfolios/" + u.portfolio + "/transactions"
	cases := []struct {
		name, path, body string
		status           int
		field            string
	}{
		{"обрезанный JSON", tx, `{"amount":"1500"`, 400, ""},
		{"не JSON", tx, `amount=1500`, 400, ""},
		{"два объекта", tx, `{"amount":"1.00","operation_type":"CONTRIBUTION"}{}`, 400, ""},
		{"массив вместо объекта", tx, `[]`, 422, "body"},
		{"сумма числом", tx, `{"amount":1500,"operation_type":"CONTRIBUTION"}`, 422, "amount"},
		{"сумма 3 знака", tx, `{"amount":"1500.001","operation_type":"CONTRIBUTION"}`, 422, "amount"},
		{"сумма с запятой", tx, `{"amount":"1500,00","operation_type":"CONTRIBUTION"}`, 422, "amount"},
		{"сумма 0", tx, `{"amount":"0.00","operation_type":"CONTRIBUTION"}`, 422, "amount"},
		{"сумма выше лимита", tx, `{"amount":"1000000.01","operation_type":"CONTRIBUTION"}`, 422, "amount"},
		{"сумма экспонентой", tx, `{"amount":"1e3","operation_type":"CONTRIBUTION"}`, 422, "amount"},
		{"чужой тип операции", tx, `{"amount":"1.00","operation_type":"WITHDRAWAL"}`, 422, "operation_type"},
		{"лишнее поле", tx, `{"amount":"1.00","operation_type":"CONTRIBUTION","user_id":"x"}`, 422, "user_id"},
		{"months строкой", "/api/v1/projections", `{"initial_amount":"1.00","periodic_contribution":"1.00","months":"12","annual_rate_percent":"6.0000"}`, 422, "months"},
		{"months 0", "/api/v1/projections", `{"initial_amount":"1.00","periodic_contribution":"1.00","months":0,"annual_rate_percent":"6.0000"}`, 422, "months"},
		{"ставка числом", "/api/v1/projections", `{"initial_amount":"1.00","periodic_contribution":"1.00","months":12,"annual_rate_percent":6}`, 422, "annual_rate_percent"},
		{"цель без названия", "/api/v1/goals", `{"title":"","target_amount":"1.00","contribution_amount":"1.00","period_months":1}`, 422, "title"},
	}
	for _, tc := range cases {
		key := ""
		if tc.path == tx {
			key = newKey()
		}
		r := u.do(t, "POST", tc.path, tc.body, key)
		if r.Status != tc.status {
			t.Errorf("%s: ожидался %d, получен %d: %s", tc.name, tc.status, r.Status, r.Body)
			continue
		}
		if tc.field != "" {
			e := r.JSON(t)["error"].(map[string]any)
			if e["code"] != "VALIDATION_ERROR" {
				t.Errorf("%s: code = %v", tc.name, e["code"])
			}
			details, _ := e["details"].(map[string]any)
			if details["field"] != tc.field {
				t.Errorf("%s: details.field = %v, ожидалось %q", tc.name, details["field"], tc.field)
			}
		}
	}
	// Content-Type не JSON → 422 по полю Content-Type.
	c := *u
	r := c.doContentType(t, tx, "text/plain", `{"amount":"1.00","operation_type":"CONTRIBUTION"}`)
	if r.Status != 422 {
		t.Errorf("text/plain: ожидался 422, получен %d", r.Status)
	}
	if n := u.txCount(t); n != "0" {
		t.Errorf("после некорректных запросов virtual_transactions = %s", n)
	}
}

// Сценарий 11: явная проверка ответов, где могли бы оказаться секретные поля
// (кроме автоматической проверки каждого ответа в client.do).
func TestNFR02_NoSensitiveFields(t *testing.T) {
	u := register(t)
	login := anon().do(t, "POST", "/api/v1/auth/login", map[string]string{"email": u.email, "password": u.password}, "")
	expect(t, login, 200, "login")
	if strings.Contains(string(login.Body), u.password) {
		t.Error("ответ login содержит пароль")
	}
	for _, p := range []string{"/api/v1/me", "/api/v1/learning/modules", "/api/v1/learning/modules/" + module1,
		"/api/v1/learning/modules/" + module2, "/api/v1/learning/modules/" + module3, "/api/v1/achievements",
		"/api/v1/learning/progress", "/api/v1/learning/course", "/api/v1/portfolios"} {
		r := u.do(t, "GET", p, nil, "")
		expect(t, r, 200, p)
		for _, bad := range []string{"password", "is_correct", "correct_option", "explanation", "request_hash", "idempotency_key"} {
			if strings.Contains(string(r.Body), `"`+bad) {
				t.Errorf("GET %s содержит поле %s", p, bad)
			}
		}
	}
	r := u.do(t, "POST", "/api/v1/learning/modules/"+module1+"/attempts", answers(module1), newKey())
	expect(t, r, 201, "attempt")
	// Разбор (results) с верным вариантом и пояснением — контракт E1: только по уже отправленной
	// попытке. Вне results правильность не раскрывается.
	body := r.JSON(t)
	results, _ := body["results"].([]any)
	delete(body, "results")
	if rest, _ := json.Marshal(body); strings.Contains(string(rest), "correct") {
		t.Errorf("результат попытки вне results раскрывает правильные ответы: %s", rest)
	}
	if len(results) != len(correct[module1]) {
		t.Errorf("results: %d, ожидалось %d", len(results), len(correct[module1]))
	}
}
