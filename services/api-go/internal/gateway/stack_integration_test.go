//go:build integration

package gateway_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/google/uuid"

	"microinvest/api/internal/config"
	"microinvest/api/internal/gateway"
	"microinvest/api/internal/server"
	"microinvest/api/internal/testutil"
)

// stack — шлюз и 4 микросервиса в одном тестовом процессе, каждый со своим ключом подписи,
// на одноразовой БД. Проверяет, что разбиение (E9) не меняет поведение публичного API.
type stack struct {
	gw       *httptest.Server
	services map[string]*httptest.Server
}

func newStack(t *testing.T) *stack {
	t.Helper()
	db := testutil.TestDB(t)
	base := testutil.Config(os.Getenv(testutil.EnvTestDatabaseURL))
	if u := os.Getenv(testutil.EnvTestCalculationURL); u != "" {
		base.CalculationURL = u
	}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	st := &stack{services: map[string]*httptest.Server{}}
	gwCfg := base
	gwCfg.Service = config.ServiceGateway
	gwCfg.GatewayRatePerSec, gwCfg.GatewayBurst = 1000, 2000
	for i, name := range config.Microservices {
		cfg := base
		cfg.Service = name
		cfg.InternalKey = []byte(strings.Repeat(string(rune('a'+i)), 40))
		deps, err := server.Build(ctx, cfg, db)
		if err != nil {
			t.Fatal(err)
		}
		srv := httptest.NewServer(server.NewHandler(deps))
		t.Cleanup(srv.Close)
		st.services[name] = srv
		gwCfg.Upstreams = append(gwCfg.Upstreams, config.Upstream{Name: name, URL: srv.URL, Key: cfg.InternalKey})
	}
	g, err := gateway.New(ctx, gwCfg)
	if err != nil {
		t.Fatal(err)
	}
	st.gw = httptest.NewServer(g)
	t.Cleanup(st.gw.Close)
	return st
}

type result struct {
	status int
	body   map[string]any
	raw    []byte
}

func call(t *testing.T, base, method, path, token string, body any, key string) result {
	t.Helper()
	var rd io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, base+path, rd)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if key != "" {
		req.Header.Set("Idempotency-Key", key)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	r := result{status: resp.StatusCode, raw: raw}
	_ = json.Unmarshal(raw, &r.body)
	return r
}

func must(t *testing.T, r result, status int, what string) result {
	t.Helper()
	if r.status != status {
		t.Fatalf("%s: ожидался %d, получен %d: %s", what, status, r.status, r.raw)
	}
	return r
}

func TestMicroservicesUserFlowThroughGateway(t *testing.T) {
	st := newStack(t)
	gw := st.gw.URL
	email := "e9-" + uuid.NewString()[:8] + "@example.org"
	reg := must(t, call(t, gw, "POST", "/api/v1/auth/register", "",
		map[string]string{"email": email, "password": "E9_Pass_123456"}, ""), 201, "register (auth-service)")
	token := reg.body["access_token"].(string)

	me := must(t, call(t, gw, "GET", "/api/v1/me", token, nil, ""), 200, "me (auth-service)")
	if me.body["email"] != email {
		t.Fatalf("me: %s", me.raw)
	}
	pf := must(t, call(t, gw, "GET", "/api/v1/portfolios", token, nil, ""), 200, "portfolios (portfolio-service)")
	portfolio := pf.body["items"].([]any)[0].(map[string]any)["id"].(string)
	goal := must(t, call(t, gw, "POST", "/api/v1/goals", token, map[string]any{
		"title": "E9", "target_amount": "120000.00", "contribution_amount": "1500.00", "period_months": 12,
	}, ""), 201, "goal")

	key := uuid.NewString()
	tx := map[string]string{"amount": "1500.00", "operation_type": "CONTRIBUTION"}
	first := must(t, call(t, gw, "POST", "/api/v1/portfolios/"+portfolio+"/transactions", token, tx, key), 201, "взнос")
	again := must(t, call(t, gw, "POST", "/api/v1/portfolios/"+portfolio+"/transactions", token, tx, key), 200, "повтор взноса")
	if first.body["transaction"].(map[string]any)["id"] != again.body["transaction"].(map[string]any)["id"] {
		t.Fatal("идемпотентность через шлюз нарушена")
	}
	must(t, call(t, gw, "GET", "/api/v1/investment-ideas?goal_id="+goal.body["id"].(string), token, nil, ""), 200, "ideas")

	proj := call(t, gw, "POST", "/api/v1/projections", token, map[string]any{
		"initial_amount": "1500.00", "periodic_contribution": "1500.00", "months": 12, "annual_rate_percent": "6.0000",
		"goal_id": goal.body["id"],
	}, "")
	if os.Getenv(testutil.EnvTestCalculationURL) != "" {
		must(t, proj, 200, "прогноз (projection-service → Rust)")
	} else {
		must(t, proj, 503, "прогноз без Rust")
	}
	courses := must(t, call(t, gw, "GET", "/api/v1/learning/courses", token, nil, ""), 200, "courses (learning-service)")
	if n := len(courses.body["items"].([]any)); n != 3 {
		t.Fatalf("курсов %d", n)
	}
	must(t, call(t, gw, "GET", "/api/v1/achievements", token, nil, ""), 200, "achievements")

	// Чужой пользователь по-прежнему получает 404 на чужие ресурсы.
	other := must(t, call(t, gw, "POST", "/api/v1/auth/register", "",
		map[string]string{"email": "e9b-" + uuid.NewString()[:8] + "@example.org", "password": "E9_Pass_654321"}, ""), 201, "register B")
	must(t, call(t, gw, "GET", "/api/v1/goals/"+goal.body["id"].(string), other.body["access_token"].(string), nil, ""), 404, "чужая цель")

	// Готовность не зависит от Rust (§2): 200 и при недоступном расчётном сервисе.
	ready := must(t, call(t, gw, "GET", "/readyz", "", nil, ""), 200, "readyz")
	if ready.body["components"].(map[string]any)["postgres"] != "up" {
		t.Fatalf("readyz: %s", ready.raw)
	}
}

// Прямой вызов микросервиса с валидным JWT, но без подписи шлюза → 403; данные не меняются.
func TestMicroserviceRejectsCallsBypassingGateway(t *testing.T) {
	st := newStack(t)
	reg := must(t, call(t, st.gw.URL, "POST", "/api/v1/auth/register", "",
		map[string]string{"email": "e9c-" + uuid.NewString()[:8] + "@example.org", "password": "E9_Pass_000000"}, ""), 201, "register")
	token := reg.body["access_token"].(string)
	for name, path := range map[string]string{
		config.ServiceAuth:       "/api/v1/me",
		config.ServicePortfolio:  "/api/v1/goals",
		config.ServiceProjection: "/api/v1/projections",
		config.ServiceLearning:   "/api/v1/learning/courses",
	} {
		method := "GET"
		var body any
		if name == config.ServiceProjection {
			method, body = "POST", map[string]any{}
		}
		r := call(t, st.services[name].URL, method, path, token, body, "")
		if r.status != 403 {
			t.Errorf("%s %s напрямую: %d %s", name, path, r.status, r.raw)
		}
	}
	// Регистрация в обход шлюза (и его лимита) тоже невозможна.
	r := call(t, st.services[config.ServiceAuth].URL, "POST", "/api/v1/auth/register", "",
		map[string]string{"email": "bypass@example.org", "password": "E9_Pass_111111"}, "")
	if r.status != 403 {
		t.Errorf("register напрямую: %d", r.status)
	}
	// Пробы здоровья доступны без подписи (healthcheck контейнера, /readyz шлюза).
	must(t, call(t, st.services[config.ServiceLearning].URL, "GET", "/healthz", "", nil, ""), 200, "healthz")
}
