//go:build integration

package server_test

import (
	"net/http"
	"strings"
	"testing"

	"microinvest/api/internal/config"
	"microinvest/api/internal/testutil"
)

const (
	registerPath = "/api/v1/auth/register"
	loginPath    = "/api/v1/auth/login"
	mePath       = "/api/v1/me"
)

func creds(email, pw string) map[string]string {
	return map[string]string{"email": email, "password": pw}
}

func errorOf(t *testing.T, r testutil.Response) map[string]any {
	t.Helper()
	e, ok := r.JSON(t)["error"].(map[string]any)
	if !ok {
		t.Fatalf("no error object: %s", r.Body)
	}
	return e
}

func TestRegisterCreatesUserWithArgonHashAndOnePortfolio(t *testing.T) {
	s := testutil.NewTestServer(t)
	email := testutil.UniqueEmail()
	resp := s.Do(t, http.MethodPost, registerPath, "", creds("  "+strings.ToUpper(email)+" ", testutil.TestPassword))
	if resp.Status != http.StatusCreated {
		t.Fatalf("status %d: %s", resp.Status, resp.Body)
	}
	body := resp.JSON(t)
	user, _ := body["user"].(map[string]any)
	if user["email"] != email || body["token_type"] != "Bearer" || body["expires_in"] != float64(900) || body["access_token"] == "" {
		t.Fatalf("unexpected body: %s", resp.Body)
	}
	if len(body) != 4 || len(user) != 2 {
		t.Fatalf("extra fields in response: %s", resp.Body)
	}

	var hash string
	var portfolios int
	err := s.DB.QueryRow(`SELECT u.password_hash, (SELECT count(*) FROM portfolios p WHERE p.user_id = u.id)
		FROM users u WHERE u.email = $1`, email).Scan(&hash, &portfolios)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(hash, "$argon2id$") || strings.Contains(hash, testutil.TestPassword) {
		t.Fatalf("bad stored hash: %s", hash)
	}
	if portfolios != 1 {
		t.Fatalf("portfolios = %d, want 1", portfolios)
	}
}

func TestRegisterDuplicateEmailCaseInsensitive(t *testing.T) {
	s := testutil.NewTestServer(t)
	email, _ := testutil.MustRegister(t, s)
	resp := s.Do(t, http.MethodPost, registerPath, "", creds(strings.ToUpper(email), testutil.TestPassword))
	if resp.Status != http.StatusConflict || errorOf(t, resp)["code"] != "CONFLICT" {
		t.Fatalf("status %d: %s", resp.Status, resp.Body)
	}
}

func TestRegisterValidation(t *testing.T) {
	s := testutil.NewTestServer(t)
	cases := map[string]struct {
		body   any
		status int
		field  string
	}{
		"bad email":      {creds("not-an-email", testutil.TestPassword), 422, "email"},
		"short password": {creds(testutil.UniqueEmail(), "123456789"), 422, "password"},
		"spaces":         {creds(testutil.UniqueEmail(), "            "), 422, "password"},
		"missing pw":     {map[string]string{"email": testutil.UniqueEmail()}, 422, "password"},
		"extra field":    {map[string]string{"email": testutil.UniqueEmail(), "password": testutil.TestPassword, "user_id": "x"}, 422, "user_id"},
		"syntax":         {`{"email":`, 400, ""},
		"too large":      {`{"email":"` + strings.Repeat("a", 65<<10) + `"}`, 413, ""},
	}
	for name, c := range cases {
		resp := s.Do(t, http.MethodPost, registerPath, "", c.body)
		if resp.Status != c.status {
			t.Errorf("%s: status %d, want %d: %s", name, resp.Status, c.status, resp.Body)
			continue
		}
		e := errorOf(t, resp)
		if e["request_id"] == "" || e["request_id"] != resp.Header.Get("X-Request-ID") {
			t.Errorf("%s: request_id mismatch: %v vs %s", name, e["request_id"], resp.Header.Get("X-Request-ID"))
		}
		if c.field != "" {
			if d, _ := e["details"].(map[string]any); d["field"] != c.field {
				t.Errorf("%s: details %v, want field %s", name, e["details"], c.field)
			}
		}
	}

	req, _ := http.NewRequest(http.MethodPost, s.URL+registerPath, strings.NewReader(`{}`))
	req.Header.Set("Content-Type", "text/plain")
	r, err := s.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	r.Body.Close()
	if r.StatusCode != 422 {
		t.Fatalf("text/plain: status %d", r.StatusCode)
	}
}

func TestLoginSameErrorForWrongPasswordAndUnknownEmail(t *testing.T) {
	s := testutil.NewTestServer(t)
	email, _ := testutil.MustRegister(t, s)

	ok := s.Do(t, http.MethodPost, loginPath, "", creds(strings.ToUpper(email), testutil.TestPassword))
	if ok.Status != http.StatusOK || ok.JSON(t)["access_token"] == "" {
		t.Fatalf("login: %d %s", ok.Status, ok.Body)
	}

	wrong := s.Do(t, http.MethodPost, loginPath, "", creds(email, "Wrong_password_1"))
	unknown := s.Do(t, http.MethodPost, loginPath, "", creds(testutil.UniqueEmail(), "Wrong_password_1"))
	if wrong.Status != 401 || unknown.Status != 401 {
		t.Fatalf("statuses %d / %d", wrong.Status, unknown.Status)
	}
	we, ue := errorOf(t, wrong), errorOf(t, unknown)
	delete(we, "request_id")
	delete(ue, "request_id")
	if we["code"] != "UNAUTHENTICATED" || we["message"] != ue["message"] || we["code"] != ue["code"] || len(we) != len(ue) {
		t.Fatalf("responses differ: %v vs %v", we, ue)
	}
}

func TestMe(t *testing.T) {
	s := testutil.NewTestServer(t)
	email, token := testutil.MustRegister(t, s)

	for name, tok := range map[string]string{"no token": "", "garbage": "garbage.token.value"} {
		resp := s.Do(t, http.MethodGet, mePath, tok, nil)
		if resp.Status != 401 || resp.Header.Get("WWW-Authenticate") == "" {
			t.Fatalf("%s: %d %v", name, resp.Status, resp.Header)
		}
	}

	resp := s.Do(t, http.MethodGet, mePath, token, nil)
	if resp.Status != 200 {
		t.Fatalf("me: %d %s", resp.Status, resp.Body)
	}
	body := resp.JSON(t)
	if body["email"] != email || body["id"] == "" || body["created_at"] == "" || body["time_zone"] != "Europe/Moscow" || len(body) != 4 {
		t.Fatalf("unexpected /me: %s", resp.Body)
	}
	if strings.Contains(string(resp.Body), "password") || strings.Contains(string(resp.Body), "argon2") {
		t.Fatalf("/me leaks secrets: %s", resp.Body)
	}
}

func TestLoginRateLimited(t *testing.T) {
	s := testutil.NewTestServer(t, func(c *config.Config) { c.AuthRatePerMin = 5 })
	// Регистрация считается в отдельном счётчике и не уменьшает лимит попыток входа.
	email, _ := testutil.MustRegister(t, s)
	for i := 1; i <= 5; i++ {
		if r := s.Do(t, http.MethodPost, loginPath, "", creds(email, "Wrong_password_1")); r.Status != 401 {
			t.Fatalf("attempt %d: %d", i, r.Status)
		}
	}
	r := s.Do(t, http.MethodPost, loginPath, "", creds(email, "Wrong_password_1"))
	if r.Status != http.StatusTooManyRequests || r.Header.Get("Retry-After") == "" {
		t.Fatalf("6th attempt: %d %v %s", r.Status, r.Header, r.Body)
	}
	if errorOf(t, r)["code"] != "RATE_LIMITED" {
		t.Fatalf("body: %s", r.Body)
	}
}

func TestReadyz(t *testing.T) {
	s := testutil.NewTestServer(t)
	r := s.Do(t, http.MethodGet, "/readyz", "", nil)
	if r.Status != 200 || !strings.Contains(string(r.Body), `"postgres":"up"`) {
		t.Fatalf("readyz: %d %s", r.Status, r.Body)
	}
}
