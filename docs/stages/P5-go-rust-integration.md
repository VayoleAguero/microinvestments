# P5 — Интеграция Go ↔ Rust (прогнозы)

> **Мастер-план:** §2 (отказоустойчивость), §6.5, §6.7, §7.1, §8.4, §8.5 (resilience), §10.1, §14 P5.
> **Зависит от:** [P2](P2-rust-calculation.md) (работающий Rust), [P3](P3-go-auth.md)/[P4](P4-goals-portfolio-transactions.md) (Go, goals)
> **Следующий этап:** [P6 — Learning + achievements](P6-learning-achievements.md)
> **Где работать:** `services/api-go/internal/calculation/`, `services/api-go/internal/projections/`, `compose.yaml`.

---

## 1. Цель этапа

`POST /api/v1/projections` в Go: проверка входа, (опционально) проверка владения `goal_id`, вызов Rust с жёстким бюджетом 2 s, строгая проверка ответа Rust, маппинг ошибок. Отказ Rust → контролируемый `503`, остальное API продолжает работать.

## 2. Файлы

| Путь | Содержание |
|---|---|
| `internal/calculation/client.go` | `Client.Calculate(ctx, Input) (Forecast, error)` |
| `internal/calculation/errors.go` | `ErrUnavailable`, `ErrBadGateway`, `*ValidationError` |
| `internal/calculation/verify.go` | проверка контракта ответа |
| `internal/calculation/client_test.go` | `httptest.Server` для всех сценариев отказа |
| `internal/projections/{handler,service}.go` | публичный маршрут |
| `internal/projections/golden_test.go` | прогон `contracts/fixtures/projection_golden.json` через Go (+ живой Rust в integration) |

## 3. HTTP-клиент

```go
transport := &http.Transport{
    DialContext:           (&net.Dialer{Timeout: 500 * time.Millisecond}).DialContext,
    ResponseHeaderTimeout: 2 * time.Second,
    MaxIdleConnsPerHost:   16,
    IdleConnTimeout:       60 * time.Second,
}
client := &http.Client{Transport: transport, Timeout: 2 * time.Second}  // общий потолок

func (c *Client) Calculate(ctx context.Context, in Input) (Forecast, error) {
    ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
    defer cancel()
    req, _ := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/internal/v1/calculate", body)
    req.Header.Set("Content-Type", "application/json")
    req.Header.Set("X-Request-ID", requestIDFrom(ctx))   // только request id, никаких user данных
    resp, err := c.http.Do(req)
    // err (timeout, refused, DNS) → ErrUnavailable
    defer resp.Body.Close()
    raw, err := io.ReadAll(io.LimitReader(resp.Body, 512<<10 + 1))
    // > 512 KiB → ErrBadGateway
    ...
}
```

**Никаких повторов** (§8.4). Тело запроса к Rust — только 4 числовых поля.

## 4. Маппинг ошибок

| Ситуация | Go → клиенту |
|---|---|
| Go-валидация не прошла | `422 VALIDATION_ERROR` (Rust не вызывается) |
| `goal_id` передан и не принадлежит пользователю | `404 NOT_FOUND` |
| Rust `422` | `422`, код из Rust (`VALIDATION_ERROR` / `OUT_OF_RANGE`), `details.field` пробросить; `request_id` — Go-шный |
| Rust `413`/иной `4xx` | `502 BAD_GATEWAY` (Go отправил то, что Rust не ждал — это баг контракта) + лог |
| Таймаут, `connection refused`, DNS | `503 CALCULATION_UNAVAILABLE`, сообщение «Расчёт временно недоступен, попробуйте позже» |
| Rust `5xx` | `503 CALCULATION_UNAVAILABLE` |
| Невалидный JSON / нарушение контракта / > 512 KiB | `502 BAD_GATEWAY` |

Сообщения клиенту не содержат текста ответа Rust, URL, стека.

## 5. Проверка ответа Rust (`verify.go`)

Строгий `DisallowUnknownFields` + проверки:

1. `months == in.Months`; эхо-поля равны отправленным (после нормализации).
2. `len(points) == months+1`; `points[i].month == i`.
3. Все деньги проходят `MoneyOut` regex; `estimated_value >= 0`.
4. `points[0].total_contributed == points[0].estimated_value == initial_amount`.
5. **Независимая сверка:** `total_contributed[m] == P0 + m*C` — Go считает в копейках сам; расхождение → 502.
6. `estimated_final_value == points[months].estimated_value`, `total_contributed == points[months].total_contributed`.

Любое нарушение → `ErrBadGateway` + лог `calculation_contract_violation` с `request_id` и именем проверки (без значений входа — хотя они не PII, держим логи компактными).

Ответ клиенту: данные Rust + `disclaimer: "Учебный сценарий, а не гарантия доходности"`.

## 6. Входные данные публичного маршрута

Тело §6.5 + опциональный `goal_id`. Если `goal_id` передан:
- проверить `SELECT 1 FROM goals WHERE id=$1 AND user_id=$2`;
- **решение по умолчанию:** явные параметры обязательны, `goal_id` используется только для проверки владения и логической привязки (не подставлять значения цели неявно). Если решите подставлять значения из цели при отсутствии полей — описать в OpenAPI.

## 7. Compose

```yaml
  api-go:
    environment:
      CALCULATION_URL: http://calculation-rust:8081
    depends_on:
      db-migrate: { condition: service_completed_successfully }
      calculation-rust: { condition: service_started }   # НЕ service_healthy: Go обязан жить без Rust
```

- У `calculation-rust` нет `ports:`, нет `env_file: .env` (Rust не должен видеть `DATABASE_URL`/`JWT_SECRET`) — задать только явные `environment`.
- `/readyz` Go: добавить информационное `components.calculation: "up"|"down"` (короткий GET `/healthz` Rust c таймаутом 300 мс), но HTTP-статус readiness определяется **только** PostgreSQL.

## 8. Тесты

**Unit (`client_test.go`, `httptest.Server`):**

| Сценарий фейкового Rust | Ожидание |
|---|---|
| корректный ответ | OK |
| `time.Sleep(3s)` | `ErrUnavailable`, длительность вызова `< 2.3s` |
| сервер закрыт (`srv.Close()` до вызова) | `ErrUnavailable` |
| `500` | `ErrUnavailable` |
| `422 {"error":{...OUT_OF_RANGE}}` | `*ValidationError` с кодом |
| `200` + `{"broken` | `ErrBadGateway` |
| `200` + 12 точек вместо 13 | `ErrBadGateway` |
| `200` + `total_contributed` не равен P0+n·C | `ErrBadGateway` |
| `200` + 1 MiB | `ErrBadGateway` |
| `200` + `estimated_final_value: 201.0` (number) | `ErrBadGateway` |

**Golden (Go):** для каждого fixture — локальная сверка `total_contributed`; в integration (с живым Rust в Compose) — полное совпадение ответа `POST /api/v1/projections` с `expect`.

**Resilience (integration, Compose):**

```bash
docker compose stop calculation-rust
time curl -sS -o /dev/null -w '%{http_code} %{time_total}\n' -X POST localhost:8080/api/v1/projections \
  -H "Authorization: Bearer $T" -H 'Content-Type: application/json' \
  -d '{"initial_amount":"1000.00","periodic_contribution":"500.00","months":12,"annual_rate_percent":"6.0000"}'
# ожидание: 503, time_total ≤ ~2.1 s (refused обычно мгновенно; для таймаута — см. ниже)
curl ... /api/v1/goals              # 200
curl ... POST /transactions         # 201
curl ... /readyz                    # 200, components.calculation=down
docker compose start calculation-rust
```

Для проверки именно таймаута (а не refused) — `docker compose pause calculation-rust` (процесс заморожен, TCP принимается ядром, ответа нет) → 503 через ~2 s; затем `unpause`.

**Отсутствие секретов у Rust:**

```bash
docker inspect $(docker compose ps -q calculation-rust) --format '{{json .Config.Env}}'
# не должно быть DATABASE_URL, JWT_SECRET, POSTGRES_*
```

## Коммиты этапа

| # | Сообщение | Содержимое | Проверка |
|---|---|---|---|
| 1 | `P5.1: HTTP-клиент расчётного сервиса с таймаутом 2 с` | `internal/calculation/{client,errors}.go` + тесты с фейковым сервером (slow, refused, 5xx, 422) | `go test ./internal/calculation/...` |
| 2 | `P5.2: проверка контракта ответа Rust` | `verify.go` + тесты (битый JSON, лишние/недостающие точки, number вместо строки, >512 KiB) | то же |
| 3 | `P5.3: маршрут POST /api/v1/projections` | `internal/projections/*`, проверка владения `goal_id`, маппинг ошибок | `go test ./...` |
| 4 | `P5.4: связка api-go и calculation-rust в compose` | `CALCULATION_URL`, `depends_on: service_started`, `components.calculation` в `/readyz`, без `env_file` у Rust | `docker compose up --build`, `docker inspect` env Rust |
| 5 | `P5.5: golden end-to-end и тесты отказа Rust` | `golden_test.go`, integration stop/pause + замеры времени | integration-тесты |
| 6 | `P5: отчёт этапа` + тег `p5-done` | STATUS, TEST_REPORT с замерами | — |

## 9. Definition of Done

- [ ] `POST /api/v1/projections` совпадает с golden-кейсами §7.3 end-to-end.
- [ ] Rust остановлен → 503 за ≤ 2 s + накладные; `pause` → 503 за ~2 s; auth/goals/transactions/learning работают.
- [ ] Malformed / неконтрактный ответ Rust → 502, без частичного успеха.
- [ ] Нет автоматических повторов; `/transactions` и `/attempts` не вызывают Rust (проверить `grep -rn calculation internal/transactions internal/learning` пусто).
- [ ] У контейнера Rust нет DB/JWT переменных и опубликованного порта.
- [ ] Замеры времени ответа (обычный и отказ) записаны в TEST_REPORT с командами.

## 10. Типичные ошибки

- `depends_on: calculation-rust: service_healthy` — Go не стартует без Rust, нарушение §2.
- `http.DefaultClient` без таймаутов.
- Проброс `resp.Body` Rust клиенту «как есть».
- `env_file: .env` у Rust-сервиса.
