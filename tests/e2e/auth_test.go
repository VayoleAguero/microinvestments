//go:build e2e

package e2e

import (
	"crypto/ed25519"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"
)

// Сценарий 1: SQL injection в email, title, path ID — 4xx или сохранено как текст.
func TestNFR04_SQLInjection(t *testing.T) {
	tablesBefore := psql(t, "SELECT count(*) FROM pg_tables WHERE schemaname='public'")
	usersBefore := psql(t, "SELECT count(*) FROM users")

	c := anon()
	for _, email := range []string{"' OR 1=1--", "x'); DROP TABLE users;--@example.org", "a@b.c' OR '1'='1"} {
		r := c.do(t, "POST", "/api/v1/auth/register", map[string]string{"email": email, "password": "Inj_Pass_123456"}, "")
		if r.Status != 422 {
			t.Errorf("register %q: ожидался 422, получен %d", email, r.Status)
		}
		r = c.do(t, "POST", "/api/v1/auth/login", map[string]string{"email": email, "password": "x' OR '1'='1"}, "")
		if r.Status != 401 && r.Status != 422 {
			t.Errorf("login %q: ожидался 401/422, получен %d", email, r.Status)
		}
	}

	u := register(t)
	title := "x'); DROP TABLE users;--"
	g := u.createGoal(t, title)
	r := u.do(t, "GET", "/api/v1/goals/"+g["id"].(string), nil, "")
	expect(t, r, 200, "get goal")
	if got := r.JSON(t)["title"]; got != title {
		t.Errorf("title сохранён не как текст: %q", got)
	}
	for _, id := range []string{"' OR 1=1--", "1;DROP TABLE goals", "00000000-0000-0000-0000-000000000000' OR '1'='1"} {
		r := u.do(t, "GET", "/api/v1/goals/"+url.PathEscape(id), nil, "")
		if r.Status < 400 || r.Status >= 500 {
			t.Errorf("goal id %q: ожидался 4xx, получен %d", id, r.Status)
		}
	}

	if after := psql(t, "SELECT count(*) FROM pg_tables WHERE schemaname='public'"); after != tablesBefore {
		t.Errorf("число таблиц изменилось: %s → %s", tablesBefore, after)
	}
	before, _ := strconv.Atoi(usersBefore)
	after, _ := strconv.Atoi(psql(t, "SELECT count(*) FROM users"))
	if after != before+1 {
		t.Errorf("users: было %d, стало %d, ожидалось +1 (только register(t))", before, after)
	}
}

// Сценарий 2: пользователь B не видит и не меняет ресурсы A — 404 без данных A.
func TestNFR02_ForeignResources404(t *testing.T) {
	a, b := register(t), register(t)
	goal := a.createGoal(t, "Секрет A")
	gid := goal["id"].(string)
	expect(t, a.contribute(t, "100.00", newKey()), 201, "взнос A")

	cases := []struct {
		method, path string
		body         any
		key          string
	}{
		{"GET", "/api/v1/goals/" + gid, nil, ""},
		{"PATCH", "/api/v1/goals/" + gid, map[string]any{"title": "взлом"}, ""},
		{"GET", "/api/v1/portfolios/" + a.portfolio, nil, ""},
		{"GET", "/api/v1/portfolios/" + a.portfolio + "/transactions", nil, ""},
		{"POST", "/api/v1/portfolios/" + a.portfolio + "/transactions",
			map[string]string{"amount": "1.00", "operation_type": "CONTRIBUTION"}, newKey()},
		{"POST", "/api/v1/projections", map[string]any{
			"initial_amount": "1.00", "periodic_contribution": "1.00", "months": 1,
			"annual_rate_percent": "0.0000", "goal_id": gid}, ""},
	}
	for _, tc := range cases {
		r := b.do(t, tc.method, tc.path, tc.body, tc.key)
		if r.Status != 404 {
			t.Errorf("B %s %s: ожидался 404, получен %d", tc.method, tc.path, r.Status)
			continue
		}
		for _, leak := range []string{"Секрет A", a.email, a.userID, "100.00"} {
			if strings.Contains(string(r.Body), leak) {
				t.Errorf("B %s %s: тело 404 содержит данные A (%q)", tc.method, tc.path, leak)
			}
		}
	}
	// Списки B не содержат ресурсов A.
	r := b.do(t, "GET", "/api/v1/goals", nil, "")
	expect(t, r, 200, "goals B")
	if strings.Contains(string(r.Body), gid) {
		t.Error("список целей B содержит цель A")
	}
	if a.total(t) != "100.00" {
		t.Error("баланс A изменён запросами B")
	}
	if got := psql(t, "SELECT title FROM goals WHERE id='"+gid+"'"); got != "Секрет A" {
		t.Errorf("цель A изменена: %q", got)
	}
}

// Сценарий 3: поддельные, чужие и истёкшие JWT → 401.
func TestNFR01_JWTRejected(t *testing.T) {
	u := register(t)
	key := jwtKey(t)
	hs := map[string]any{"alg": "HS256", "typ": "JWT"}
	expired := claimsFor(u.userID)
	expired["iat"], expired["exp"] = time.Now().Add(-2*time.Hour).Unix(), time.Now().Add(-time.Hour).Unix()
	wrongAud, wrongIss, noExp := claimsFor(u.userID), claimsFor(u.userID), claimsFor(u.userID)
	wrongAud["aud"] = "someone-else"
	wrongIss["iss"] = "evil-issuer"
	delete(noExp, "exp")
	valid := forgeEdDSA(claimsFor(u.userID), key)
	parts := strings.Split(valid, ".")
	_, otherKey, _ := ed25519.GenerateKey(nil)
	pub := key.Public().(ed25519.PublicKey)

	tokens := map[string]string{
		"нет токена":            "",
		"мусор":                 "not-a-jwt",
		"пустая подпись":        parts[0] + "." + parts[1] + ".",
		"подпись другим ключом": forgeEdDSA(claimsFor(u.userID), otherKey),
		"alg=none":              forge(map[string]any{"alg": "none", "typ": "JWT"}, claimsFor(u.userID), ""),
		"alg=HS512":             strings.Replace(valid, parts[0], b64([]byte(`{"alg":"HS512","typ":"JWT"}`)), 1),
		// E9: подмена алгоритма — HS256, где секретом служит открытый ключ, известный всем сервисам.
		"HS256 открытым ключом": forge(hs, claimsFor(u.userID), string(pub)),
		// E9: прежний общий секрет HS256 больше не принимается.
		"HS256 прежним секретом": forge(hs, claimsFor(u.userID), "e2e_only_secret_32_bytes_minimum__"),
		"истёкший":               forgeEdDSA(expired, key),
		"чужой aud":              forgeEdDSA(wrongAud, key),
		"чужой iss":              forgeEdDSA(wrongIss, key),
		"без exp":                forgeEdDSA(noExp, key),
		"изменён sub в payload":  parts[0] + "." + b64([]byte(`{"sub":"00000000-0000-4000-8000-000000000000"}`)) + "." + parts[2],
	}
	for name, tok := range tokens {
		c := anon()
		c.token = tok
		r := c.do(t, "GET", "/api/v1/me", nil, "")
		if r.Status != 401 {
			t.Errorf("%s: ожидался 401, получен %d", name, r.Status)
		} else if code := r.ErrCode(t); code != "UNAUTHENTICATED" {
			t.Errorf("%s: error.code = %q", name, code)
		}
	}
	// Контроль: токен, подписанный закрытым ключом тестового стенда, принимается.
	c := anon()
	c.token = valid
	expect(t, c.do(t, "GET", "/api/v1/me", nil, ""), 200, "валидный токен")
}

// Сценарий 12: 6 неудачных входов подряд — 6-й 429 с Retry-After.
func TestFR01_LoginRateLimit(t *testing.T) {
	u := register(t)
	c := anon()
	for i := 1; i <= 6; i++ {
		r := c.do(t, "POST", "/api/v1/auth/login", map[string]string{"email": u.email, "password": "wrong-password-1"}, "")
		if i <= 5 && r.Status != 401 {
			t.Fatalf("попытка %d: ожидался 401, получен %d", i, r.Status)
		}
		if i == 6 {
			expect(t, r, 429, "6-я попытка")
			ra, err := strconv.Atoi(r.Header.Get("Retry-After"))
			if err != nil || ra < 1 || ra > 60 {
				t.Errorf("Retry-After = %q", r.Header.Get("Retry-After"))
			}
			if code := r.ErrCode(t); code != "RATE_LIMITED" {
				t.Errorf("error.code = %q", code)
			}
		}
	}
	// Лимит не мешает другому пользователю.
	v := register(t)
	r := anon().do(t, "POST", "/api/v1/auth/login", map[string]string{"email": v.email, "password": v.password}, "")
	expect(t, r, 200, "вход другого пользователя")
}
