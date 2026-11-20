//go:build e2e

package e2e

import (
	"context"
	"encoding/json"
	"net/http"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// E9: шлюз агрегирует готовность всех микросервисов, сохраняя прежние поля /readyz.
func TestE9_ReadyzListsMicroservices(t *testing.T) {
	r := anon().do(t, "GET", "/readyz", nil, "")
	expect(t, r, 200, "readyz")
	comps, _ := r.JSON(t)["components"].(map[string]any)
	for _, k := range []string{"postgres", "calculation", "auth-service", "portfolio-service", "projection-service", "learning-service"} {
		if comps[k] != "up" {
			t.Errorf("components.%s = %v, ожидалось up (%s)", k, comps[k], r.Body)
		}
	}
}

// E9: сегментация сетей production-like стенда (compose.yaml) — кто с кем может говорить.
func TestE9_NetworkSegmentation(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "docker", "compose", "-f", filepath.Join(repoRoot(), "compose.yaml"),
		"--env-file", filepath.Join(repoRoot(), ".env.example"), "config", "--format", "json").Output()
	if err != nil {
		t.Fatalf("docker compose config: %v", err)
	}
	var cfg struct {
		Services map[string]struct {
			Networks    map[string]any `json:"networks"`
			Environment map[string]any `json:"environment"`
			EnvFile     any            `json:"env_file"`
			ReadOnly    bool           `json:"read_only"`
			CapDrop     []string       `json:"cap_drop"`
		} `json:"services"`
		Networks map[string]struct {
			Internal bool `json:"internal"`
		} `json:"networks"`
	}
	if err := json.Unmarshal(out, &cfg); err != nil {
		t.Fatal(err)
	}
	want := map[string][]string{
		"gateway":            {"edge", "services"},
		"auth-service":       {"data", "services"},
		"portfolio-service":  {"data", "egress", "services"},
		"projection-service": {"calc", "data", "services"},
		"learning-service":   {"data", "services"},
		"postgres":           {"data"},
		"db-migrate":         {"data"},
		"calculation-rust":   {"calc"},
	}
	for name, nets := range want {
		svc, ok := cfg.Services[name]
		if !ok {
			t.Errorf("нет сервиса %s", name)
			continue
		}
		var got []string
		for n := range svc.Networks {
			got = append(got, n)
		}
		slices.Sort(got)
		if !slices.Equal(got, nets) {
			t.Errorf("%s: сети %v, ожидались %v", name, got, nets)
		}
		if svc.EnvFile != nil {
			t.Errorf("%s: env_file передаёт контейнеру все секреты .env", name)
		}
	}
	for _, n := range []string{"services", "data", "calc"} {
		if !cfg.Networks[n].Internal {
			t.Errorf("сеть %s должна быть internal", n)
		}
	}
	// Секреты по принципу «только своё»: ключи всех сервисов — только у шлюза, пароль владельца
	// схемы — только у db-migrate, у Rust нет ни одного секрета.
	for name, svc := range cfg.Services {
		for k, v := range svc.Environment {
			s, _ := v.(string)
			switch {
			case strings.HasSuffix(k, "_SERVICE_KEY") && name != "gateway":
				t.Errorf("%s получает %s", name, k)
			case k == "JWT_PRIVATE_KEY" && name != "auth-service":
				t.Errorf("%s получает закрытый ключ JWT (выпускать токены может только auth-service)", name)
			case strings.Contains(s, "change_me_dev_only@") && name != "db-migrate":
				t.Errorf("%s подключается к БД владельцем схемы (%s)", name, k)
			case name == "calculation-rust" && (strings.Contains(k, "SECRET") || strings.Contains(k, "KEY") || strings.Contains(k, "DATABASE")):
				t.Errorf("Rust получает секрет %s", k)
			}
		}
		if strings.HasSuffix(name, "-service") || name == "gateway" || name == "calculation-rust" {
			if !svc.ReadOnly || !slices.Contains(svc.CapDrop, "ALL") {
				t.Errorf("%s: нужен read_only и cap_drop: [ALL]", name)
			}
		}
	}
}

// E9: обход шлюза. «Скомпрометированный» компонент в сети data — одноразовый контейнер,
// подключённый только к ней (образ postgres: в нём есть busybox wget), — напрямую вызывает
// микросервисы с валидным JWT: без подписи шлюза → 403. Rust и шлюз из сети data не видны
// (другие сети). Отдельный контейнер, а не postgres: в тестовом стенде postgres дополнительно
// подключён к сети default для integration-тестов.
func TestE9_DirectCallBypassingGatewayRejected(t *testing.T) {
	if standKind == "local" {
		t.Skip("НЕ ЗАПУСКАЛОСЬ: без Docker нет сетей Compose (E2E_STAND=local)")
	}
	u := register(t)
	inData := func(args ...string) (string, error) {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		full := append([]string{"run", "--rm", "--network", project + "_data", "postgres:16.15-alpine",
			"wget", "-q", "-T", "3"}, args...)
		out, err := exec.CommandContext(ctx, "docker", full...).CombinedOutput()
		return string(out), err
	}
	for _, target := range []string{
		"http://auth-service:8080/api/v1/me",
		"http://portfolio-service:8080/api/v1/goals",
		"http://learning-service:8080/api/v1/learning/courses",
	} {
		out, _ := inData("-S", "-O", "-", "--header", "Authorization: Bearer "+u.token, target)
		if !strings.Contains(out, "403") {
			t.Errorf("%s без подписи шлюза: ожидался 403, получено:\n%s", target, out)
		}
	}
	for _, target := range []string{"http://calculation-rust:8081/healthz", "http://gateway:8080/healthz"} {
		if out, err := inData("-O", "-", target); err == nil || strings.Contains(out, "ok") {
			t.Errorf("%s доступен из сети data: %s", target, out)
		}
	}
	// Тот же запрос через шлюз проходит.
	expect(t, u.do(t, "GET", "/api/v1/me", nil, ""), 200, "через шлюз")
}

// E9: роли БД сервисов — минимальные права; сервисы действительно подключены своими ролями.
func TestE9_ServiceRolesLeastPrivilege(t *testing.T) {
	if standKind == "local" {
		t.Skip("НЕ ЗАПУСКАЛОСЬ: локальный стенд подключает сервисы владельцем схемы")
	}
	// Трафик во все сервисы, чтобы у каждого был открыт пул.
	u := register(t)
	u.createGoal(t, "Роли")
	expect(t, u.do(t, "POST", "/api/v1/projections", projectionBody, ""), 200, "прогноз")
	expect(t, u.do(t, "GET", "/api/v1/learning/courses", nil, ""), 200, "курсы")

	roles := psql(t, "SELECT string_agg(DISTINCT usename, ',' ORDER BY usename) FROM pg_stat_activity WHERE usename LIKE 'svc\\_%'")
	if roles != "svc_auth,svc_learning,svc_portfolio,svc_projection" {
		t.Errorf("подключённые роли сервисов: %q", roles)
	}
	denied := map[string]string{
		"svc_projection": "SELECT count(*) FROM users",
		"svc_learning":   "SELECT password_hash FROM users LIMIT 1",
		"svc_auth":       "SELECT count(*) FROM virtual_transactions",
		"svc_portfolio":  "DELETE FROM goals WHERE false",
	}
	for role, q := range denied {
		out, err := composeErr(t, "exec", "-T", "postgres", "psql", "-U", "test", "-d", "microinvest_test",
			"-v", "ON_ERROR_STOP=1", "-tAc", "SET ROLE "+role+"; "+q)
		if err == nil || !strings.Contains(out, "permission denied") {
			t.Errorf("%s: %q должен быть запрещён, получено: %s", role, q, out)
		}
	}
	if got := psql(t, "SELECT setting FROM pg_db_role_setting s JOIN pg_roles r ON r.oid = s.setrole, unnest(s.setconfig) AS setting WHERE r.rolname = 'svc_learning' AND setting LIKE 'statement_timeout%'"); got != "statement_timeout=5s" {
		t.Errorf("statement_timeout роли: %q", got)
	}
}

// E9: клиент не может подделать внутренние заголовки — шлюз их удаляет и подписывает заново.
func TestE9_ForgedInternalHeadersIgnored(t *testing.T) {
	u := register(t)
	req, err := http.NewRequest("GET", baseURL+"/api/v1/me", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+u.token)
	req.Header.Set("X-Internal-Signature", strings.Repeat("0", 64))
	req.Header.Set("X-Internal-Timestamp", "1")
	req.Header.Set("X-Internal-Client-Ip", "203.0.113.1")
	res, err := u.http.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatalf("запрос с поддельными X-Internal-*: %d", res.StatusCode)
	}
}

// composeErr — как compose, но возвращает ошибку команды вместо падения теста.
func composeErr(t *testing.T, args ...string) (string, error) {
	t.Helper()
	if project != "microinvest-test" {
		t.Fatalf("COMPOSE_PROJECT=%q: разрешён только microinvest-test", project)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	full := append([]string{"compose", "-p", project, "-f", filepath.Join(repoRoot(), "compose.test.yaml")}, args...)
	out, err := exec.CommandContext(ctx, "docker", full...).CombinedOutput()
	return string(out), err
}
