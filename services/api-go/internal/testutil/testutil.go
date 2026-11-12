// Package testutil — помощники integration-тестов: одноразовая БД, тестовый сервер, регистрация.
// Импортируется только из *_test.go.
package testutil

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"microinvest/api/internal/config"
	"microinvest/api/internal/repository"
	"microinvest/api/internal/server"
)

// EnvTestDatabaseURL — DSN одноразовой БД с применёнными миграциями (compose.test.yaml).
const EnvTestDatabaseURL = "TEST_DATABASE_URL"

// EnvTestCalculationURL — адрес живого Rust Calculation Service (compose.test.yaml, 127.0.0.1:18081).
const EnvTestCalculationURL = "TEST_CALCULATION_URL"

// CalculationURL возвращает адрес живого Rust или пропускает тест с явным сообщением.
func CalculationURL(t testing.TB) string {
	t.Helper()
	u := os.Getenv(EnvTestCalculationURL)
	if u == "" {
		t.Skipf("НЕ ЗАПУСКАЛОСЬ: %s не задан (поднимите calculation-rust из compose.test.yaml)", EnvTestCalculationURL)
	}
	return u
}

// TestDB открывает одноразовую БД или пропускает тест с явным сообщением.
func TestDB(t testing.TB) *sql.DB {
	t.Helper()
	dsn := os.Getenv(EnvTestDatabaseURL)
	if dsn == "" {
		t.Skipf("НЕ ЗАПУСКАЛОСЬ: %s не задан (поднимите compose.test.yaml, см. README)", EnvTestDatabaseURL)
	}
	if !strings.Contains(dsn, "_test") {
		t.Fatalf("%s должен указывать на тестовую БД (*_test)", EnvTestDatabaseURL)
	}
	db, err := repository.Open(context.Background(), dsn)
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

// Config — конфигурация для тестового сервера (сниженные параметры Argon2id).
func Config(dsn string) config.Config {
	return config.Config{
		AppEnv:         "test",
		Addr:           "127.0.0.1:0",
		DatabaseURL:    dsn,
		JWTSecret:      []byte("integration-test-secret-0123456789abcdef"),
		JWTIssuer:      "microinvest-edu",
		JWTAudience:    "microinvest-mobile",
		JWTTTL:         15 * time.Minute,
		CalculationURL: "http://127.0.0.1:1",
		PassPercent:    60,
		AuthRatePerMin: 1000,
		Argon2:         config.Argon2Params{MemoryKiB: 1024, Time: 1, Threads: 1},
		LogLevel:       "error",
	}
}

// Server — запущенный тестовый API.
type Server struct {
	*httptest.Server
	DB  *sql.DB
	Cfg config.Config
}

// NewTestServer поднимает API на одноразовой БД. mutate может изменить конфиг (например, лимит).
func NewTestServer(t testing.TB, mutate ...func(*config.Config)) *Server {
	t.Helper()
	db := TestDB(t)
	cfg := Config(os.Getenv(EnvTestDatabaseURL))
	for _, m := range mutate {
		m(&cfg)
	}
	ctx, cancel := context.WithCancel(context.Background())
	deps, err := server.Build(ctx, cfg, db)
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	srv := httptest.NewServer(server.NewHandler(deps))
	t.Cleanup(func() { srv.Close(); cancel() })
	return &Server{Server: srv, DB: db, Cfg: cfg}
}

// Response — ответ API с разобранным телом.
type Response struct {
	Status int
	Header http.Header
	Body   []byte
}

// JSON разбирает тело в map.
func (r Response) JSON(t testing.TB) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(r.Body, &m); err != nil {
		t.Fatalf("response is not JSON (%d): %s", r.Status, r.Body)
	}
	return m
}

// Do выполняет запрос. body: nil, string (как есть) или значение для json.Marshal.
func (s *Server) Do(t testing.TB, method, path, token string, body any) Response {
	t.Helper()
	resp := s.DoWithHeaders(t, method, path, token, nil, body)
	if t.Failed() && resp.Status == 0 {
		t.FailNow()
	}
	return resp
}

// DoWithHeaders — как Do, с дополнительными заголовками (например, Idempotency-Key).
// Можно вызывать из нескольких горутин: ошибки транспорта сообщаются через t.Error,
// а результат — нулевой Response (Status == 0).
func (s *Server) DoWithHeaders(t testing.TB, method, path, token string, headers map[string]string, body any) Response {
	t.Helper()
	var rd io.Reader
	switch b := body.(type) {
	case nil:
	case string:
		rd = strings.NewReader(b)
	case []byte:
		rd = bytes.NewReader(b)
	default:
		buf, err := json.Marshal(b)
		if err != nil {
			t.Error(err)
			return Response{}
		}
		rd = bytes.NewReader(buf)
	}
	req, err := http.NewRequest(method, s.URL+path, rd)
	if err != nil {
		t.Error(err)
		return Response{}
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := s.Client().Do(req)
	if err != nil {
		t.Error(err)
		return Response{}
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	return Response{Status: resp.StatusCode, Header: resp.Header, Body: data}
}

// ErrorCode возвращает error.code и error.details.field ответа об ошибке.
func (r Response) ErrorCode(t testing.TB) (code, field string) {
	t.Helper()
	e, ok := r.JSON(t)["error"].(map[string]any)
	if !ok {
		t.Fatalf("no error object (%d): %s", r.Status, r.Body)
	}
	code, _ = e["code"].(string)
	if d, ok := e["details"].(map[string]any); ok {
		field, _ = d["field"].(string)
	}
	return code, field
}

// forbiddenKeys — имена полей, появление которых в любом ответе API считается утечкой
// ключа ответов или секрета (мастер-план §12).
var forbiddenKeys = map[string]bool{
	"is_correct": true, "correct": true, "correct_option_id": true, "answer": true,
	"answer_key": true, "password_hash": true,
}

// AssertNoForbiddenKeys рекурсивно обходит JSON-ответ и падает, если встречает запрещённый ключ.
func AssertNoForbiddenKeys(t testing.TB, body []byte) {
	t.Helper()
	assertNoForbiddenKeys(t, body, "")
}

// AssertNoForbiddenKeysOutside — то же, но поддерево верхнего уровня allowed не проверяется.
// Нужен для ответа попытки: в results разбор уже отправленных ответов (правильный вариант и
// пояснение) — это контракт (E1), а во всём остальном ответе утечек быть не должно.
func AssertNoForbiddenKeysOutside(t testing.TB, body []byte, allowed string) {
	t.Helper()
	assertNoForbiddenKeys(t, body, "$."+allowed)
}

func assertNoForbiddenKeys(t testing.TB, body []byte, skip string) {
	t.Helper()
	var v any
	if err := json.Unmarshal(body, &v); err != nil {
		t.Fatalf("response is not JSON: %s", body)
	}
	var walk func(path string, v any)
	walk = func(path string, v any) {
		if skip != "" && path == skip {
			return
		}
		switch x := v.(type) {
		case map[string]any:
			for k, child := range x {
				if forbiddenKeys[strings.ToLower(k)] {
					t.Errorf("forbidden key %q at %s", k, path)
				}
				walk(path+"."+k, child)
			}
		case []any:
			for i, child := range x {
				walk(path+"["+strconv.Itoa(i)+"]", child)
			}
		}
	}
	walk("$", v)
}

// UniqueEmail — email, не пересекающийся с другими тестами.
func UniqueEmail() string { return "it-" + uuid.NewString()[:13] + "@example.org" }

// TestPassword — пароль, удовлетворяющий политике.
const TestPassword = "Correct_Horse_42"

// MustRegister регистрирует нового пользователя и возвращает его email и access token.
func MustRegister(t testing.TB, s *Server) (email, token string) {
	t.Helper()
	email = UniqueEmail()
	resp := s.Do(t, http.MethodPost, "/api/v1/auth/register", "", map[string]string{"email": email, "password": TestPassword})
	if resp.Status != http.StatusCreated {
		t.Fatalf("register: %d %s", resp.Status, resp.Body)
	}
	tok, _ := resp.JSON(t)["access_token"].(string)
	if tok == "" {
		t.Fatalf("register: no token: %s", resp.Body)
	}
	return email, tok
}

// Clock — управляемые часы для integration-тестов серии дней (config.Now).
type Clock struct {
	mu sync.Mutex
	t  time.Time
}

// NewClock — часы, показывающие t.
func NewClock(t time.Time) *Clock { return &Clock{t: t} }

// Now — текущее время часов.
func (c *Clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

// Set переводит часы на t.
func (c *Clock) Set(t time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = t
}

// Advance сдвигает часы на d.
func (c *Clock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = c.t.Add(d)
}

// WithClock — mutate для NewTestServer: сервис берёт время из c.
func WithClock(c *Clock) func(*config.Config) {
	return func(cfg *config.Config) { cfg.Now = c.Now }
}
