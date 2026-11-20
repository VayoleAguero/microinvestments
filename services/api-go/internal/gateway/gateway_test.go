package gateway

import (
	"context"
	"crypto/ed25519"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"

	"microinvest/api/internal/auth"
	"microinvest/api/internal/config"
	"microinvest/api/internal/svcauth"
)

const (
	jwtSeed  = "gateway-test-jwt-seed-0123456789"
	issuer   = "microinvest-edu"
	audience = "microinvest-mobile"
)

var jwtKey = ed25519.NewKeyFromSeed([]byte(jwtSeed))

// fakeService — микросервис-заглушка: проверяет подпись своим ключом и возвращает то, что увидел.
type fakeService struct {
	srv   *httptest.Server
	key   []byte
	calls atomic.Int32
	ready atomic.Bool
}

type seen struct {
	Service, Method, URI, ClientIP, Body, Auth, Spoofed, Forwarded string
}

func newFake(t *testing.T, name string) *fakeService {
	f := &fakeService{key: []byte(name + "-service-key-0123456789abcdefghij")}
	f.ready.Store(true)
	f.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/readyz" {
			comps := map[string]string{"postgres": "up"}
			if name == config.ServiceProjection {
				comps["calculation"] = "up"
			}
			status, code := "ready", 200
			if !f.ready.Load() {
				status, code = "not_ready", 503
			}
			w.WriteHeader(code)
			_ = json.NewEncoder(w).Encode(map[string]any{"status": status, "components": comps})
			return
		}
		f.calls.Add(1)
		ip, body, err := svcauth.Verify(r, f.key, time.Now())
		if err != nil {
			http.Error(w, err.Error(), http.StatusForbidden)
			return
		}
		w.Header().Set("X-Request-ID", r.Header.Get("X-Request-ID"))
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(seen{
			Service: name, Method: r.Method, URI: r.URL.RequestURI(), ClientIP: ip, Body: string(body),
			Auth: r.Header.Get("Authorization"), Spoofed: r.Header.Get("X-Internal-Evil"),
			Forwarded: r.Header.Get("X-Forwarded-For"),
		})
	}))
	t.Cleanup(f.srv.Close)
	return f
}

type stand struct {
	gw    *httptest.Server
	fakes map[string]*fakeService
	token string
}

func newStand(t *testing.T, mutate ...func(*config.Config)) *stand {
	t.Helper()
	s := &stand{fakes: map[string]*fakeService{}}
	cfg := config.Config{
		Service: config.ServiceGateway, JWTPublicKey: jwtKey.Public().(ed25519.PublicKey), JWTIssuer: issuer,
		JWTAudience: audience, JWTTTL: 15 * time.Minute,
	}
	for _, name := range config.Microservices {
		f := newFake(t, name)
		s.fakes[name] = f
		cfg.Upstreams = append(cfg.Upstreams, config.Upstream{Name: name, URL: f.srv.URL, Key: f.key})
	}
	for _, m := range mutate {
		m(&cfg)
	}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	g, err := New(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	s.gw = httptest.NewServer(g)
	t.Cleanup(s.gw.Close)
	tok, err := auth.NewTokenIssuer(jwtKey, issuer, audience, 15*time.Minute).Issue(uuid.New())
	if err != nil {
		t.Fatal(err)
	}
	s.token = tok
	return s
}

func (s *stand) do(t *testing.T, method, path, body string, headers map[string]string) (*http.Response, []byte) {
	t.Helper()
	req, err := http.NewRequest(method, s.gw.URL+path, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	return resp, data
}

func (s *stand) totalCalls() int32 {
	var n int32
	for _, f := range s.fakes {
		n += f.calls.Load()
	}
	return n
}

func TestLookupRoutesToOwner(t *testing.T) {
	cases := map[string]string{
		"/api/v1/auth/register":               config.ServiceAuth,
		"/api/v1/me":                          config.ServiceAuth,
		"/api/v1/goals":                       config.ServicePortfolio,
		"/api/v1/goals/1":                     config.ServicePortfolio,
		"/api/v1/portfolios/1/transactions":   config.ServicePortfolio,
		"/api/v1/investment-ideas/purchase":   config.ServicePortfolio,
		"/api/v1/projections":                 config.ServiceProjection,
		"/api/v1/learning/modules/1/attempts": config.ServiceLearning,
		"/api/v1/achievements":                config.ServiceLearning,
	}
	for p, want := range cases {
		rt, ok := Lookup(p)
		if !ok || rt.Service != want {
			t.Errorf("%s → %v %q, ожидался %q", p, ok, rt.Service, want)
		}
	}
	for _, p := range []string{"/", "/api/v1", "/api/v1/meme", "/api/v1/projections/x", "/internal/v1/calculate"} {
		if rt, ok := Lookup(p); ok {
			t.Errorf("%s не должен маршрутизироваться, получено %q", p, rt.Service)
		}
	}
}

func TestForwardSignsAndPassesClientIP(t *testing.T) {
	s := newStand(t)
	resp, body := s.do(t, "POST", "/api/v1/goals?x=1", `{"title":"t"}`, map[string]string{
		"Authorization":   "Bearer " + s.token,
		"Content-Type":    "application/json",
		"X-Internal-Evil": "1",
		// Подделка адреса клиента для обхода лимитов — должна игнорироваться.
		"X-Forwarded-For":      "198.51.100.66",
		"X-Internal-Client-Ip": "198.51.100.66",
		"X-Internal-Signature": "forged",
	})
	if resp.StatusCode != 200 {
		t.Fatalf("status %d: %s", resp.StatusCode, body)
	}
	var got seen
	if err := json.Unmarshal(body, &got); err != nil {
		t.Fatal(err)
	}
	if got.Service != config.ServicePortfolio || got.Method != "POST" || got.URI != "/api/v1/goals?x=1" ||
		got.Body != `{"title":"t"}` || got.Auth != "Bearer "+s.token {
		t.Fatalf("запрос искажён: %+v", got)
	}
	if got.ClientIP != "127.0.0.1" {
		t.Errorf("client ip = %q, ожидался адрес соединения", got.ClientIP)
	}
	if got.Spoofed != "" || got.Forwarded != "" {
		t.Errorf("заголовки клиента X-Internal-*/X-Forwarded-For дошли до сервиса: %+v", got)
	}
	if ids := resp.Header.Values("X-Request-ID"); len(ids) != 1 {
		t.Errorf("X-Request-ID должен быть один, получено %v", ids)
	}
	if resp.Header.Get("Content-Security-Policy") == "" {
		t.Error("нет Content-Security-Policy")
	}
}

func TestPrivateRouteWithoutTokenStopsAtGateway(t *testing.T) {
	s := newStand(t)
	for _, p := range []string{"/api/v1/me", "/api/v1/goals", "/api/v1/projections", "/api/v1/learning/courses"} {
		resp, _ := s.do(t, "GET", p, "", map[string]string{"Authorization": "Bearer forged.token.value"})
		if resp.StatusCode != 401 {
			t.Errorf("%s → %d, ожидался 401", p, resp.StatusCode)
		}
	}
	// Публичные маршруты проходят без токена.
	if resp, _ := s.do(t, "POST", "/api/v1/auth/login", "{}", nil); resp.StatusCode != 200 {
		t.Errorf("login → %d", resp.StatusCode)
	}
	if n := s.totalCalls(); n != 1 {
		t.Errorf("до сервисов дошло %d запросов, ожидался 1 (login)", n)
	}
}

func TestBodyLimit(t *testing.T) {
	s := newStand(t)
	big := `{"title":"` + strings.Repeat("x", 70<<10) + `"}`
	resp, body := s.do(t, "POST", "/api/v1/auth/register", big, map[string]string{"Content-Type": "application/json"})
	if resp.StatusCode != 413 || !strings.Contains(string(body), "PAYLOAD_TOO_LARGE") {
		t.Fatalf("status %d: %s", resp.StatusCode, body)
	}
	if n := s.totalCalls(); n != 0 {
		t.Errorf("большое тело дошло до сервиса (%d)", n)
	}
}

func TestDirtyPathsAndMethodsRejected(t *testing.T) {
	s := newStand(t)
	h := map[string]string{"Authorization": "Bearer " + s.token}
	for _, p := range []string{
		"/api/v1//goals", "/api/v1/goals/../me", "/api/v1/./goals", "/api/v1/goals/%2e%2e/me",
		"/api/v1/goals%2F1", "/api/v1/unknown", "/internal/v1/calculate",
	} {
		resp, body := s.do(t, "GET", p, "", h)
		if resp.StatusCode != 404 || !strings.Contains(string(body), "NOT_FOUND") {
			t.Errorf("%s → %d %s", p, resp.StatusCode, body)
		}
	}
	if resp, _ := s.do(t, "TRACE", "/api/v1/goals", "", h); resp.StatusCode != 404 {
		t.Errorf("TRACE → %d", resp.StatusCode)
	}
	if n := s.totalCalls(); n != 0 {
		t.Errorf("до сервисов дошло %d запросов", n)
	}
}

func TestRateLimitPerIP(t *testing.T) {
	s := newStand(t, func(c *config.Config) { c.GatewayRatePerSec, c.GatewayBurst = 1, 3 })
	codes := []int{}
	for range 5 {
		resp, _ := s.do(t, "POST", "/api/v1/auth/login", "{}", nil)
		codes = append(codes, resp.StatusCode)
		if resp.StatusCode == 429 && resp.Header.Get("Retry-After") == "" {
			t.Error("429 без Retry-After")
		}
	}
	if codes[2] != 200 || codes[3] != 429 || codes[4] != 429 {
		t.Fatalf("коды %v: ожидалось 3×200, затем 429", codes)
	}
	// Пробы здоровья лимитом не ограничиваются.
	if resp, _ := s.do(t, "GET", "/healthz", "", nil); resp.StatusCode != 200 {
		t.Errorf("healthz → %d", resp.StatusCode)
	}
}

func TestUpstreamDownGives503OnlyForItsRoutes(t *testing.T) {
	s := newStand(t)
	s.fakes[config.ServiceProjection].srv.Close()
	h := map[string]string{"Authorization": "Bearer " + s.token}
	resp, body := s.do(t, "POST", "/api/v1/projections", "{}", h)
	if resp.StatusCode != 503 || !strings.Contains(string(body), "SERVICE_UNAVAILABLE") {
		t.Fatalf("projections → %d %s", resp.StatusCode, body)
	}
	if resp, _ := s.do(t, "GET", "/api/v1/goals", "", h); resp.StatusCode != 200 {
		t.Errorf("goals при упавшем projection → %d", resp.StatusCode)
	}
}

func TestReadyzAggregates(t *testing.T) {
	s := newStand(t)
	resp, body := s.do(t, "GET", "/readyz", "", nil)
	var rb readyBody
	_ = json.Unmarshal(body, &rb)
	if resp.StatusCode != 200 || rb.Components["postgres"] != "up" || rb.Components["calculation"] != "up" ||
		rb.Components["learning-service"] != "up" {
		t.Fatalf("readyz %d: %s", resp.StatusCode, body)
	}
	s.fakes[config.ServiceLearning].ready.Store(false)
	resp, body = s.do(t, "GET", "/readyz", "", nil)
	_ = json.Unmarshal(body, &rb)
	if resp.StatusCode != 503 || rb.Status != "not_ready" || rb.Components["learning-service"] != "down" {
		t.Fatalf("readyz при неготовом learning %d: %s", resp.StatusCode, body)
	}
}
