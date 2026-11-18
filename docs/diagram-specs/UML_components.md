# UML — диаграмма компонентов

Сверено: 2026-11-16 (E7, после E4–E6). Основание:

- `compose.yaml`;
- `services/api-go/internal/server/{router,build}.go`;
- `services/calculation-rust/src/api.rs`;
- `mobile/lib/core/network/*`.

## Узлы и компоненты

| Компонент | Технология | Узел (контейнер Compose) | Состояние |
|---|---|---|---|
| **Mobile App** | Flutter 3.47.9, Riverpod, go_router, dio | устройство или эмулятор Android | токен в `flutter_secure_storage`, тема на устройстве |
| **Go API** | Go 1.27.4, `net/http`, pgx | `api-go` (distroless) | stateless; состояние в PostgreSQL |
| **Calculation Service** | Rust 1.99.1, axum, `rust_decimal` | `calculation-rust` (distroless `cc-debian12`) | stateless, без БД, токенов и PII |
| **Database** | PostgreSQL 16.15 | `postgres`, том `pgdata` | все данные |
| **DB Migrator** | golang-migrate v4.18.3 + psql | `db-migrate` (одноразовый job) | применяет миграции и seed курса и завершается |

### Внутренние компоненты Go API

Пакеты `services/api-go/internal`:

| Компонент | Пакет | Зависит от |
|---|---|---|
| HTTP Pipeline | `server` (маршрутизация), `httpx` (RequestID → Recover → Logging → SecurityHeaders, ошибки, строгий JSON) | — |
| Auth | `auth` (регистрация, вход, JWT, `RequireAuth`, rate limit, Argon2id) | Users Repository |
| Users | `users`, `repository/users.go` | Database |
| Goals | `goals` | Database |
| Portfolio | `portfolios` | Database |
| Contributions | `transactions` | Database |
| Projections | `projections` | Circuit Breaker, Goals (проверка владения) |
| **Circuit Breaker** | `calculation/breaker.go` (E6: open после 5 отказов подряд на 5 s, затем один пробный вызов; состояние в памяти процесса) | Calc Client |
| **Calc Client** | `calculation` (HTTP-клиент, таймаут 2 s, `verify.go`) | интерфейс `/internal/v1` Rust |
| Learning | `learning` (каталог курсов, курс, уроки, оценка, попытки; цепочка уроков внутри курса) | Database, Achievements |
| Achievements | `achievements` | Database |
| Health | `health` (`/healthz`, `/readyz`) | Database, Calc Client напрямую, минуя breaker (информационно) |

## Интерфейсы и порты

| Интерфейс | Предоставляет | Использует | Протокол | Порт |
|---|---|---|---|---|
| `REST /api/v1` (публичный, `contracts/openapi.yaml`) | Go API | Mobile App | HTTP/JSON, Bearer JWT | `8080`, опубликован на хосте (`ports: 8080:8080`) |
| `Health` (`/healthz`, `/readyz`) | Go API | Docker healthcheck, оператор | HTTP | `8080` |
| `REST /internal/v1/calculate` и `/healthz` (`contracts/calculation-openapi.yaml`) | Calculation Service | Calc Client (Go) | HTTP/JSON, без токена и PII; передаётся только `X-Request-ID` | `8081`, только `expose` внутри сети Compose |
| `SQL` | Database | Go API, DB Migrator | PostgreSQL wire protocol | `5432` внутри сети (`make up-dev` дополнительно публикует `127.0.0.1:5432`) |

## Границы

- **Внешняя граница:** снаружи доступен только порт 8080 Go API. Это проверяет `TestNFR05_RustNotPublished`.
- **Граница доверия:** Mobile App ↔ Go API. Все данные клиента валидируются заново, `user_id` берётся только из JWT.
- **Граница Go ↔ Rust** ([ADR-001](../adr/001-service-boundary.md)):
  - Rust получает только 4 числовых поля и `X-Request-ID`;
  - Go проверяет ответ Rust;
  - отказ Rust → 503 только у прогнозов.
- Mobile App не обращается к Rust и PostgreSQL напрямую.

## Порядок запуска

`depends_on` в `compose.yaml`:

1. `postgres` (healthy).
2. `db-migrate` (`service_completed_successfully`).
3. `calculation-rust` (`service_started`).
4. `api-go`.
