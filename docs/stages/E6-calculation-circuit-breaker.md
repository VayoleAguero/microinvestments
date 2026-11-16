# E6 — Circuit breaker для вызовов Go → Rust

> **Тип:** доработка после v1.0-mvp (предложение из отчёта P9, одобрено владельцем 2026-11-16).
> **Проблема (P9):** при остановленном Rust каждый прогноз ждёт `DialTimeout` ≈ 500 мс до ответа 503; при нагрузке это занимает горутины и соединения, пропускная способность прогнозов в отказе — ~20 RPS.
> **Мастер-план:** §6.5, §8.4. Границы AGENTS.md: отказ Rust → 503 только у прогнозов; взносы и обучение Rust не вызывают.
> **Зависит от:** [P5](P5-go-rust-integration.md), [P9](P9-ci-perf-release.md).
> **Следующий этап:** [E7 — повторная приёмка](E7-reacceptance.md)
> **Где работать:** `services/api-go/internal/calculation/`, `services/api-go/internal/server/build.go`, `services/api-go/internal/health/`, `tests/e2e/`, `docs/RUNBOOK.md`, `docs/ARCHITECTURE.md`.

---

## 1. Поведение

Обёртка `calculation.Breaker` реализует тот же `Calculate`, что и `Client`:

| Состояние | Поведение | Переход |
|---|---|---|
| **closed** | вызовы идут в Rust | `FailureThreshold = 5` подряд `ErrUnavailable` → **open** |
| **open** | сразу `ErrUnavailable` (причина `circuit_open`), Rust не вызывается | через `OpenDuration = 5 s` → **half-open** |
| **half-open** | пропускается **один** пробный вызов, остальные — сразу `ErrUnavailable` | успех → **closed**; `ErrUnavailable` → **open** заново |

- Отказом считается только `ErrUnavailable` (тайм-аут, отказ соединения, 5xx). `ValidationError` (422) и `ErrBadGateway` (502) — ответы живого сервиса: счётчик сбрасывают.
- Отмена контекста клиентом (`context.Canceled` от входящего запроса) — не отказ Rust и в счётчик не идёт.
- Часы инъецируются (`now func() time.Time`); никаких `sleep` в unit-тестах.
- Логи: переходы состояний — одна строка `level=WARN msg=calculation_circuit state=open|half_open|closed` без данных пользователя.
- `/readyz` Go не меняется (Rust — информационно).

## 2. Тесты

Unit (`breaker_test.go`): 4 отказа → ещё closed; 5-й → open, 6-й вызов не доходит до фейка; через 5 s один пробный; успех закрывает; отказ пробного снова открывает; 422/502 сбрасывают счётчик; конкурентно в half-open до Rust доходит ровно 1 вызов (`-race`).

E2E (`tests/e2e/outage_test.go`): Rust остановлен → первые ответы 503 ≤ 2 s; после 5 отказов следующий прогноз → 503 быстрее 100 мс; Rust запущен → не позже чем через `OpenDuration` + 1 вызов прогноз снова 200.

## Коммиты этапа

| # | Сообщение | Содержимое |
|---|---|---|
| 1 | `E6.1: circuit breaker вызовов Rust` | `calculation/breaker.go` + unit-тесты, подключение в `server/build.go` |
| 2 | `E6.2: e2e отказа Rust с circuit breaker и RUNBOOK` | `tests/e2e`, RUNBOOK, ARCHITECTURE |
| 3 | `E6: отчёт этапа` + тег `e6-done` | STATUS, TEST_REPORT |

## Definition of Done

- [ ] Unit-тесты breaker под `-race` → 0; `make test-integration` → 0.
- [ ] `make test-e2e-docker` → 0, включая быстрый 503 и восстановление.
- [ ] Взносы и обучение при открытом breaker работают (существующий e2e).
