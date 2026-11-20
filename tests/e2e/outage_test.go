//go:build e2e

package e2e

import (
	"context"
	"encoding/json"
	"net"
	"os/exec"
	"path/filepath"
	"strings"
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
	if standKind == "local" {
		// Без Docker нет сети Compose: Rust основного стенда слушает только 127.0.0.1:8081
		// (scripts/local.sh). Изоляция production-like стенда проверяется по compose.yaml ниже.
		t.Log("E2E_STAND=local: проверка TCP 127.0.0.1:8081 пропущена (Rust на loopback)")
	} else if conn, err := net.DialTimeout("tcp", "127.0.0.1:8081", time.Second); err == nil {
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
	for name, svc := range cfg.Services {
		switch {
		case name == "gateway" && len(svc.Ports) != 1:
			t.Errorf("compose.yaml: gateway должен публиковать ровно один порт, получено %v", svc.Ports)
		case name != "gateway" && len(svc.Ports) != 0:
			t.Errorf("compose.yaml: %s публикует порты %v (наружу — только gateway)", name, svc.Ports)
		}
	}
}

// E6: circuit breaker Go → Rust. После 5 отказов подряд прогнозы получают 503 сразу, без
// ожидания тайм-аута соединения; после запуска Rust breaker закрывается не позже чем через
// OpenDuration (5 s) и один пробный вызов. Остальные операции работают всё это время.
func TestE6_CircuitBreaker(t *testing.T) {
	u := register(t)
	expect(t, u.do(t, "POST", "/api/v1/projections", projectionBody, ""), 200, "прогноз до отказа")

	compose(t, "stop", "calculation-rust")
	stopped := true
	t.Cleanup(func() {
		if stopped {
			compose(t, "start", "calculation-rust")
		}
		waitReady(t, "up")
		// Следующие тесты не должны застать открытый breaker.
		deadline := time.Now().Add(15 * time.Second)
		for u.do(t, "POST", "/api/v1/projections", projectionBody, "").Status != 200 && time.Now().Before(deadline) {
			time.Sleep(500 * time.Millisecond)
		}
	})
	waitReady(t, "down")

	for i := 1; i <= 5; i++ {
		expectProjection503(t, u, "отказ "+string(rune('0'+i)))
	}
	fast := expectProjection503(t, u, "breaker открыт")
	if fast >= 100*time.Millisecond {
		t.Errorf("при открытом breaker 503 за %v, ожидалось < 100ms", fast)
	}
	checkCoreWorks(t, u)

	compose(t, "start", "calculation-rust")
	stopped = false
	waitReady(t, "up")
	started := time.Now()
	for {
		r := u.do(t, "POST", "/api/v1/projections", projectionBody, "")
		if r.Status == 200 {
			t.Logf("прогноз восстановлен через %v после готовности Rust", time.Since(started).Round(time.Millisecond))
			break
		}
		expect(t, r, 503, "до закрытия breaker")
		if time.Since(started) > 5*time.Second+2*time.Second {
			t.Fatalf("breaker не закрылся за OpenDuration + 2 s")
		}
		time.Sleep(200 * time.Millisecond)
	}
	if logs := compose(t, "logs", "--no-color", "projection-service"); !strings.Contains(logs, "calculation_circuit") {
		t.Error("в логах projection-service нет перехода calculation_circuit")
	}
}
