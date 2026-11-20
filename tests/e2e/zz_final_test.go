//go:build e2e

package e2e

// Файл назван zz_*, чтобы эти тесты шли последними: go test выполняет тесты пакета
// в порядке файлов и объявлений. Проверка логов охватывает все предыдущие тесты.

import (
	"regexp"
	"strings"
	"testing"
)

// Сценарий 18: перезапуск всех Go-сервисов (E9: шлюз и микросервисы) — данные пользователя на месте, токен действует.
func TestFR03_PersistenceAfterRestart(t *testing.T) {
	u := register(t)
	g := u.createGoal(t, "Переживёт перезапуск")
	expect(t, u.contribute(t, "1500.00", newKey()), 201, "взнос")
	expect(t, u.do(t, "POST", "/api/v1/learning/modules/"+module1+"/attempts", answers(module1), newKey()), 201, "урок")

	compose(t, append([]string{"restart"}, goServices...)...)
	waitReady(t, "up")

	r := u.do(t, "GET", "/api/v1/goals/"+g["id"].(string), nil, "")
	expect(t, r, 200, "цель после перезапуска (тот же токен)")
	if r.JSON(t)["title"] != "Переживёт перезапуск" {
		t.Errorf("цель: %s", r.Body)
	}
	if got := u.total(t); got != "1500.00" {
		t.Errorf("баланс после перезапуска: %s", got)
	}
	r = u.do(t, "GET", "/api/v1/learning/progress", nil, "")
	expect(t, r, 200, "progress")
	if r.JSON(t)["passed_modules"] != float64(1) {
		t.Errorf("progress: %s", r.Body)
	}
	expect(t, anon().do(t, "POST", "/api/v1/auth/login",
		map[string]string{"email": u.email, "password": u.password}, ""), 200, "вход после перезапуска")
}

// Сценарий 17: в логах Go и Rust нет паролей тестов, JWT, хешей Argon2id и заголовков авторизации.
func TestNFR01_NoSecretsInLogs(t *testing.T) {
	logs := compose(t, append(append([]string{"logs", "--no-color"}, goServices...), "calculation-rust")...)
	if len(logs) < 100 {
		t.Fatalf("логи подозрительно пустые (%d байт)", len(logs))
	}
	passwordsMu.Lock()
	defer passwordsMu.Unlock()
	if len(passwords) == 0 {
		t.Fatal("нет паролей для проверки — запускайте весь пакет")
	}
	for _, p := range passwords {
		if strings.Contains(logs, p) {
			t.Errorf("в логах найден пароль тестового пользователя")
		}
	}
	for name, re := range map[string]*regexp.Regexp{
		"JWT":               regexp.MustCompile(`eyJ[A-Za-z0-9_-]{10,}\.`),
		"Argon2id":          regexp.MustCompile(`\$argon2id\$`),
		"Authorization":     regexp.MustCompile(`(?i)authorization["=: ]+bearer`),
		"закрытый ключ JWT": regexp.MustCompile(regexp.QuoteMeta(jwtPrivateSeed)),
		"пароль БД":         regexp.MustCompile(`test_only_pw`),
		// E9: пароли ролей сервисов и ключи подписи шлюза.
		"пароль роли сервиса": regexp.MustCompile(`test_only_[a-z]+_pw`),
		"ключ подписи":        regexp.MustCompile(`test_only_[a-z]+_service_key`),
		"подпись шлюза":       regexp.MustCompile(`(?i)x-internal-signature`),
	} {
		if loc := re.FindStringIndex(logs); loc != nil {
			t.Errorf("в логах найдено: %s", name)
		}
	}
	// Логи структурированы и содержат request_id (для разбора инцидентов без PII).
	if !strings.Contains(logs, "request_id") {
		t.Error("в логах Go нет request_id")
	}
	t.Logf("проверено %d байт логов, %d паролей", len(logs), len(passwords))
}
