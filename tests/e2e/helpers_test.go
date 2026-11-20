//go:build e2e

// Пакет e2e — чёрный ящик по HTTP против одноразового стенда compose.test.yaml.
//
//	make test-e2e
//	# или: E2E_BASE_URL=http://127.0.0.1:18080 go test -tags=e2e -count=1 -v ./...
//
// Тесты, управляющие контейнерами (stop/pause/restart), используют docker compose
// с проектом COMPOSE_PROJECT (только microinvest-test — иначе тест падает).
// Без Docker: E2E_STAND=local (make test-e2e-local) — те же действия через scripts/local.sh.
package e2e

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"
)

var (
	baseURL = env("E2E_BASE_URL", "http://127.0.0.1:18080")
	project = env("COMPOSE_PROJECT", "microinvest-test")
	// docker — стенд compose.test.yaml; local — стенд scripts/local.sh (без Docker).
	standKind = env("E2E_STAND", "docker")
	// Закрытый ключ Ed25519 тестового стенда (compose.test.yaml, не секрет) — для подделки токенов в тестах.
	jwtPrivateSeed = env("E2E_JWT_PRIVATE_KEY", "k2aKrizVkr0yjuNWPfJfGUtJueY+aqP1OMd7fQg1Qvg=")
	issuer         = "microinvest-edu"
	// Go-часть (E9): шлюз и микросервисы — имена сервисов compose.test.yaml.
	goServices = []string{"gateway", "auth-service", "portfolio-service", "projection-service", "learning-service"}
	audience   = "microinvest-mobile"

	// Все пароли тестов — для проверки логов (сценарий 17).
	passwordsMu sync.Mutex
	passwords   []string
)

// Первые три урока курса в порядке прохождения: открываются последовательно.
var module1, module2, module3 string

// correct и wrong — верный и один неверный вариант по вопросу каждого модуля; источник —
// contracts/fixtures/learning_answer_key.json (генерирует cmd/coursegen; API ответы не раскрывает).
var correct, wrong map[string]map[string]string

func init() {
	raw, err := os.ReadFile(filepath.Join("..", "..", "contracts", "fixtures", "learning_answer_key.json"))
	if err != nil {
		panic(err)
	}
	var key struct {
		Modules []struct {
			ModuleID string            `json:"module_id"`
			Correct  map[string]string `json:"correct"`
			Wrong    map[string]string `json:"wrong"`
		} `json:"modules"`
	}
	if err := json.Unmarshal(raw, &key); err != nil || len(key.Modules) < 3 {
		panic(fmt.Sprintf("answer key: %v", err))
	}
	correct, wrong = map[string]map[string]string{}, map[string]map[string]string{}
	for _, m := range key.Modules {
		correct[m.ModuleID], wrong[m.ModuleID] = m.Correct, m.Wrong
	}
	module1, module2, module3 = key.Modules[0].ModuleID, key.Modules[1].ModuleID, key.Modules[2].ModuleID
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

// ---------- HTTP ----------

type resp struct {
	Status int
	Header http.Header
	Body   []byte
	Took   time.Duration
}

func (r resp) JSON(t *testing.T) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(r.Body, &m); err != nil {
		t.Fatalf("ответ не JSON-объект (%d): %s", r.Status, r.Body)
	}
	return m
}

// ErrCode — error.code из стандартного тела ошибки.
func (r resp) ErrCode(t *testing.T) string {
	t.Helper()
	e, _ := r.JSON(t)["error"].(map[string]any)
	code, _ := e["code"].(string)
	return code
}

type client struct {
	token     string
	email     string
	password  string
	userID    string
	portfolio string
	http      *http.Client
}

func anon() *client { return &client{http: &http.Client{Timeout: 15 * time.Second}} }

// forbiddenKeys — поля, которых не должно быть ни в одном ответе (сценарий 11).
var forbiddenKeys = []string{`"password_hash"`, `"is_correct"`, `$argon2id$`}

// do выполняет запрос. body: nil | string (сырой JSON) | любое значение (кодируется в JSON).
func (c *client) do(t *testing.T, method, path string, body any, key string) resp {
	t.Helper()
	var rd io.Reader
	switch b := body.(type) {
	case nil:
	case string:
		rd = strings.NewReader(b)
	case []byte:
		rd = bytes.NewReader(b)
	default:
		raw, err := json.Marshal(b)
		if err != nil {
			t.Fatal(err)
		}
		rd = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, baseURL+path, rd)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Accept", "application/json")
	if rd != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	if key != "" {
		req.Header.Set("Idempotency-Key", key)
	}
	start := time.Now()
	res, err := c.http.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	r := resp{Status: res.StatusCode, Header: res.Header, Body: raw, Took: time.Since(start)}
	for _, k := range forbiddenKeys {
		if bytes.Contains(raw, []byte(k)) {
			t.Errorf("УТЕЧКА: ответ %s %s содержит %s", method, path, k)
		}
	}
	return r
}

func expect(t *testing.T, r resp, status int, what string) {
	t.Helper()
	if r.Status != status {
		t.Fatalf("%s: ожидался %d, получен %d: %s", what, status, r.Status, r.Body)
	}
}

func newKey() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(err)
	}
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}

// register создаёт пользователя с уникальным email и находит его портфель.
func register(t *testing.T) *client {
	t.Helper()
	c := anon()
	c.email = fmt.Sprintf("e2e-%s@example.org", newKey()[:13])
	c.password = "E2e_Pass_" + newKey()[:12]
	passwordsMu.Lock()
	passwords = append(passwords, c.password)
	passwordsMu.Unlock()
	r := c.do(t, "POST", "/api/v1/auth/register",
		map[string]string{"email": c.email, "password": c.password}, "")
	expect(t, r, 201, "register")
	c.token = r.JSON(t)["access_token"].(string)
	r = c.do(t, "GET", "/api/v1/me", nil, "")
	expect(t, r, 200, "me")
	c.userID = r.JSON(t)["id"].(string)
	r = c.do(t, "GET", "/api/v1/portfolios", nil, "")
	expect(t, r, 200, "portfolios")
	items := r.JSON(t)["items"].([]any)
	c.portfolio = items[0].(map[string]any)["id"].(string)
	return c
}

func (c *client) createGoal(t *testing.T, title string) map[string]any {
	t.Helper()
	r := c.do(t, "POST", "/api/v1/goals", map[string]any{
		"title": title, "target_amount": "120000.00", "contribution_amount": "1500.00", "period_months": 12,
	}, "")
	expect(t, r, 201, "create goal")
	return r.JSON(t)
}

func (c *client) contribute(t *testing.T, amount, key string) resp {
	t.Helper()
	return c.do(t, "POST", "/api/v1/portfolios/"+c.portfolio+"/transactions",
		map[string]string{"amount": amount, "operation_type": "CONTRIBUTION"}, key)
}

func (c *client) total(t *testing.T) string {
	t.Helper()
	r := c.do(t, "GET", "/api/v1/portfolios/"+c.portfolio, nil, "")
	expect(t, r, 200, "portfolio")
	return r.JSON(t)["total_contributed"].(string)
}

// answers — тело попытки со всеми верными ответами модуля (вопросы по возрастанию id).
func answers(module string) map[string]any {
	qs := make([]string, 0, len(correct[module]))
	for q := range correct[module] {
		qs = append(qs, q)
	}
	sort.Strings(qs)
	list := []map[string]string{}
	for _, q := range qs {
		list = append(list, map[string]string{"question_id": q, "option_id": correct[module][q]})
	}
	return map[string]any{"answers": list}
}

var projectionBody = map[string]any{
	"initial_amount": "1500.00", "periodic_contribution": "1500.00",
	"months": 12, "annual_rate_percent": "6.0000",
}

// ---------- JWT (подделка токенов для негативных проверок) ----------

func b64(v []byte) string { return base64.RawURLEncoding.EncodeToString(v) }

func forge(header, claims map[string]any, secret string) string {
	h, _ := json.Marshal(header)
	c, _ := json.Marshal(claims)
	unsigned := b64(h) + "." + b64(c)
	if secret == "" {
		return unsigned + "."
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(unsigned))
	return unsigned + "." + b64(mac.Sum(nil))
}

func claimsFor(userID string) map[string]any {
	now := time.Now().Unix()
	return map[string]any{
		"sub": userID, "iss": issuer, "aud": audience,
		"iat": now, "exp": now + 600, "jti": newKey(),
	}
}

// ---------- Docker / PostgreSQL ----------

func repoRoot() string {
	wd, _ := os.Getwd()
	return filepath.Join(wd, "..", "..")
}

func compose(t *testing.T, args ...string) string {
	t.Helper()
	if standKind == "local" {
		return localStand(t, args...)
	}
	if project != "microinvest-test" {
		t.Fatalf("COMPOSE_PROJECT=%q: управлять контейнерами разрешено только в microinvest-test", project)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	full := append([]string{"compose", "-p", project, "-f", filepath.Join(repoRoot(), "compose.test.yaml")}, args...)
	out, err := exec.CommandContext(ctx, "docker", full...).CombinedOutput()
	if err != nil {
		t.Fatalf("docker %s: %v\n%s", strings.Join(full, " "), err, out)
	}
	return string(out)
}

// localStand переводит вызовы docker compose в scripts/local.sh (стенд test без Docker:
// нативные процессы Go и Rust, PostgreSQL на хосте). Управляет только стендом test.
func localStand(t *testing.T, args ...string) string {
	t.Helper()
	var cmd []string
	switch {
	case len(args) >= 2 && strings.Contains("stop start restart pause unpause", args[0]):
		cmd = append([]string{"ctl", "test", args[0]}, args[1:]...)
	case len(args) >= 2 && args[0] == "logs" && args[1] == "--no-color":
		cmd = append([]string{"logs", "test"}, args[2:]...)
	case len(args) >= 4 && args[0] == "exec" && args[2] == "postgres" && args[3] == "psql":
		// exec -T postgres psql -U test -d microinvest_test -tAc SQL → psql test -tAc SQL
		cmd = []string{"psql", "test", args[len(args)-2], args[len(args)-1]}
	default:
		t.Fatalf("E2E_STAND=local: неподдерживаемая команда compose %v", args)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	full := append([]string{filepath.Join(repoRoot(), "scripts", "local.sh")}, cmd...)
	out, err := exec.CommandContext(ctx, "bash", full...).CombinedOutput()
	if err != nil {
		t.Fatalf("local.sh %s: %v\n%s", strings.Join(cmd, " "), err, out)
	}
	return string(out)
}

// psql выполняет запрос в тестовой БД и возвращает результат без выравнивания.
func psql(t *testing.T, sql string) string {
	t.Helper()
	out := compose(t, "exec", "-T", "postgres", "psql", "-U", "test", "-d", "microinvest_test", "-tAc", sql)
	return strings.TrimSpace(out)
}

// waitReady ждёт /readyz (после restart/start контейнеров).
func waitReady(t *testing.T, wantCalc string) {
	t.Helper()
	deadline := time.Now().Add(60 * time.Second)
	c := &client{http: &http.Client{Timeout: 3 * time.Second}}
	for time.Now().Before(deadline) {
		req, _ := http.NewRequest("GET", baseURL+"/readyz", nil)
		if res, err := c.http.Do(req); err == nil {
			var m struct {
				Components map[string]string `json:"components"`
			}
			_ = json.NewDecoder(res.Body).Decode(&m)
			res.Body.Close()
			if m.Components["postgres"] == "up" && (wantCalc == "" || m.Components["calculation"] == wantCalc) {
				return
			}
		}
		time.Sleep(500 * time.Millisecond)
	}
	t.Fatalf("стенд не готов за 60 с (calculation=%s)", wantCalc)
}

// doContentType — POST с произвольным Content-Type (проверка строгого JSON).
func (c *client) doContentType(t *testing.T, path, ct, body string) resp {
	t.Helper()
	req, err := http.NewRequest("POST", baseURL+path, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", ct)
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Idempotency-Key", newKey())
	res, err := c.http.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	return resp{Status: res.StatusCode, Header: res.Header, Body: raw}
}

// jwtKey — закрытый ключ тестового стенда; им e2e выпускают «правильно подписанные» токены.
func jwtKey(t *testing.T) ed25519.PrivateKey {
	t.Helper()
	seed, err := base64.StdEncoding.DecodeString(jwtPrivateSeed)
	if err != nil || len(seed) != ed25519.SeedSize {
		t.Fatalf("E2E_JWT_PRIVATE_KEY: ожидался base64 от %d байт", ed25519.SeedSize)
	}
	return ed25519.NewKeyFromSeed(seed)
}

// forgeEdDSA подписывает claims ключом Ed25519 (алгоритм токенов API с E9).
func forgeEdDSA(claims map[string]any, key ed25519.PrivateKey) string {
	h, _ := json.Marshal(map[string]any{"alg": "EdDSA", "typ": "JWT"})
	c, _ := json.Marshal(claims)
	unsigned := b64(h) + "." + b64(c)
	return unsigned + "." + b64(ed25519.Sign(key, []byte(unsigned)))
}
