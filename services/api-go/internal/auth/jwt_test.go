package auth

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"microinvest/api/internal/httpx"
)

var (
	testKey  = ed25519.NewKeyFromSeed([]byte(strings.Repeat("k", ed25519.SeedSize)))
	otherKey = ed25519.NewKeyFromSeed([]byte(strings.Repeat("x", ed25519.SeedSize)))
	testUser = uuid.MustParse("5b8f0c1e-2d3a-4b5c-8d9e-0f1a2b3c4d5e")
)

func newTestIssuer() *TokenIssuer {
	return NewTokenIssuer(testKey, "microinvest-edu", "microinvest-mobile", 15*time.Minute)
}

func sign(t *testing.T, method jwt.SigningMethod, key any, claims jwt.Claims) string {
	t.Helper()
	s, err := jwt.NewWithClaims(method, claims).SignedString(key)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func baseClaims(now time.Time) jwt.RegisteredClaims {
	return jwt.RegisteredClaims{
		Subject:   testUser.String(),
		Issuer:    "microinvest-edu",
		Audience:  jwt.ClaimStrings{"microinvest-mobile"},
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(15 * time.Minute)),
		ID:        uuid.NewString(),
	}
}

func TestIssueAndParse(t *testing.T) {
	iss := newTestIssuer()
	tok, err := iss.Issue(testUser)
	if err != nil {
		t.Fatal(err)
	}
	got, err := iss.Parse(tok)
	if err != nil || got != testUser {
		t.Fatalf("parse: %v %v", got, err)
	}
	// claims: sub, iat, exp, iss, aud, jti
	payload, _ := base64.RawURLEncoding.DecodeString(strings.Split(tok, ".")[1])
	var m map[string]any
	_ = json.Unmarshal(payload, &m)
	for _, k := range []string{"sub", "iat", "exp", "iss", "aud", "jti"} {
		if _, ok := m[k]; !ok {
			t.Fatalf("claim %s missing: %s", k, payload)
		}
	}
}

func TestParseRejects(t *testing.T) {
	now := time.Now()
	iss := newTestIssuer()
	b64 := base64.RawURLEncoding.EncodeToString
	claimsJSON, _ := json.Marshal(baseClaims(now))

	mutate := func(f func(*jwt.RegisteredClaims)) jwt.RegisteredClaims {
		c := baseClaims(now)
		f(&c)
		return c
	}
	cases := map[string]string{
		"expired": sign(t, jwt.SigningMethodEdDSA, testKey, mutate(func(c *jwt.RegisteredClaims) {
			c.IssuedAt = jwt.NewNumericDate(now.Add(-time.Hour))
			c.ExpiresAt = jwt.NewNumericDate(now.Add(-time.Minute))
		})),
		"no exp":        sign(t, jwt.SigningMethodEdDSA, testKey, mutate(func(c *jwt.RegisteredClaims) { c.ExpiresAt = nil })),
		"iat in future": sign(t, jwt.SigningMethodEdDSA, testKey, mutate(func(c *jwt.RegisteredClaims) { c.IssuedAt = jwt.NewNumericDate(now.Add(time.Hour)) })),
		"other key":     sign(t, jwt.SigningMethodEdDSA, otherKey, baseClaims(now)),
		// Подмена алгоритма: HS256, где «секретом» служит открытый ключ (известен всем сервисам).
		"HS256 with public key": sign(t, jwt.SigningMethodHS256, []byte(testKey.Public().(ed25519.PublicKey)), baseClaims(now)),
		"HS512":                 sign(t, jwt.SigningMethodHS512, []byte(strings.Repeat("k", 32)), baseClaims(now)),
		"alg none":              b64([]byte(`{"alg":"none","typ":"JWT"}`)) + "." + b64(claimsJSON) + ".",
		"alg none lib":          sign(t, jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType, baseClaims(now)),
		"other audience":        sign(t, jwt.SigningMethodEdDSA, testKey, mutate(func(c *jwt.RegisteredClaims) { c.Audience = jwt.ClaimStrings{"someone-else"} })),
		"other issuer":          sign(t, jwt.SigningMethodEdDSA, testKey, mutate(func(c *jwt.RegisteredClaims) { c.Issuer = "evil" })),
		"sub not uuid":          sign(t, jwt.SigningMethodEdDSA, testKey, mutate(func(c *jwt.RegisteredClaims) { c.Subject = "admin" })),
		"sub nil uuid":          sign(t, jwt.SigningMethodEdDSA, testKey, mutate(func(c *jwt.RegisteredClaims) { c.Subject = uuid.Nil.String() })),
		"no jti":                sign(t, jwt.SigningMethodEdDSA, testKey, mutate(func(c *jwt.RegisteredClaims) { c.ID = "" })),
		"garbage":               "not.a.jwt",
		"empty":                 "",
		"tampered sub":          tamperSub(t, iss),
	}
	for name, tok := range cases {
		if _, err := iss.Parse(tok); err == nil {
			t.Errorf("%s: token accepted", name)
		}
	}
}

// tamperSub подменяет sub в валидном токене без пересчёта подписи.
func tamperSub(t *testing.T, iss *TokenIssuer) string {
	tok, _ := iss.Issue(testUser)
	parts := strings.Split(tok, ".")
	payload, _ := base64.RawURLEncoding.DecodeString(parts[1])
	payload = []byte(strings.Replace(string(payload), testUser.String(), uuid.NewString(), 1))
	parts[1] = base64.RawURLEncoding.EncodeToString(payload)
	return strings.Join(parts, ".")
}

func TestLeeway(t *testing.T) {
	now := time.Now()
	c := baseClaims(now)
	c.ExpiresAt = jwt.NewNumericDate(now.Add(-10 * time.Second)) // в пределах 30 с
	if _, err := newTestIssuer().Parse(sign(t, jwt.SigningMethodEdDSA, testKey, c)); err != nil {
		t.Fatalf("token within leeway rejected: %v", err)
	}
}

func TestRequireAuth(t *testing.T) {
	iss := newTestIssuer()
	valid, _ := iss.Issue(testUser)
	var called bool
	var seen uuid.UUID
	h := httpx.RequestIDMiddleware(RequireAuth(iss)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		seen, _ = httpx.UserID(r.Context())
	})))

	for name, header := range map[string]string{
		"missing":     "",
		"no scheme":   valid,
		"basic":       "Basic " + valid,
		"empty token": "Bearer ",
		"garbage":     "Bearer garbage",
	} {
		called = false
		rec := httptest.NewRecorder()
		r := httptest.NewRequest(http.MethodGet, "/api/v1/me", nil)
		if header != "" {
			r.Header.Set("Authorization", header)
		}
		h.ServeHTTP(rec, r)
		if rec.Code != http.StatusUnauthorized || called {
			t.Fatalf("%s: status %d called=%v", name, rec.Code, called)
		}
		if !strings.HasPrefix(rec.Header().Get("WWW-Authenticate"), "Bearer") || !strings.Contains(rec.Body.String(), `"UNAUTHENTICATED"`) {
			t.Fatalf("%s: bad 401: %v %s", name, rec.Header(), rec.Body.String())
		}
	}

	rec := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/api/v1/me", nil)
	r.Header.Set("Authorization", "Bearer "+valid)
	h.ServeHTTP(rec, r)
	if !called || seen != testUser {
		t.Fatalf("valid token: called=%v user=%v", called, seen)
	}
}

// Шлюз и сервисы, кроме auth, получают только открытый ключ: проверять могут, выпускать — нет.
func TestVerifierCannotIssue(t *testing.T) {
	v := NewTokenVerifier(testKey.Public().(ed25519.PublicKey), "microinvest-edu", "microinvest-mobile", 15*time.Minute)
	if _, err := v.Issue(testUser); err != ErrCannotIssue {
		t.Fatalf("verifier issued a token: %v", err)
	}
	tok, _ := newTestIssuer().Issue(testUser)
	if got, err := v.Parse(tok); err != nil || got != testUser {
		t.Fatalf("verifier rejected a valid token: %v %v", got, err)
	}
	if _, err := NewTokenVerifier(nil, "microinvest-edu", "microinvest-mobile", time.Minute).Parse(tok); err == nil {
		t.Fatal("verifier without key accepted a token")
	}
}
