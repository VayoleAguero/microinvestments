//go:build e2e

package e2e

import (
	"context"
	"encoding/json"
	"net"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// Бюджет ответа при отказе Rust: тайм-аут клиента Go 2 s + накладные расходы.
const outageBudget = 2500 * time.Millisecond

// checkCoreWorks: цели, взносы, обучение и портфель не зависят от Rust.
func checkCoreWorks(t *testing.T, u *client) {
	t.Helper()
	g := u.createGoal(t, "Без Rust")
	expect(t, u.do(t, "GET", "/api/v1/goals/"+g["id"].(string), nil, ""), 200, "goal get")
	expect(t, u.contribute(t, "1500.00", newKey()), 201, "взнос без Rust")
	expect(t, u.do(t, "GET", "/api/v1/portfolios/"+u.portfolio+"/transactions", nil, ""), 200, "история")
	expect(t, u.do(t, "GET", "/api/v1/learning/modules", nil, ""), 200, "модули")
	expect(t, u.do(t, "POST", "/api/v1/learning/modules/"+module1+"/attempts", answers(module1), newKey()), 201, "попытка без Rust")
	st := u.do(t, "GET", "/api/v1/learning/streak", nil, "")
	expect(t, st, 200, "стрик без Rust")
	if b := st.JSON(t); b["today_completed"] != true || b["current_streak"].(float64) < 1 {
		t.Errorf("стрик без Rust: %s", st.Body)
	}
	expect(t, u.do(t, "GET", "/api/v1/achievements", nil, ""), 200, "достижения")
}

func expectProjection503(t *testing.T, u *client, what string) time.Duration {
	t.Helper()
	r := u.do(t, "POST", "/api/v1/projections", projectionBody, "")
	expect(t, r, 503, what)
	if code := r.ErrCode(t); code != "CALCULATION_UNAVAILABLE" {
		t.Errorf("%s: error.code = %q", what, code)
	}
	if r.Took > outageBudget {
		t.Errorf("%s: ответ за %v, бюджет %v", what, r.Took, outageBudget)
	}
	t.Logf("%s: 503 за %v", what, r.Took.Round(time.Millisecond))
	return r.Took
}

// Сценарий 13: Rust остановлен → прогноз 503 быстро, остальное работает.
func TestNFR05_RustStopped(t *testing.T) {
	u := register(t)
	expect(t, u.do(t, "POST", "/api/v1/projections", projectionBody, ""), 200, "прогноз до отказа")

	compose(t, "stop", "calculation-rust")
	t.Cleanup(func() {
		compose(t, "start", "calculation-rust")
		waitReady(t, "up")
	})
	waitReady(t, "down")

	expectProjection503(t, u, "Rust остановлен")
	checkCoreWorks(t, u)

	// /healthz жив, /readyz сообщает о деградации расчёта.
	r := anon().do(t, "GET", "/readyz", nil, "")
	var ready struct {
		Components map[string]string `json:"components"`
	}
	_ = json.Unmarshal(r.Body, &ready)
	if ready.Components["calculation"] != "down" || ready.Components["postgres"] != "up" {
		t.Errorf("readyz без Rust: %d %s", r.Status, r.Body)
	}
	expect(t, anon().do(t, "GET", "/healthz", nil, ""), 200, "healthz без Rust")

	// Восстановление: после старта прогноз снова работает (без перезапуска Go).
	compose(t, "start", "calculation-rust")
	waitReady(t, "up")
	expect(t, u.do(t, "POST", "/api/v1/projections", projectionBody, ""), 200, "прогноз после восстановления")
}

// Сценарий 14: Rust завис (pause) → 503 по тайм-ауту ≈ 2 s, остальное работает.
func TestNFR05_RustTimeout(t *testing.T) {
	u := register(t)
	compose(t, "pause", "calculation-rust")
	paused := true
	t.Cleanup(func() {
		if paused {
			compose(t, "unpause", "calculation-rust")
		}
		waitReady(t, "up")
	})

	took := expectProjection503(t, u, "Rust на паузе")
	if took < 1500*time.Millisecond {
		t.Errorf("503 за %v — слишком быстро для тайм-аута (ожидалось ≈ 2 s)", took)
	}
	start := time.Now()
	checkCoreWorks(t, u)
	if d := time.Since(start); d > 5*time.Second {
		t.Errorf("основные операции при зависшем Rust заняли %v", d)
	}

	compose(t, "unpause", "calculation-rust")
	paused = false
	waitReady(t, "up")
	expect(t, u.do(t, "POST", "/api/v1/projections", projectionBody, ""), 200, "прогноз после unpause")
}

// Сценарий 15 (некорректный ответ Rust → 502) покрыт без контейнеров: фейковый сервер
// в services/api-go/internal/calculation/client_test.go
// (TestCalculateUnexpectedClientErrorIsBadGateway, TestCalculateServerErrors) и
// internal/projections/projections_integration_test.go (TestProjectionRustFailuresMapped).

// Сценарий 16: Rust недоступен с хоста в production-like стенде.
func TestNFR05_RustNotPublished(t *testing.T) {
	conn, err := net.DialTimeout("tcp", "127.0.0.1:8081", time.Second)
	if err == nil {
		conn.Close()
		t.Error("127.0.0.1:8081 принимает соединения — Rust опубликован на хосте")
	}
	// В compose.yaml у calculation-rust нет ports (только expose внутри сети).
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "docker", "compose", "-f", filepath.Join(repoRoot(), "compose.yaml"),
		"--env-file", filepath.Join(repoRoot(), ".env.example"), "config", "--format", "json").Output()
	if err != nil {
		t.Fatalf("docker compose config: %v", err)
	}
	var cfg struct {
		Services map[string]struct {
			Ports []any `json:"ports"`
		} `json:"services"`
	}
	if err := json.Unmarshal(out, &cfg); err != nil {
		t.Fatal(err)
	}
	if p := cfg.Services["calculation-rust"].Ports; len(p) != 0 {
		t.Errorf("compose.yaml: calculation-rust публикует порты %v", p)
	}
	if p := cfg.Services["postgres"].Ports; len(p) != 0 {
		t.Errorf("compose.yaml: postgres публикует порты %v", p)
	}
	if p := cfg.Services["api-go"].Ports; len(p) != 1 {
		t.Errorf("compose.yaml: api-go должен публиковать ровно один порт, получено %v", p)
	}
}
