package server

import (
	"bufio"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"

	"microinvest/api/internal/achievements"
	"microinvest/api/internal/auth"
	"microinvest/api/internal/goals"
	"microinvest/api/internal/health"
	"microinvest/api/internal/ideas"
	"microinvest/api/internal/learning"
	"microinvest/api/internal/portfolios"
	"microinvest/api/internal/projections"
	"microinvest/api/internal/transactions"
	"microinvest/api/internal/users"
)

const openAPIPath = "../../../../contracts/openapi.yaml"

// openAPIOperations читает «METHOD /path» из раздела paths публичного контракта.
// Формат файла фиксирован (2 пробела — путь, 4 — метод), поэтому YAML-библиотека не нужна.
func openAPIOperations(t *testing.T) []string {
	t.Helper()
	f, err := os.Open(openAPIPath)
	if err != nil {
		t.Fatalf("open %s: %v", openAPIPath, err)
	}
	defer f.Close()
	pathRe := regexp.MustCompile(`^  (/[^:]*):\s*$`)
	methodRe := regexp.MustCompile(`^    (get|post|put|patch|delete):\s*$`)
	var ops []string
	inPaths, current := false, ""
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		switch {
		case line == "paths:":
			inPaths = true
		case inPaths && line != "" && !strings.HasPrefix(line, " "):
			inPaths = false
		case inPaths:
			if m := pathRe.FindStringSubmatch(line); m != nil {
				current = m[1]
			} else if m := methodRe.FindStringSubmatch(line); m != nil && current != "" {
				ops = append(ops, strings.ToUpper(m[1])+" "+current)
			}
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	sort.Strings(ops)
	return ops
}

// routerOperations читает маршруты, которые регистрирует NewHandler (router.go).
func routerOperations(t *testing.T) []string {
	t.Helper()
	src, err := os.ReadFile("router.go")
	if err != nil {
		t.Fatal(err)
	}
	re := regexp.MustCompile(`(?m)^\s*(?:probe|public|private)\("([A-Z]+ /[^"]*)"`)
	var ops []string
	for _, m := range re.FindAllStringSubmatch(string(src), -1) {
		ops = append(ops, m[1])
	}
	sort.Strings(ops)
	return ops
}

// §18 «Все маршруты есть в OpenAPI»: множества совпадают в обе стороны.
func TestRoutesMatchOpenAPI(t *testing.T) {
	spec, impl := openAPIOperations(t), routerOperations(t)
	if len(spec) < 20 || len(impl) < 20 {
		t.Fatalf("разбор не удался: spec=%d impl=%d", len(spec), len(impl))
	}
	inSpec := map[string]bool{}
	for _, op := range spec {
		inSpec[op] = true
	}
	inImpl := map[string]bool{}
	for _, op := range impl {
		inImpl[op] = true
		if !inSpec[op] {
			t.Errorf("маршрут %q реализован, но не описан в contracts/openapi.yaml", op)
		}
	}
	for _, op := range spec {
		if !inImpl[op] {
			t.Errorf("операция %q описана в OpenAPI, но не зарегистрирована в router.go", op)
		}
	}
}

// Каждая операция OpenAPI действительно обслуживается собранным обработчиком:
// не 404 из «/» и не 405. Закрытые маршруты без токена дают 401 — это и есть признак,
// что маршрут зарегистрирован (обработчики с пустыми зависимостями дальше не вызываются).
func TestOpenAPIOperationsAreServed(t *testing.T) {
	h := NewHandler(Deps{
		Health:       &health.Handler{DB: okPinger{}},
		Tokens:       &auth.TokenIssuer{},
		Auth:         &auth.Handler{},
		Users:        &users.Handler{},
		Goals:        &goals.Handler{},
		Portfolios:   &portfolios.Handler{},
		Transactions: &transactions.Handler{},
		Projections:  &projections.Handler{},
		Learning:     &learning.Handler{},
		Achievements: &achievements.Handler{},
		Ideas:        &ideas.Handler{},
		Purchase:     &ideas.PurchaseHandler{},
	})
	const id = "00000000-0000-4000-8000-000000000001"
	for _, op := range openAPIOperations(t) {
		method, path, _ := strings.Cut(op, " ")
		public := path == "/healthz" || path == "/readyz" || strings.HasPrefix(path, "/api/v1/auth/")
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(method, strings.ReplaceAll(path, "{id}", id), strings.NewReader("{}"))
		req.Header.Set("Content-Type", "application/json")
		func() {
			defer func() { _ = recover() }() // пустые зависимости публичных обработчиков
			h.ServeHTTP(rec, req)
		}()
		switch {
		case rec.Code == http.StatusMethodNotAllowed:
			t.Errorf("%s → 405", op)
		case !public && rec.Code != http.StatusUnauthorized:
			t.Errorf("%s без токена → %d, ожидался 401", op, rec.Code)
		case public && rec.Code == http.StatusNotFound:
			t.Errorf("%s → 404", op)
		}
	}
}

// E4 (ADR-002): серия дней удалена — её маршрутов нет ни в контракте, ни в роутере.
func TestStreakRoutesRemoved(t *testing.T) {
	h := NewHandler(Deps{
		Tokens:   &auth.TokenIssuer{},
		Users:    &users.Handler{},
		Learning: &learning.Handler{},
	})
	for _, op := range []string{"GET /api/v1/learning/streak", "PATCH /api/v1/me"} {
		method, path, _ := strings.Cut(op, " ")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader("{}")))
		if rec.Code != http.StatusNotFound && rec.Code != http.StatusMethodNotAllowed {
			t.Errorf("%s → %d, ожидался 404/405", op, rec.Code)
		}
	}
	for _, op := range openAPIOperations(t) {
		if strings.Contains(op, "streak") || op == "PATCH /api/v1/me" {
			t.Errorf("операция серии осталась в контракте: %s", op)
		}
	}
}
