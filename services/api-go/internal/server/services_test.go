package server

import (
	"context"
	"crypto/ed25519"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"microinvest/api/internal/config"
	"microinvest/api/internal/gateway"
)

// E9: каждая операция OpenAPI маршрутизируется шлюзом в сервис, который её обслуживает,
// а остальные сервисы её не обслуживают (404) — у микросервиса нет чужих маршрутов.
func TestEveryOperationServedOnlyByItsMicroservice(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	handlers := map[string]http.Handler{}
	for _, svc := range config.Microservices {
		cfg := config.Config{
			Service: svc, JWTPrivateKey: ed25519.NewKeyFromSeed([]byte(strings.Repeat("k", 32))), JWTIssuer: "i", JWTAudience: "a",
			JWTTTL: time.Minute, CalculationURL: "http://127.0.0.1:1", MarketDataURL: config.MarketDataOff,
			PassPercent: 60, AuthRatePerMin: 5, Argon2: config.Argon2Params{MemoryKiB: 1024, Time: 1, Threads: 1},
		}
		deps, err := Build(ctx, cfg, nil) // конструкторы только запоминают *sql.DB
		if err != nil {
			t.Fatal(err)
		}
		handlers[svc] = NewHandler(deps)
	}
	const id = "00000000-0000-4000-8000-000000000001"
	for _, op := range openAPIOperations(t) {
		method, path, _ := strings.Cut(op, " ")
		if path == "/healthz" || path == "/readyz" {
			continue
		}
		concrete := strings.ReplaceAll(path, "{id}", id)
		rt, ok := gateway.Lookup(concrete)
		if !ok {
			t.Errorf("%s: шлюз не маршрутизирует", op)
			continue
		}
		for svc, h := range handlers {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(method, concrete, strings.NewReader("{}"))
			req.Header.Set("Content-Type", "application/json")
			func() {
				defer func() { _ = recover() }() // nil-БД у публичных обработчиков
				h.ServeHTTP(rec, req)
			}()
			owner := svc == rt.Service
			switch {
			case owner && (rec.Code == http.StatusNotFound || rec.Code == http.StatusMethodNotAllowed):
				t.Errorf("%s: владелец %s не обслуживает (%d)", op, svc, rec.Code)
			case !owner && rec.Code != http.StatusNotFound:
				t.Errorf("%s: чужой сервис %s ответил %d, ожидался 404", op, svc, rec.Code)
			}
		}
	}
}
