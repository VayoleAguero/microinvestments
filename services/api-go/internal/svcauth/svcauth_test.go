package svcauth

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"microinvest/api/internal/httpx"
)

var (
	key   = []byte("portfolio-service-key-0123456789abcdef")
	other = []byte("learning-service-key-0123456789abcdefgh")
	t0    = time.Unix(1_800_000_000, 0)
)

func signed(method, target, body string, k []byte, at time.Time) *http.Request {
	r := httptest.NewRequest(method, target, strings.NewReader(body))
	r.Header.Set("Authorization", "Bearer abc")
	r.Header.Set("X-Request-ID", "6f1c1a52-6a43-4c38-9d2c-1f9f3b9a0e11")
	r.Header.Set("Idempotency-Key", "0b0d6a1e-0f0e-4c1d-9a55-6f8f0c0d9e10")
	Sign(r, k, "203.0.113.7", BodyHash([]byte(body)), at)
	return r
}

func serve(r *http.Request) (*httptest.ResponseRecorder, string, string) {
	var gotIP, gotBody string
	h := Middleware(key, func() time.Time { return t0 })(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotIP = httpx.ClientIP(r.Context())
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
		w.WriteHeader(http.StatusNoContent)
	}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	return rec, gotIP, gotBody
}

func TestSignedRequestAccepted(t *testing.T) {
	rec, ip, body := serve(signed("POST", "/api/v1/goals?x=1", `{"a":1}`, key, t0))
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	if ip != "203.0.113.7" || body != `{"a":1}` {
		t.Fatalf("ip=%q body=%q", ip, body)
	}
}

func TestRejected(t *testing.T) {
	cases := map[string]func() *http.Request{
		"без подписи (прямой вызов в обход шлюза)": func() *http.Request {
			return httptest.NewRequest("GET", "/api/v1/goals", nil)
		},
		"ключ другого сервиса": func() *http.Request { return signed("GET", "/api/v1/goals", "", other, t0) },
		"подпись устарела":     func() *http.Request { return signed("GET", "/api/v1/goals", "", key, t0.Add(-MaxSkew-time.Second)) },
		"подпись из будущего":  func() *http.Request { return signed("GET", "/api/v1/goals", "", key, t0.Add(MaxSkew+time.Second)) },
		"подменён путь": func() *http.Request {
			r := signed("GET", "/api/v1/goals", "", key, t0)
			r.URL.Path = "/api/v1/portfolios"
			return r
		},
		"подменён метод": func() *http.Request {
			r := signed("GET", "/api/v1/goals", "", key, t0)
			r.Method = "PATCH"
			return r
		},
		"подменён IP клиента (обход лимитера)": func() *http.Request {
			r := signed("POST", "/api/v1/auth/login", "", key, t0)
			r.Header.Set(HeaderClientIP, "198.51.100.1")
			return r
		},
		"подменён токен": func() *http.Request {
			r := signed("GET", "/api/v1/me", "", key, t0)
			r.Header.Set("Authorization", "Bearer other")
			return r
		},
		"подменён ключ идемпотентности": func() *http.Request {
			r := signed("POST", "/api/v1/portfolios/x/transactions", "{}", key, t0)
			r.Header.Set("Idempotency-Key", "11111111-1111-4111-8111-111111111111")
			return r
		},
		"подменено тело": func() *http.Request {
			r := signed("POST", "/api/v1/goals", `{"a":1}`, key, t0)
			r.Body = io.NopCloser(strings.NewReader(`{"a":2}`))
			return r
		},
		"некорректный IP": func() *http.Request {
			r := httptest.NewRequest("GET", "/api/v1/goals", nil)
			Sign(r, key, "not-an-ip", BodyHash(nil), t0)
			return r
		},
	}
	for name, mk := range cases {
		t.Run(name, func(t *testing.T) {
			rec, _, _ := serve(mk())
			if rec.Code != http.StatusForbidden {
				t.Fatalf("ожидался 403, получен %d", rec.Code)
			}
			if !strings.Contains(rec.Body.String(), `"FORBIDDEN"`) {
				t.Fatalf("тело: %s", rec.Body)
			}
		})
	}
}
