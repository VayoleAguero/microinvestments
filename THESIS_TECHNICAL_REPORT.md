# Технический отчёт по проекту MicroInvest Edu

**Назначение отчёта:** исходные материалы для второй (проектирование и реализация) и третьей (тестирование и результаты) глав бакалаврской ВКР.
**Объект аудита:** репозиторий `microinvestments`, ветка `main`. Первичный аудит — коммит `806b6d3` (2026-11-19, тег `e8-done`). **Редакция 2 (2026-11-20)** — после этапа E9 «Go-часть на микросервисах и усиление безопасности» (коммиты `86207fa`…`d98aa88`, тег `e9-done`).
**Даты аудита:** 2026-11-19 (первичный), 2026-11-20 (редакция 2).
**Метод:** чтение исходного кода, миграций, конфигураций и контрактов, а также запуск всех тестов, которые можно выполнить на машине аудита (раздел 11). При первичном аудите проект не изменялся. В редакции 2 разделы 2, 3, 4.1, 6.1, 9, 10, 11, 13.3–13.5, 14 и 15 приведены в соответствие с кодом после E9, а все внесённые в E9 изменения перечислены в **разделе 16**. Временные логи прогонов не входят в Git.

**Обозначения достоверности**

| Метка | Значение |
|---|---|
| **[Ф]** | Факт: подтверждён исходным кодом или конфигурацией, указан путь и строки |
| **[П]** | Проверено: результат запуска команды во время аудита 2026-11-19 |
| **[Д]** | Взято из документа проекта (`docs/*`): замер или прогон прошлых дат, при аудите не повторялся |
| **[Пр]** | Предположение или оценка автора отчёта |

Пути даны относительно корня репозитория. Номера строк соответствуют коммиту `806b6d3`, кроме файлов, созданных или изменённых в E9 (разделы 2, 9, 10, 16): для них строки указаны по коммиту `d98aa88`.

---

## 1. Общее описание системы

### 1.1. Назначение

MicroInvest Edu — учебный симулятор микроинвестиций с элементами геймификации. **[Ф]**
- Реальных денег, брокеров и платёжных операций в системе нет. Все суммы виртуальные: ограничение `vt_operation_type CHECK (operation_type IN ('CONTRIBUTION'))` в `db/migrations/000001_init.up.sql:79`; дисклеймер возвращает API портфеля (`contracts/examples/portfolio.response.200.json`).
- Цель — научить пользователя:
  - регулярно откладывать небольшие суммы под цель;
  - понимать сложный процент и инструменты рынка;
  - распределять накопления по классам активов;
  - проходить учебные курсы с тестами и получать за них достижения.

### 1.2. Реализованные функции (по коду)

| № | Функция | Где реализована | Метка |
|---|---|---|---|
| 1 | Регистрация и вход по email и паролю, JWT | `services/api-go/internal/auth/*` | [Ф] |
| 2 | Финансовые цели: создание, список, просмотр, изменение | `services/api-go/internal/goals/*` | [Ф] |
| 3 | Учебный портфель (один на пользователя, создаётся при регистрации), итог взносов | `internal/portfolios/*`, `internal/auth/service.go` | [Ф] |
| 4 | Виртуальные взносы с идемпотентностью (`Idempotency-Key`), история операций | `internal/transactions/*` | [Ф] |
| 5 | Расчётный сценарий роста накоплений (сложный процент), считается отдельным сервисом на Rust | `internal/projections`, `internal/calculation`, `services/calculation-rust` | [Ф] |
| 6 | Три учебных курса: 12 разделов, 45 уроков, карточки и тесты | `db/content/course/*.json` → `db/seeds/001_learning.sql`, `internal/learning/*` | [Ф] |
| 7 | Серверная проверка тестов, последовательное открытие уроков, разбор ответов | `internal/learning/grading.go`, `service.go` | [Ф] |
| 8 | Достижения: 18 определений, выдаются только за обучение | `internal/achievements/service.go`, seed | [Ф] |
| 9 | «Куда вложить»: модельный план распределения по сроку цели и риск-профилю | `internal/ideas/ideas.go`, `handler.go` | [Ф] |
| 10 | Подбор конкретных бумаг Московской биржи на сумму накоплений с диверсификацией | `internal/ideas/purchase.go`, `internal/market/moex.go` | [Ф] |
| 11 | Мобильный клиент Flutter: 18 экранов, светлая и тёмная темы | `mobile/lib/**` | [Ф] |

### 1.3. Пользовательские сценарии

1. Регистрация → онбординг → главная. Портфель создаётся автоматически.
2. Создание цели (сумма, ежемесячный взнос, срок) → виртуальный взнос → рост итога портфеля и прогресса цели.
3. Расчётный сценарий: начальная сумма, ежемесячный взнос, срок, условная ставка → график и таблица.
4. «Куда вложить»:
   - выбор цели и риск-профиля → модельный план с ориентиром доходности;
   - подбор бумаг Мосбиржи на текущие накопления (тикеры, лоты, цены);
   - кнопка «Рассчитать рост» передаёт ставку плана, цель и накопления в расчётный сценарий.
5. Обучение: выбор курса → урок (карточки) → тест → результат с разбором ответов и новыми достижениями → следующий урок открывается.
6. Профиль: почта, тема оформления, выход.

### 1.4. Ограничения (подтверждённые)

- Денежные операции только одного типа — `CONTRIBUTION`. Снятия, продажи и «покупки» бумаг внутри приложения нет: подбор бумаг носит рекомендательный характер. **[Ф]** `000001_init.up.sql:79`, `internal/ideas/purchase.go`.
- Таблицы `instruments` и `positions` созданы (`000001_init.up.sql:49–66`), но кодом Go **не используются**. **[Ф]** Поиск по `services/api-go` не находит SQL-обращений к ним.
- Нет refresh-токена, серверного выхода, восстановления пароля и удаления аккаунта. **[Ф]** `docs/SECURITY.md:84–92`; в `internal/` нет обработчиков для этого.
- Серверная часть не терминирует TLS. HTTPS требуется только release-сборкой клиента. **[Ф]** `mobile/lib/core/config/app_config.dart:34–35`.
- Минимальная версия Android — 7.0 (API 24), по умолчанию Flutter. **[Ф]** `mobile/android/app/build.gradle.kts`.
- iOS-платформа добавлена (`mobile/ios/`), но не собиралась: на Windows нет Xcode. **[Ф]**

### 1.5. Степень готовности

- Этапы P0–P10 и доработки E1–E6, E8, E9 закрыты тегами (`git tag`: `p0-done` … `p10-done`, `v1.0-mvp`, `e1-done` … `e6-done`, `e8-done`, `e9-done`). **[Ф]**
- Этап E7 «Повторная приёмка v1.1» имеет статус NOT STARTED (`docs/IMPLEMENTATION_STATUS.md`, таблица этапов). **[Ф]**
- Автоматические проверки на 2026-11-19 и после E9 на 2026-11-20 (включая Docker-стенд микросервисов) зелёные (раздел 11). **[П]**
- Не выполнены: интеграционный сценарий Flutter на устройстве, сборка iOS, CI на сервере. **[П]**

---

## 2. Архитектура

### 2.1. Компоненты

| Компонент | Язык / фреймворк | Ответственность | Порт | Источник |
|---|---|---|---|---|
| Мобильный клиент | Dart 3, Flutter 3.47.9; Riverpod 3, go_router 18, dio 5, flutter_secure_storage 11 | UI, хранение JWT, вызовы только Go API | — | `mobile/pubspec.yaml` |
| **gateway** — API-шлюз (E9) | Go 1.27.4, `net/http`, `httputil.ReverseProxy` | Единственный вход: маршрутизация `/api/v1/*` в сервис-владелец, ранняя проверка JWT (только открытым ключом), лимит запросов на IP, лимит тела, отказ «грязным» путям, удаление `X-Internal-*` клиента, HMAC-подпись запроса ключом сервиса, агрегированный `/readyz`. БД нет | 8080 (единственный публикуемый) | `internal/gateway/*`, `cmd/gateway`, `compose.yaml` (сервис `gateway`) |
| **auth-service** (E9) | Go, pgx/v5 (`database/sql`), golang-jwt/v5 (EdDSA), x/crypto (argon2) | Регистрация (пользователь + портфель в одной транзакции), вход, лимит попыток, `GET /me`; единственный, кто выпускает JWT | 8080 внутри сети `services` | `cmd/auth-service`, `internal/{auth,users,repository}` |
| **portfolio-service** (E9) | Go | Цели, портфели, идемпотентные взносы, «Куда вложить» и подбор бумаг; единственный, кто ходит в MOEX ISS | 8080 внутри сети | `cmd/portfolio-service`, `internal/{goals,portfolios,transactions,ideas,market}` |
| **projection-service** (E9) | Go | Прогнозы: проверка владения `goal_id`, вызов Rust через circuit breaker, проверка ответа; единственный, кто видит Rust | 8080 внутри сети | `cmd/projection-service`, `internal/{projections,calculation}` |
| **learning-service** (E9) | Go | Курсы, уроки, попытки тестов, выдача достижений в той же транзакции | 8080 внутри сети | `cmd/learning-service`, `internal/{learning,achievements}` |
| **calculation-rust** — расчётный сервис | Rust 1.99.1, axum 0.8, tokio, rust_decimal | Детерминированный расчёт прогноза; stateless, без БД, токенов и PII | 8081 (только в сети `calc`) | `services/calculation-rust/Cargo.toml:16–27`, `compose.yaml` |
| **PostgreSQL 16.15** | — | Хранение пользователей, целей, операций, контента, попыток, достижений; отдельная роль на каждый сервис (E9) | 5432 (только в сети `data`) | `compose.yaml`, `db/scripts/service_roles.sql` |
| **db-migrate** | golang-migrate v4.18.3 + psql | Миграции, seed учебного контента, создание и проверка ролей сервисов при старте | — | `db/Dockerfile`, `db/scripts/migrate.sh` |
| **MOEX ISS** (внешний) | HTTP/JSON, открытые данные без токена | Котировки акций, фондов, ОФЗ и веса индекса для подбора бумаг | HTTPS | `internal/market/moex.go:1–31`, ADR `docs/adr/003-*` |

Архитектурный стиль (после E9): **микросервисы** — API-шлюз, четыре Go-сервиса, разделённые по владению данными и внешним зависимостям, stateless-сервис расчётов на Rust и общая PostgreSQL с отдельной ролью на сервис; клиент работает только со шлюзом. **[Ф]** До E9 Go-часть была одним процессом `api-go`. Решение и рассмотренные альтернативы (монолит; БД на сервис с сагами; сервис-меш) — `docs/adr/004-go-microservices.md`. Граница закреплена в `docs/adr/001-service-boundary.md`, ADR-004 и `AGENTS.md`:
- Flutter обращается только к шлюзу (публичный контракт `contracts/openapi.yaml` при разбиении не изменился).
- Микросервис принимает `/api/*` только с подписью шлюза; сервисы не вызывают друг друга.
- Rust не хранит состояния и не имеет доступа к БД, токенам и PII.
- Транзакциями и авторизацией владеет Go: общая БД сохранена именно для того, чтобы регистрация с портфелем, взнос и попытка теста с достижениями оставались атомарными транзакциями PostgreSQL без распределённых транзакций.

### 2.2. Взаимодействие и протоколы

```
                         сеть edge                 сеть services (internal)
Flutter ──HTTP(S) JSON, Bearer JWT──► gateway ──HTTP + X-Internal-Signature (HMAC, ключ на сервис)──┐
                                                                                                    │
     ┌───────────────────────┬─────────────────────────┬───────────────────────────┬───────────────┘
     ▼                       ▼                         ▼                           ▼
auth-service        portfolio-service          projection-service          learning-service
     │                 │          │ сеть egress      │         │ сеть calc (internal)   │
     │                 │          └──HTTPS──► iss.moex.com     └──HTTP POST /internal/v1/calculate──► calculation-rust
     │                 │                         │               (таймаут 2 s, circuit breaker)       │
     └─────────────────┴───── SQL, своя роль ────┴───────────────► PostgreSQL ◄──────────────────────┘
                                 сеть data (internal)
```

- **Клиент → шлюз:** REST/JSON, `Authorization: Bearer <JWT>`, `X-Request-ID`, для взносов и попыток — `Idempotency-Key`. **[Ф]** `mobile/lib/core/network/api_client.dart:19–60`.
- **Шлюз → сервис (E9):** маршрут выбирается по таблице `internal/gateway/routes.go:28–45` (самый длинный префикс). Шлюз читает тело (≤ 64 КиБ), удаляет входящие `X-Internal-*`, выставляет `X-Request-ID` и подписывает запрос (`internal/gateway/gateway.go:196–245`, `internal/svcauth/svcauth.go:102–113`). Сервис проверяет подпись, время (±30 s), тело и одноразовый nonce (`svcauth.go:123–209`), затем повторно проверяет JWT. Тайм-ауты шлюза: соединение 1 s, заголовки ответа 10 s (`gateway.go:29–33`).
- **projection-service → Rust:** `POST /internal/v1/calculate` (`services/calculation-rust/src/api.rs:33–38`), контракт `contracts/calculation-openapi.yaml`. Клиент Go `internal/calculation/client.go`:
  - общий таймаут 2 s, установка соединения 500 ms (строки 21–28);
  - ответ Rust проверяется по 7 инвариантам (`internal/calculation/verify.go:1–12`);
  - circuit breaker: 5 отказов подряд → 5 s мгновенных 503 (`internal/calculation/breaker.go:17–19`).
- **portfolio-service → MOEX ISS:** три запроса за один снимок рынка (`internal/market/moex.go`):
  - веса индекса — `/statistics/engines/stock/markets/index/analytics/IMOEX.json` (строка 220);
  - акции и фонды — `/engines/stock/markets/shares/boards/TQBR/securities.json` (строка 249);
  - ОФЗ — `/engines/stock/markets/bonds/boards/TQOB/securities.json` (строка 292).

  Кэш `TTL = 10 мин`, устаревшие данные отдаются до `MaxStale = 24 ч` (строки 30–31).
- **Сервисы → PostgreSQL:** `database/sql` с драйвером pgx, транзакции через `repository.WithTx` (`internal/repository/db.go`); каждый сервис подключается своей ролью (`svc_auth`, `svc_portfolio`, `svc_projection`, `svc_learning`) с правами только на свои таблицы (раздел 9.3).

### 2.3. Обработка ошибок и отказов

**Единый формат ошибки [Ф].** Поля: `{"error":{"code","message","details":{"field"},"request_id"}}` (`contracts/examples/error.validation.422.json`). Сервисы возвращают `apperr.Error` с категорией `Kind` (`internal/apperr/apperr.go:10–28`), а HTTP-слой переводит её в статус и код (`internal/httpx/errors.go:27–58`):

| Kind | HTTP | code |
|---|---|---|
| Validation / OutOfRange | 422 | `VALIDATION_ERROR` / `OUT_OF_RANGE` |
| MalformedJSON | 400 | `VALIDATION_ERROR` |
| Unauthenticated | 401 (+`WWW-Authenticate`) | `UNAUTHENTICATED` |
| Forbidden | 403 | `FORBIDDEN` |
| NotFound (в т. ч. чужой ресурс) | 404 | `NOT_FOUND` |
| Conflict / IdempotencyConflict / ModuleLocked | 409 | `CONFLICT` / `IDEMPOTENCY_CONFLICT` / `MODULE_LOCKED` |
| RateLimited | 429 (+`Retry-After`) | `RATE_LIMITED` |
| PayloadTooLarge | 413 | `PAYLOAD_TOO_LARGE` |
| CalculationUnavailable | 503 | `CALCULATION_UNAVAILABLE` |
| MarketUnavailable | 503 | `MARKET_DATA_UNAVAILABLE` |
| BadGateway | 502 | `BAD_GATEWAY` |
| ServiceUnavailable (E9) — сервис за шлюзом не отвечает | 503 | `SERVICE_UNAVAILABLE` |
| Forbidden от `svcauth` (E9) — запрос в обход шлюза, без подписи, изменён или повторён | 403 | `FORBIDDEN` |
| прочее | 500 | `INTERNAL` |

**Изоляция отказов [Ф].**
- Отказ Rust затрагивает только `POST /projections` (503).
- Отказ MOEX затрагивает только `GET /investment-ideas/purchase` (503).
- Взносы, попытки тестов и модельный план (`/investment-ideas`) не зависят ни от Rust, ни от биржи.
- (E9) Отказ любого микросервиса даёт `503 SERVICE_UNAVAILABLE` только его маршрутам (`gateway.go:259–278`); остальные сервисы продолжают работать. Шлюз стартует, даже если сервисы ещё не готовы (`depends_on: service_started` в `compose.yaml`).

Подтверждено тестами e2e `TestNFR05_RustStopped`, `TestNFR05_RustTimeout`, `TestE6_CircuitBreaker` **[П]**, тестом `TestPurchaseHandler*` пакета `ideas` **[П]** и тестами шлюза `internal/gateway/gateway_test.go` (недоступный сервис → 503) **[П]**.

**Готовность [Ф].** `GET /readyz` шлюза (`gateway.go:281–318`) параллельно опрашивает `/readyz` четырёх сервисов (тайм-аут 1,5 s):
- `ready` (200) — только если готовы все; иначе 503;
- поля прежнего монолита сохранены: `components.postgres` — `up`, если БД видят все сервисы; `components.calculation` — по данным projection-service, информационно;
- добавлены `components.auth-service`, `portfolio-service`, `projection-service`, `learning-service`.

Каждый сервис отвечает на свой `/readyz` так же, как прежний монолит (`internal/health/health.go:32–52`): 503 при недоступности PostgreSQL, статус Rust — только информационно.

**Паники [Ф].** `RecoverMiddleware` пишет стек в лог и отвечает 500 (`internal/httpx/middleware.go:47–48`). Цепочка middleware шлюза: RequestID → Recover → Logging → SecurityHeaders → sanitize → rateLimit (`gateway.go:119–126`); сервиса: RequestID → Recover → Logging → SecurityHeaders, а проверка подписи `svcauth` оборачивает каждый маршрут, кроме `/healthz` и `/readyz` (`internal/server/router.go:37–48`).

---

## 3. Структура проекта

Всего в Git 519 файлов, 146 коммитов на 2026-11-19 и 538 файлов, 153 коммита после E9 **[П]** (`git ls-files | wc -l`, `git log --oneline | wc -l`). Объём исходного кода без тестов (на 2026-11-19) **[П]**:

| Часть | Строк |
|---|---|
| Go API | 8 031 (после E9 — 9 045; из них шлюз, `svcauth`, `svcrun` и SQL ролей — 1 615 строк вместе с тестами) |
| Rust | 845 |
| Flutter `lib` | 8 659 |
| SQL (миграции, seed, скрипты) | 1 915 |
| Тесты (Go, Dart, Rust, e2e, contract) | 11 164 |

```
.
├── AGENTS.md, AGENT_IMPLEMENTATION_PLAN_*.md   # правила и мастер-план разработки
├── README.md, OVERVIEW.md                      # запуск и обзор
├── Makefile                                    # единые команды: up/down/lint/test/test-integration/smoke/acceptance/load-test
├── compose.yaml / compose.test.yaml / compose.dev.yaml
├── .env.example                                # шаблон переменных (без секретов)
├── run.sh, run.cmd, run-lite.cmd               # запуск без Docker (стенд + эмулятор/телефон)
├── contracts/
│   ├── openapi.yaml                            # публичный API Go (OpenAPI 3)
│   ├── calculation-openapi.yaml                # внутренний API Rust
│   ├── examples/*.json                         # примеры запросов/ответов
│   └── fixtures/                               # golden-прогнозы, ключ ответов тестов
├── db/
│   ├── migrations/000001…000005_*.sql          # схема (up/down)
│   ├── content/course/*.json                   # исходный контент курсов (12 разделов)
│   ├── seeds/001_learning.sql                  # сгенерированный seed (coursegen)
│   └── scripts/assert_seed.sql, assert_constraints.sql, migrate.sh,
│       service_roles.sql, assert_service_roles.sql # роли сервисов с минимальными правами (E9)
├── services/
│   ├── api-go/
│   │   ├── cmd/{gateway,auth-service,portfolio-service,projection-service,learning-service}/main.go
│   │   │                                       # 5 процессов (E9); до E9 — один cmd/api
│   │   ├── cmd/jwtkeygen/main.go               # генерация пары ключей Ed25519 для JWT (E9)
│   │   ├── cmd/coursegen/main.go               # генератор seed из JSON-контента
│   │   └── internal/
│   │       ├── gateway/{gateway.go,routes.go,ratelimit.go} # API-шлюз (E9)
│   │       ├── svcauth/                        # HMAC-подпись «шлюз → сервис», nonce (E9)
│   │       ├── svcrun/                         # общий запуск процесса: конфиг, логи, БД, graceful shutdown (E9)
│   │       ├── server/{router.go,build.go}     # маршруты и сборка зависимостей конкретного сервиса
│   │       ├── httpx/                          # JSON, ошибки, пагинация, middleware
│   │       ├── apperr/                         # категории ошибок
│   │       ├── config/                         # переменные окружения и их проверка
│   │       ├── auth/                           # Argon2id, JWT, лимитер, middleware, регистрация/вход
│   │       ├── users/                          # GET /me
│   │       ├── goals/                          # цели
│   │       ├── portfolios/                     # портфели
│   │       ├── transactions/                   # идемпотентные взносы
│   │       ├── money/                          # деньги в копейках (int64)
│   │       ├── calculation/                    # клиент Rust, проверка ответа, breaker, ставка
│   │       ├── projections/                    # POST /projections
│   │       ├── learning/                       # курсы, уроки, тесты, попытки
│   │       ├── achievements/                   # правила и выдача достижений
│   │       ├── ideas/                          # «Куда вложить»: план и подбор бумаг
│   │       ├── market/                         # клиент MOEX ISS
│   │       ├── health/, repository/, testutil/
│   ├── calculation-rust/
│   │   ├── src/{main.rs,api.rs,forecast.rs,validation.rs,model.rs,error.rs,lib.rs}
│   │   └── tests/{golden.rs,http_api.rs,properties.rs}
├── mobile/
│   ├── lib/
│   │   ├── main.dart, app.dart
│   │   ├── core/{config,money,network,router,storage,theme,widgets}/
│   │   └── features/{auth,dashboard,goals,portfolio,projection,invest,learning,achievements,profile}/
│   │       └── {data,application,presentation}/  # репозиторий → контроллер/провайдер → экран
│   ├── test/ (25 файлов тестов), integration_test/app_flow_test.dart
│   ├── android/, ios/
│   └── tool/screenshot_data.sh
├── tests/{e2e,contract}/                       # e2e против стенда, контрактные тесты
├── scripts/                                    # smoke, acceptance, нагрузка k6, локальный стенд, проверка секретов
├── .github/workflows/ci.yml                    # CI: 9 заданий
└── docs/                                       # архитектура, безопасность, тест-отчёт, дизайн, ADR, диаграммы, скриншоты
```

Ключевые файлы:

| Файл | Назначение |
|---|---|
| `services/api-go/internal/gateway/routes.go:28–45` | Таблица маршрутизации шлюза: путь → сервис-владелец (E9) |
| `services/api-go/internal/svcauth/svcauth.go` | Подпись и проверка межсервисных запросов (E9) |
| `services/api-go/internal/server/router.go:39–107` | Маршруты сервиса и цепочка middleware |
| `services/api-go/internal/server/build.go` | Сборка обработчиков конкретного сервиса: только его маршруты и зависимости (хэшер и лимитеры — auth; MOEX — portfolio; Rust и breaker — projection) |
| `services/api-go/internal/transactions/repository.go:90–172` | Транзакция идемпотентного взноса |
| `services/api-go/internal/learning/attempts.go:113–170` | Транзакция попытки теста и выдачи достижений |
| `services/api-go/internal/achievements/service.go:21–162` | Правила достижений |
| `services/api-go/internal/ideas/purchase.go:116–258` | Алгоритм подбора бумаг |
| `services/calculation-rust/src/forecast.rs:1–85` | Формула прогноза и округление |
| `mobile/lib/core/router/router.dart:18–60` | Защита маршрутов по сессии |
| `mobile/lib/core/network/api_client.dart` | HTTP-клиент, токен, 401 → выход |
| `mobile/lib/features/portfolio/application/contribution_controller.dart` | Состояния взноса и повтор с тем же ключом |

---

## 4. Функциональные возможности

### 4.1. Регистрация и авторизация [Ф]

**Регистрация.** `POST /api/v1/auth/register` (`internal/auth/handler.go:51`).
1. Email нормализуется: обрезка пробелов, нижний регистр, не длиннее 254 байт, без пробелов и `<>"`, есть `@` и точка в домене (`internal/auth/validate.go:18–33`).
2. Пароль: от 10 до 128 символов (кодовых точек UTF-8), не только пробелы (`validate.go:35–48`).
3. Пароль хэшируется Argon2id (раздел 9).
4. В одной транзакции создаются пользователь и его учебный портфель «Учебный портфель», RUB.
5. В ответе 201 — `user`, `access_token`, `token_type: "Bearer"`, `expires_in: 900` (`contracts/examples/register.response.201.json`).

**Вход.** `POST /api/v1/auth/login` (`handler.go:66`).
- Неверная пара email/пароль → 401 «Неверный email или пароль» (`service.go:43`).
- Для несуществующего email выполняется фиктивная проверка `VerifyDummy`, чтобы время ответа не выдавало наличие аккаунта (`service.go:87`).

**Ограничение частоты.** Окно 1 минута:
- `RATE_LIMIT_AUTH_PER_MIN` (по умолчанию 5) попыток на пару «действие + IP + email»;
- в 10 раз больше — на «действие + IP» (`server/build.go:36–37`, `auth/service.go:111–124`).

Попытка учитывается до валидации и хэширования. При превышении — 429 с `Retry-After`. После E9 IP клиента auth-service получает от шлюза в подписанном заголовке `X-Internal-Client-Ip` (подделать его клиент не может — шлюз удаляет входящие `X-Internal-*`). Дополнительно шлюз ограничивает все запросы с одного IP: token bucket 50 запросов/с, всплеск 100 (`internal/gateway/ratelimit.go`).

**Защищённые маршруты.** `RequireAuth` (`internal/auth/middleware.go:13–30`):
- проверяет `Authorization: Bearer`;
- принимает только подпись EdDSA (Ed25519; до E9.7 — HS256) и проверяет `iss`, `aud`, `exp` с допуском 30 s (`internal/auth/jwt.go:72–101`);
- (E9) проверка выполняется дважды: на шлюзе (запрос без валидного токена не доходит до сервиса) и в сервисе. Шлюз и сервисы, кроме auth-service, имеют только открытый ключ (`NewTokenVerifier`, `jwt.go:35`) и выпускать токены не могут;
- кладёт `user_id` (claim `sub`) в контекст.

`user_id` берётся только из токена: ни один обработчик не читает его из тела или query.

**Профиль.** `GET /api/v1/me` (`internal/users/handler.go:37`) отдаёт `id`, `email`, `created_at`.

### 4.2. Финансовые цели [Ф]

Пакет `internal/goals`. Маршруты (`router.go:60–65`): `POST /goals`, `GET /goals` (пагинация), `GET /goals/{id}`, `PATCH /goals/{id}` (частичное обновление). Удаления нет.

Поля цели:

| Поле | Ограничение | Где проверяется |
|---|---|---|
| `title` | 1–100 символов, не пустое | `000001_init.up.sql:22,28` и сервис |
| `target_amount` | 1,00 … 1 000 000 000,00 | `:29`, `money.go:21–22` |
| `contribution_amount` | 0,01 … 1 000 000,00 | `:30` |
| `period_months` | 1 … 600 | `:31` |

Чужая или несуществующая цель → 404: все запросы фильтруют по `user_id`.

### 4.3. Портфель и виртуальные операции [Ф]

**Портфель.** `GET /portfolios`, `GET /portfolios/{id}` (`internal/portfolios/handler.go:56,80`). Возвращаются `total_contributed` (сумма взносов) и `transaction_count`, а также дисклеймер «Все суммы и операции виртуальные».

**Взносы.** `POST /portfolios/{id}/transactions` (`internal/transactions/handler.go:78`).
- Тело: `{"amount":"1500.00","operation_type":"CONTRIBUTION"}`.
- Заголовок `Idempotency-Key` (UUID) обязателен.
- Новый взнос → 201; повтор с тем же ключом и тем же телом → 200 с прежней операцией; тот же ключ с другим телом → 409 `IDEMPOTENCY_CONFLICT` (`handler.go:76–117`).

Подробности — в разделе 7.4.

**История.** `GET /portfolios/{id}/transactions`: сортировка `created_at DESC, id DESC`, индекс `vt_portfolio_created_idx` (`000001_init.up.sql:86`).

### 4.4. Финансовые расчёты (прогноз) [Ф]

`POST /api/v1/projections` (`internal/projections/handler.go:47`). Входные поля:

| Поле | Диапазон |
|---|---|
| `initial_amount` | 0 … 1 000 000 000,00 |
| `periodic_contribution` | 0 … 1 000 000,00 |
| `months` | 1 … 600 |
| `annual_rate_percent` | −50 … 50, до 4 знаков после запятой |

Проверки выполняются и в Go (`internal/projections/service.go:85–100`), и в Rust (`src/validation.rs:13–19`). Расчёт делает Rust (раздел 7.2), Go проверяет ответ. В ответе — помесячные точки, итог и дисклеймер «Учебный сценарий, а не гарантия доходности».

### 4.5. Образовательные задания [Ф]

**Контент.** Курсы, разделы, уроки, карточки и вопросы хранятся в БД. Источник — `db/content/course/*.json`; генератор `services/api-go/cmd/coursegen/main.go` превращает его в seed:

| Курс (slug) | Разделов | Уроков |
|---|---|---|
| `financial-literacy` | 5 | 17 |
| `investing-masters` | 4 | 16 |
| `investing-practice` | 3 | 12 |
| Всего | 12 | 45 |

Счёт проверяется тестом `TestCourseShape` **[П]**. Генератор запрещает рекламные призывы («купите» и т. п.).

**API** (`internal/learning/handler.go`):

| Маршрут | Назначение |
|---|---|
| `GET /learning/courses` (строка 215) | Каталог курсов с прогрессом |
| `GET /learning/course?course_id=` (187) | Разделы и уроки курса со статусами `locked` / `available` / `passed` |
| `GET /learning/modules` (25) | Список уроков |
| `GET /learning/modules/{id}` (45) | Урок: карточки и вопросы **без** признака верного ответа |
| `POST /learning/modules/{id}/attempts` (95) | Сдача теста |
| `GET /learning/progress` (235) | Общий прогресс |

**Правила.**
- Уроки открываются последовательно внутри курса. Попытка по закрытому уроку → 409 `MODULE_LOCKED` (`internal/learning/service.go:72–91`).
- Тест считается сданным при `score·100 ≥ total·PASS_PERCENT`, по умолчанию 60 % (`grading.go:129–130`, `config.go:91`).
- Отвечать нужно на все вопросы. Вопрос или вариант не из этого урока → 422 с указанием поля (`grading.go:102–127`).
- Пояснения к ответам выдаются только после сдачи.

### 4.6. Достижения [Ф]

18 определений в `achievement_definitions` (seed `db/seeds/001_learning.sql:15–35`):

| Группа | Правило | Коды |
|---|---|---|
| За число уникальных пройденных уроков (`LESSONS_PASSED_COUNT`) | ≥ 1, ≥ 3, ≥ 9 (`achievements/service.go:31–39`) | `FIRST_LESSON_PASSED`, `THREE_LESSONS_PASSED`, `HALF_COURSE` |
| За курс (`COURSE_COMPLETED`) | пройдены все опубликованные уроки курса (`service.go:118–125`) | `COURSE_COMPLETED`, `COURSE_COMPLETED_INVESTING_MASTERS`, `COURSE_COMPLETED_INVESTING_PRACTICE` |
| За раздел (`UNIT_COMPLETED`) | пройдены все уроки раздела (`service.go:142–149`) | 12 кодов `UNIT_COMPLETED_<SLUG>` (`service.go:42–44`) |

- Выдаются в той же транзакции, что и попытка. При идемпотентном повторе возвращаются те же `new_achievements` через `source_attempt_id` (раздел 7.5).
- `GET /api/v1/achievements` (`internal/achievements/handler.go:27`) отдаёт весь справочник с флагом `unlocked` и `earned_at`.

### 4.7. «Куда вложить»: модельный план [Ф]

`GET /api/v1/investment-ideas?goal_id=&months=&risk=` (`internal/ideas/handler.go:85`).
- **Срок:** берётся из цели, если передан `goal_id`, иначе из `months`, по умолчанию 36.
- **Горизонт:** до 12 мес., 12–35, 36–83, от 84 (`ideas.go:52–69`).
- **Профиль:** `conservative`, `balanced` (по умолчанию) или `aggressive` (`ideas.go:37`).
- **Таблица долей** `plans` (`ideas.go:92–113`): доли в сумме 100 %; на сроке до года акций и золота нет.
- **Справочник:** `internal/ideas/market_reference.json`, встроен в бинарник. В нём ключевая ставка 14,00 % на 2026-11-17, ориентиры доходности классов, шаги покупки и источники.
- **Ответ:** доли с суммой в месяц, средневзвешенная ожидаемая ставка, шаги, предупреждения, рыночный контекст, slug курса и дисклеймер.

### 4.8. «Куда вложить»: подбор бумаг Мосбиржи [Ф]

`GET /api/v1/investment-ideas/purchase?goal_id=&months=&risk=&amount=` (`internal/ideas/purchase_handler.go:105`).
- **Сумма:** итог взносов портфелей пользователя или явный `amount` (0,01 … 1e9).
- **Результат:** заказы по классам с тикером, числом лотов, ценой лота, стоимостью, доходностью и датой погашения для ОФЗ, сектором и причиной выбора; плановые и фактические суммы по классам; `invested`, `cash_left`; источник и время данных.

Алгоритм — раздел 7.6.

### 4.9. Прочее [Ф]

- **Тёмная тема:** выбор хранится только на устройстве (`mobile/lib/core/theme/theme_mode.dart`).
- **Офлайн-поведение:** при ошибке сети экраны показывают последние данные только для чтения, если они есть, или ошибку с кнопкой «Повторить» (`mobile/lib/core/widgets/async_section.dart`, тест `portfolio_test.dart`).
- **Генерация контента:** `go run ./cmd/coursegen` (с `-check` — проверка без записи).

---

## 5. База данных

### 5.1. СУБД и миграции [Ф]

- **СУБД:** PostgreSQL 16.15 (`compose.yaml:7–22`, образ `postgres:16.15-alpine`).
- **Миграции:** golang-migrate v4.18.3, файлы `db/migrations/0000NN_*.{up,down}.sql`:

| № | Файл | Содержание |
|---|---|---|
| 1 | `000001_init` | Базовая схема: пользователи, цели, портфели, операции, уроки, вопросы, попытки, достижения; `instruments` и `positions` |
| 2 | `000002_learning_course` (6–42) | `learning_units`, `lesson_cards`; в `learning_modules` добавлены `unit_id`, `summary`, `estimated_minutes`; в `quiz_questions` — `explanation` |
| 3 | `000003_*` | Серия дней (`users.time_zone`, `learning_activity_days`) |
| 4 | `000004_*` | Удаление серии дней — откат миграции 3 по решению владельца |
| 5 | `000005_learning_courses` (4–22) | `learning_courses` (с `completion_achievement_code`); в `learning_units` добавлен `course_id` |

- **Seed:** `db/seeds/001_learning.sql` генерируется из `db/content/course/*.json` (`cmd/coursegen`) и загружается `db/scripts/migrate.sh`.
- **Проверки после загрузки:** `db/scripts/assert_seed.sql` и `assert_constraints.sql`.

### 5.2. Таблицы (итоговая схема после 000005) [Ф]

| Таблица | Ключевые поля | Ограничения | Строки миграции |
|---|---|---|---|
| `users` | `id uuid PK`, `email`, `password_hash`, `created_at`, `updated_at` | `email UNIQUE`; `CHECK email = lower(btrim(email))`; `CHECK password_hash LIKE '$argon2id$%'` | 000001:7–16 |
| `goals` | `id`, `user_id FK→users`, `title`, `target_amount numeric(14,2)`, `contribution_amount`, `period_months` | `CHECK` диапазонов (1..1e9, 0,01..1e6, 1..600), `title` 1–100 символов; индекс `user_id` | 000001:19–33 |
| `portfolios` | `id`, `user_id FK`, `title`, `base_currency` | `CHECK base_currency='RUB'`; `UNIQUE(id,user_id)` для составного FK | 000001:36–46 |
| `instruments`, `positions` | — | Созданы, кодом **не используются** | 000001:49–66 |
| `virtual_transactions` | `id`, `user_id`, `portfolio_id`, `amount numeric(14,2)`, `operation_type`, `idempotency_key uuid`, `request_hash`, `created_at` | `amount` 0,01..1e6; `operation_type IN ('CONTRIBUTION')`; `request_hash` — 64 hex-символа; `UNIQUE(user_id,idempotency_key)`; составной `FK (portfolio_id,user_id)→portfolios(id,user_id)`; индекс `(portfolio_id, created_at DESC, id DESC)` | 000001:69–86 |
| `learning_courses` | `id`, `slug`, `title`, `description`, `display_order`, `completion_achievement_code FK` | `slug UNIQUE` | 000005:4–22 |
| `learning_units` | `id`, `course_id FK`, `slug`, `title`, `display_order` | — | 000002, 000005 |
| `learning_modules` | `id`, `unit_id FK`, `slug`, `title`, `summary`, `body`, `estimated_minutes`, `display_order`, `is_published` | `estimated_minutes` 1..30 | 000001:89–98, 000002 |
| `lesson_cards` | `id`, `module_id FK`, `kind`, `title`, `body`, `display_order` | `kind IN (text, example, tip, term, warning)` | 000002 |
| `quiz_questions` | `id`, `module_id FK`, `prompt`, `explanation`, `display_order` | — | 000001:100–107 |
| `quiz_options` | `id`, `question_id FK`, `text`, `is_correct` | Частичный уникальный индекс: ровно один верный вариант на вопрос | 000001:109–119 |
| `quiz_attempts` | `id`, `user_id`, `module_id`, `score`, `total`, `passed`, `idempotency_key`, `request_hash` | `CHECK 0 ≤ score ≤ total`; `UNIQUE(user_id,idempotency_key)` | 000001:122–136 |
| `quiz_attempt_answers` | `attempt_id`, `question_id`, `option_id` | Составной `FK (option_id,question_id)→quiz_options`: вариант обязан принадлежать вопросу | 000001:138–146 |
| `achievement_definitions` | `code PK`, `title`, `description`, `rule_type`, `threshold` | — | 000001:149–154 |
| `user_achievements` | `user_id`, `code FK`, `earned_at`, `source_attempt_id FK→quiz_attempts ON DELETE SET NULL` | `UNIQUE(user_id,code)` | 000001:156–167 |

> Перечень колонок сокращён до значимых для ВКР. Полный список — в файлах миграций.

### 5.3. Связи (для ER-диаграммы) [Ф]

- **Пользователь и его данные:** `users 1—N goals`, `users 1—N portfolios` (фактически одна запись, создаётся при регистрации), `portfolios 1—N virtual_transactions`; `users 1—N virtual_transactions` — через составной FK.
- **Учебный контент:** `learning_courses 1—N learning_units 1—N learning_modules`; `learning_modules 1—N lesson_cards`; `learning_modules 1—N quiz_questions 1—N quiz_options`.
- **Попытки тестов:** `users 1—N quiz_attempts 1—N quiz_attempt_answers`; `quiz_attempts N—1 learning_modules`.
- **Достижения:** `users N—M achievement_definitions` через `user_achievements`; `user_achievements N—1 quiz_attempts` (источник выдачи).

Полная текстовая ER-спецификация — `docs/diagram-specs/ER_model.md`.

### 5.4. Хранение данных [Ф]

- **Деньги:** в БД — `numeric(14,2)`; в Go — `money.Kopecks int64` (`internal/money/money.go:15`). Разбор строки идёт строгим regex без float (`money.go:33–56`).
- **Время:** `timestamptz` с UTC в JSON.
- **Идентификаторы:** UUID.
- **Пароли:** хранятся только хэши Argon2id в формате PHC. Токены в БД не хранятся.
- **Контроль целостности:** выполняется на двух уровнях — в сервисе Go и `CHECK`/FK в БД. Скрипт `db/scripts/assert_constraints.sql` проверяет, что прямой `INSERT` с нарушением отклоняется.

---

## 6. API

### 6.1. Общие правила [Ф]

- **Префикс** `/api/v1`. Спецификация — `contracts/openapi.yaml` (20 путей); примеры — `contracts/examples/*.json`.
- **Тело запроса:** не больше 64 КиБ (`internal/httpx/json.go:19,27`, иначе 413); неизвестные поля отклоняются (`DisallowUnknownFields`, строка 46).
- **Пагинация:** `limit` 1..100, по умолчанию 20; `offset` 0..1 000 000. Ответ — `{items, limit, offset, has_more}` (`internal/httpx/pagination.go:14–40`).
- **Заголовки ответа:** `X-Request-ID`, `X-Content-Type-Options: nosniff`, `Cache-Control: no-store`, `X-Frame-Options: DENY`, `Referrer-Policy: no-referrer`, с E9 — также `Content-Security-Policy: default-src 'none'; frame-ancestors 'none'` и `Cross-Origin-Resource-Policy: same-origin` (`internal/httpx/middleware.go`). Шлюз выставляет их сам и убирает дубли из ответа сервиса (`gateway.go:247–257`).

### 6.2. Перечень эндпоинтов [Ф]

Источник — `services/api-go/internal/server/router.go:50–99`. «Bearer» означает обязательный JWT. С E9 каждый маршрут обслуживает один сервис-владелец (таблица `internal/gateway/routes.go:28–45`); тест `TestEveryOperationServedOnlyByItsMicroservice` (`internal/server/services_test.go`) проверяет, что каждая операция OpenAPI есть ровно у одного сервиса, а остальные отвечают 404.

| Метод | Путь | Доступ | Назначение | Обработчик | Успех | Основные ошибки |
|---|---|---|---|---|---|---|
| GET | `/healthz` | публичный | Процесс жив | `health/health.go:27` | 200 | — |
| GET | `/readyz` | публичный | Готовность БД (+ статус Rust) | `health.go:32` | 200 | 503 |
| POST | `/api/v1/auth/register` | публичный | Регистрация | `auth/handler.go:51` | 201 | 409, 422, 429 |
| POST | `/api/v1/auth/login` | публичный | Вход | `auth/handler.go:66` | 200 | 401, 422, 429 |
| GET | `/api/v1/me` | Bearer | Профиль | `users/handler.go:37` | 200 | 401 |
| POST | `/api/v1/goals` | Bearer | Создать цель | `goals/handler.go:60` | 201 | 401, 422 |
| GET | `/api/v1/goals` | Bearer | Список целей | `goals/handler.go:104` | 200 | 401, 422 |
| GET | `/api/v1/goals/{id}` | Bearer | Цель | `goals/handler.go:128` | 200 | 401, 404 |
| PATCH | `/api/v1/goals/{id}` | Bearer | Изменить цель | `goals/handler.go:148` | 200 | 401, 404, 422 |
| GET | `/api/v1/portfolios` | Bearer | Портфели | `portfolios/handler.go:56` | 200 | 401 |
| GET | `/api/v1/portfolios/{id}` | Bearer | Портфель с итогами | `portfolios/handler.go:80` | 200 | 401, 404 |
| GET | `/api/v1/portfolios/{id}/transactions` | Bearer | История взносов | `transactions/handler.go:47` | 200 | 401, 404 |
| POST | `/api/v1/portfolios/{id}/transactions` | Bearer + `Idempotency-Key` | Виртуальный взнос | `transactions/handler.go:78` | 201 / 200 (повтор) | 401, 404, 409, 422 |
| POST | `/api/v1/projections` | Bearer | Прогноз (через Rust) | `projections/handler.go:47` | 200 | 401, 422, 502, 503 |
| GET | `/api/v1/learning/courses` | Bearer | Курсы | `learning/handler.go:215` | 200 | 401 |
| GET | `/api/v1/learning/course` | Bearer | Структура курса | `learning/handler.go:187` | 200 | 401, 404 |
| GET | `/api/v1/learning/modules` | Bearer | Уроки | `learning/handler.go:25` | 200 | 401 |
| GET | `/api/v1/learning/modules/{id}` | Bearer | Урок | `learning/handler.go:45` | 200 | 401, 404 |
| POST | `/api/v1/learning/modules/{id}/attempts` | Bearer + `Idempotency-Key` | Сдать тест | `learning/handler.go:95` | 201 / 200 | 401, 404, 409, 422 |
| GET | `/api/v1/learning/progress` | Bearer | Прогресс | `learning/handler.go:235` | 200 | 401 |
| GET | `/api/v1/achievements` | Bearer | Достижения | `achievements/handler.go:27` | 200 | 401 |
| GET | `/api/v1/investment-ideas` | Bearer | Модельный план | `ideas/handler.go:85` | 200 | 401, 404, 422 |
| GET | `/api/v1/investment-ideas/purchase` | Bearer | Подбор бумаг MOEX | `ideas/purchase_handler.go:105` | 200 | 401, 404, 422, 503 |
| * | прочие | — | — | fallback `/` | 404 | — |

Пути обработчиков даны относительно `services/api-go/internal/`.

Внутренний API Rust: `GET /healthz`, `POST /internal/v1/calculate` (`services/calculation-rust/src/api.rs:33–38`). Порт не публикуется наружу (`compose.yaml`, `expose: 8081`).

### 6.3. Примеры [Ф] (`contracts/examples/`)

Регистрация (ответ 201):
```json
{"user":{"id":"5b8f0c1e-…","email":"student@example.org"},
 "access_token":"<jwt>","token_type":"Bearer","expires_in":900}
```

Взнос:
```http
POST /api/v1/portfolios/{id}/transactions
Authorization: Bearer <jwt>
Idempotency-Key: <uuid v4>
Content-Type: application/json

{"amount":"1500.00","operation_type":"CONTRIBUTION"}
```

Портфель (ответ 200):
```json
{"id":"9f1c…","title":"Учебный портфель","base_currency":"RUB",
 "total_contributed":"4500.00","transaction_count":2,
 "disclaimer":"Все суммы и операции виртуальные","created_at":"…"}
```

Попытка теста: запрос `{"answers":[{"question_id":"…","option_id":"…"}, …]}`, ответ 201 с полями `attempt_id, module_id, score, total, passed, results[{question_id, selected_option_id, correct_option_id, correct, explanation}], new_achievements, created_at`.

Ошибка:
```json
{"error":{"code":"VALIDATION_ERROR","message":"Проверьте введённые данные",
 "details":{"field":"contribution_amount"},"request_id":"…"}}
```

> Примечание [Ф]: пример `contracts/examples/progress.response.200.json` содержит `total_modules: 33` и `total_units: 9`, то есть числа до добавления третьего курса. Это иллюстрация формата; фактический seed — 45 уроков и 12 разделов.

---

## 7. Алгоритмы

### 7.1. Деньги без плавающей точки [Ф]

- **Go.** Десятичная строка (до двух знаков после точки) разбирается в `int64` копеек (`internal/money/money.go:33–56`). Пределы заданы константами (`money.go:18–24`). Форматирование обратно в строку — `money.go:57–88`.
- **Rust.** Используется `rust_decimal::Decimal`.
- **Flutter.** Сумма хранится как `String`, класс `Money` — `mobile/lib/core/money/`.

### 7.2. Прогноз сложного процента (Rust) [Ф]

Модель задана в `services/calculation-rust/src/forecast.rs:1–6` и `38–77`:

```
r_m = r / 12 / 100                         (ставка в месяц, r — годовая, %)
V_0 = P_0
V_m = max(0, V_{m-1} · (1 + r_m) + C)      m = 1..N   (взнос в конце месяца)
S_m = P_0 + m · C                          (сумма собственных взносов)
I_m = V_m − S_m                            (доход/убыток сценария)
```

- Внутри рекурсии сохраняется полная точность `Decimal`. На выход значения округляются до копеек по правилу `RoundingStrategy::MidpointAwayFromZero` (`forecast.rs:8,17–24`).
- Отрицательная ставка допустима (до −50 %), стоимость не опускается ниже 0.
- Валидация (`src/validation.rs:13–19, 61–80`):
  - `P_0` ≤ 1e9;
  - `C` ≤ 1e6;
  - `N` от 1 до 600;
  - |r| ≤ 50.
- Сервис ограничивает тело 16 КиБ и время обработки 1 s (`api.rs:22–38`).
- Сложность расчёта — O(N), N ≤ 600.

### 7.3. Проверка ответа Rust и устойчивость (Go) [Ф]

`internal/calculation/verify.go:1–12` проверяет ответ Rust по семи инвариантам:
- число точек равно числу месяцев;
- суммы взносов сходятся;
- итог совпадает с последней точкой;
- формат денег корректен;
- прочие инварианты перечислены в комментарии файла.

Нарушение любого инварианта → 502 `BAD_GATEWAY`.

**Circuit breaker** (`breaker.go:17–19`):
```
closed --5 отказов подряд--> open (5 s: сразу 503) --> half-open (пробный запрос)
half-open --успех--> closed ; --отказ--> open
```

Тайм-ауты клиента: общий 2 s, установка соединения 500 ms (`client.go:21–28`).

### 7.4. Идемпотентный взнос (Go + PostgreSQL) [Ф]

Реализация — `internal/transactions/repository.go:90–172`, хэш запроса — `hash.go:14–26`.

```
hash = SHA-256("v1\n" + user_id + "\n" + portfolio_id + "\n" + type + "\n" + amount)
BEGIN
  SELECT … FROM portfolios WHERE id=$p AND user_id=$u FOR SHARE   -- нет строки → 404
  INSERT INTO virtual_transactions(…, idempotency_key, request_hash)
         ON CONFLICT (user_id, idempotency_key) DO NOTHING RETURNING …
  если вставлено        → результат «новый» (HTTP 201)
  иначе SELECT существующую запись:
        request_hash совпал → «повтор» (HTTP 200, та же операция)
        не совпал          → IDEMPOTENCY_CONFLICT (HTTP 409)
  SELECT SUM(amount), COUNT(*) … (итог портфеля в той же транзакции)
COMMIT
при гонке одинаковых ключей — один повтор транзакции
```

Гарантия: одна операция на пару (пользователь, ключ). Проверено e2e **[П]**:
- `TestNFR03_TenConcurrentSameKey` — 10 параллельных запросов с одним ключом;
- `TestNFR03_ConnectionDroppedAfterSend` — разрыв соединения после отправки, 5 повторов: 3 раза 201 (до COMMIT), 2 раза 200 (после);
- `TestNFR03_TimeoutThenRetrySameKey` — тайм-ауты от 1 до 250 ms: 1 раз 201, 6 раз 200.

**Клиент** (`mobile/lib/features/portfolio/application/contribution_controller.dart`):
- Ключ UUID v4 создаётся один раз на операцию (строка 88). Состояния: `Idle → Confirming → Pending → Succeeded | Uncertain | Failed`.
- При неизвестном исходе (тайм-аут или обрыв после отправки) переходит в `Uncertain` (строка 120). Повтор идёт с **тем же** ключом (строки 94–96).

### 7.5. Попытка теста и выдача достижений [Ф]

Код: `internal/learning/attempts.go:113–170`, `grading.go:102–135`, `service.go:26–91`, `achievements/service.go:100–162`.

```
проверить, что урок открыт (предыдущие уроки курса пройдены) → иначе 409 MODULE_LOCKED
grade(answers): ответ на каждый вопрос урока, без дублей, вариант своего вопроса; ≤ 50 ответов
score = число верных; passed = score·100 ≥ total·PASS_PERCENT
BEGIN
  SELECT … FROM users WHERE id=$u FOR UPDATE          -- сериализация попыток пользователя
  INSERT quiz_attempts … ON CONFLICT (user_id, idempotency_key) DO NOTHING
  повтор ключа: сравнить request_hash → 200 с сохранённым результатом и теми же
                new_achievements (по source_attempt_id), иначе 409
  INSERT quiz_attempt_answers
  если passed: eligible = CTE по правилам (число уникальных пройденных уроков;
               bool_and(пройден) по всем урокам курса / раздела)
               INSERT user_achievements … ON CONFLICT (user_id, code) DO NOTHING,
               source_attempt_id = эта попытка
COMMIT
```

- Повторное прохождение урока не выдаёт достижение повторно: тест `TestFR08_RepeatLessonOneAchievement` **[П]**.
- Награды выдаются только за обучение: правил за взносы нет (`achievements/service.go:21–45`).

### 7.6. Подбор бумаг Мосбиржи с диверсификацией [Ф]

Код: `internal/ideas/purchase.go:116–258`, вспомогательные функции — 260–540. Это детерминированная эвристика, а не математическая оптимизация.

**1. План распределения.**
- Горизонт определяется по сроку цели (`ideas.go:59`).
- Доли классов берутся из таблицы `plans[горизонт][риск]` (`ideas.go:92–113`). Пример для 36–83 мес., `balanced`: денежный рынок 10 %, ОФЗ 30 %, корпоративные облигации 15 %, акции 40 %, золото 5 %.
- Целевая сумма класса = сумма × доля / 100. Остаток от деления уходит самой крупной доле (`ideas.go:258–293`).
- Ожидаемая ставка — средневзвешенный ориентир справочника.

**2. Кандидаты по классам** (`purchase.go:128–140`):

| Класс | Правило выбора |
|---|---|
| `deposit` | Вклад или накопительный счёт на всю целевую сумму (без биржи) |
| Фонды (денежный рынок, корпоративные облигации, золото) | Фонды класса из справочника, торгуемые в TQBR, с ценой лота > 0, по убыванию дневного оборота (`liquidFunds`, 298–308). От 20 000 ₽ (`TwoFundsFrom`, строка 17) сумма делится поровну между **двумя фондами разных управляющих компаний** (`fundOrders`, 310–330) |
| `stocks` | До 60 000 ₽ (`SharesFrom`, строка 19) — индексный фонд. С 60 000 ₽ — индексный фонд плюс лидеры индекса IMOEX (`stockOrders`, 338; `pickLeaders`, 382–403): по одной бумаге на **сектор** в порядке веса в индексе, не больше 5 (`MaxLeaders`, строка 21), лот должен помещаться в равную долю. Лидерам отводится 60 % (`leadersPercent`, строка 23) |
| `ofz` | «Лесенка» ОФЗ-ПД (`SU26…`, номинал в SUR, `moex.go:303`) с погашением в окне от «сегодня + 90 дней» (`minOFZMaturity`, строка 29) до «срок цели + 6 мес.» (строка 407). Если подходящих выпусков нет — ближайший к сроку цели (строка 416). Ступеней не больше 3 (`MaxLadder`), на каждую нужно минимум 3 лота (`minOFZLots`). Если сумма мала для ступени — фонд ОФЗ |

Если в классе нечего купить, его бюджет переносится в денежный рынок, а при отсутствии фондов — во вклад (строки 141–160).

**3. Покупка целыми лотами** (строки 161–232). Цена лота хранится в микрорублях, стоимость n лотов = round(n × цена лота) до копеек (`moex.go:79`).
- **Шаг 1.** По каждой позиции — максимум целых лотов в пределах её цели.
- **Шаг 2 — жадное добирание.** Пока остаток позволяет, докупается один лот позиции с наибольшим отставанием от цели.
- **Шаг 3.** Остаток идёт в уже выбранный фонд денежного рынка, иначе в фонд денежного рынка каталога с самым дешёвым паем.
- Позиции с нулевой стоимостью отбрасываются. Неизрасходованный остаток (`cash_left`) меньше цены лота любой подходящей позиции.

**4. Данные биржи** (`internal/market/moex.go`):
- снимок из трёх запросов ISS кэшируется на 10 мин (строка 30);
- если биржа недоступна, отдаётся последний снимок до 24 ч (строка 31) с флагом `stale` и примечанием;
- если снимка нет — 503 `MARKET_DATA_UNAVAILABLE`.

**Сложность** [Пр]: шаг 2 — O(K · L), где K — число позиций (не больше примерно 15), L — число докупленных лотов.

**Пример реального прогона** [Д] (`docs/IMPLEMENTATION_STATUS.md`, отчёт E8): сумма 2 500 000 ₽ → 15 бумаг в 5 классах, остаток 0,52 ₽. При аудите не повторялся: результат зависит от текущих цен биржи.

### 7.7. Маршрутизация по сессии (Flutter) [Ф]

`mobile/lib/core/router/router.dart:18–60`:
- **Нет токена:** доступны только публичные маршруты (`/`, `/onboarding`, `/login`, `/register`), остальные перенаправляются на вход с сохранением исходного пути в параметре `from`.
- **Есть токен:** с публичных маршрутов — на `/home`.
- **Параметр `from`** принимается только как внутренний относительный путь (`safeFrom`, 40–47): защита от открытого редиректа.

---

## 8. Мобильное приложение

### 8.1. Технологии [Ф] (`mobile/pubspec.yaml`)

Flutter 3.47.9 / Dart 3. Зависимости:
- `flutter_riverpod` 3 — состояние;
- `go_router` — навигация;
- `dio` — HTTP;
- `flutter_secure_storage` — хранение JWT;
- `uuid` — ключи идемпотентности;
- `intl` — форматирование.

Dev-зависимости: `flutter_test`, `integration_test`, `mocktail`, `flutter_lints`. Платформы: Android (`mobile/android`) и iOS (`mobile/ios`, создана в E8.8, не собиралась).

### 8.2. Архитектура клиента [Ф]

Функциональные срезы `lib/features/<feature>/{data, application, presentation}`:
- **data** — репозиторий: модели и вызовы `ApiClient`;
- **application** — Riverpod-провайдеры и контроллеры (около 35 провайдеров верхнего уровня);
- **presentation** — экраны и виджеты.

Общее ядро `lib/core`:

| Модуль | Назначение | Файл |
|---|---|---|
| config | `API_BASE_URL` из `--dart-define`; в release только HTTPS | `core/config/app_config.dart` |
| network | dio: таймауты 5/10/10 s (33–35), Bearer (45), 401 → сброс сессии (54), `Idempotency-Key` (83); разбор ошибок в `ApiErrorCode` | `core/network/api_client.dart`, `api_error.dart` |
| storage | `SecureTokenStorage` (Android Keystore / iOS Keychain) | `core/storage/token_storage.dart:11` |
| router | go_router с `redirect` по сессии | `core/router/router.dart`, `routes.dart` |
| theme | Material 3, токены цветов и отступов, светлая и тёмная темы, `AssetColors` классов активов, лёгкие переходы | `core/theme/*` |
| widgets | `AsyncSection` (загрузка / ошибка / данные), общие компоненты | `core/widgets/*` |
| money | Форматирование и разбор денежных строк | `core/money/*` |

### 8.3. Экраны и маршруты [Ф] (`mobile/lib/core/router/routes.dart`)

18 классов экранов (`mobile/lib/features/*/presentation/*_screen.dart`):

| Маршрут | Экран (класс) | Назначение |
|---|---|---|
| `/` | `SplashScreen` | Проверка токена |
| `/onboarding` | `OnboardingScreen` | Знакомство, дисклеймер |
| `/login`, `/register` | `AuthFormScreen` | Вход и регистрация с клиентской валидацией (пароль 10–128 символов, `features/auth/application/validators.dart:13–18`) |
| `/home` (вкладка) | `DashboardScreen` | Сводка портфеля, цели, «Куда вложить», обучение |
| `/goals` (вкладка) | `GoalsListScreen` | Список целей с прогрессом |
| `/goals/new`, `/goals/:id` | `GoalFormScreen` | Создание и редактирование цели |
| `/learning` (вкладка) | `LearningListScreen` | Курсы, разделы, статусы уроков |
| `/learning/:id` | `LessonScreen` | Карточки урока |
| `/learning/:id/quiz` | `QuizScreen` | Тест |
| `/learning/:id/result` | `QuizResultScreen` | Результат, разбор, новые достижения |
| `/profile` (вкладка) | `ProfileScreen` | Почта, тема, выход |
| `/portfolio` | `PortfolioScreen` | Портфель |
| `/portfolio/history` | `HistoryScreen` | История взносов |
| `/portfolio/contribute` | `ContributeScreen` | Взнос: подтверждение, повтор с тем же ключом |
| `/projection` | `ProjectionFormScreen` | Параметры прогноза; принимает начальные ставку, цель и сумму |
| `/projection/result` | `ProjectionResultScreen` | График и таблица |
| `/invest` | `InvestScreen` | План распределения, полоса долей `AllocationBar`, подбор бумаг |
| `/achievements` | `AchievementsScreen` | Достижения |

Нижняя навигация: оболочка `ShellRoute` с четырьмя вкладками — Главная, Цели, Обучение, Профиль.

### 8.4. Сценарий пользователя (навигация)

```
Splash → (нет токена) Onboarding → Register → Home
Home → Goals → Goal form → Home → Portfolio → Contribute → History
Home → «Куда вложить» (/invest) → «Рассчитать рост» → Projection form → Projection result
Learning → Lesson → Quiz → Quiz result (+ достижения) → Achievements
Profile → Выход → Login
```

Этот сценарий запрограммирован в `mobile/integration_test/app_flow_test.dart`, но после E8 на устройстве **НЕ ЗАПУСКАЛОСЬ** (раздел 11).

### 8.5. Скриншоты [Ф]

36 PNG (18 экранов × светлая и тёмная темы) в `docs/screenshots/app/`, индекс — `docs/screenshots/app/README.md`.
- **Как получены:** настоящие виджеты экранов отрисованы тестом `mobile/test/screenshots/screens_test.dart` (`SCREENSHOTS=1 flutter test test/screenshots --update-goldens`).
- **Данные:** реальные ответы Go API тестового стенда, собранные `mobile/tool/screenshot_data.sh`. Цены MOEX — на момент сбора.
- **Ограничения:** это рендеринг во `flutter_tester`, а не снимок с устройства. Размер логического экрана 393×852, dpr 2,5.

### 8.6. Лёгкий режим [Ф]

- **Сборка APK (release):** R8 и сжатие ресурсов (`mobile/android/app/build.gradle.kts`).
- **Ресурсы приложения:** кэш изображений ограничен 16 МБ (`mobile/lib/main.dart`); анимации переходов облегчены (`core/theme/app_theme.dart`).
- **Запуск без эмулятора:** режимы `phone-lite` (запуск на телефоне по USB) и `apk-light` скрипта `run.sh`.

---

## 9. Безопасность

### 9.1. Реализованные механизмы [Ф]

| Механизм | Реализация | Источник |
|---|---|---|
| Хэширование паролей | Argon2id: m = 65 536 КиБ, t = 2, p = 1, соль 16 байт, ключ 32 байта, формат PHC; сравнение `subtle.ConstantTimeCompare` | `internal/auth/password.go:17–20, 43–83`; `config/config.go:84–98` |
| Защита от перечисления аккаунтов | Одинаковый ответ 401; `VerifyDummy` для несуществующего email | `auth/service.go:43,87`; `password.go:87` |
| Аутентификация | JWT **EdDSA (Ed25519)** с E9.7 (до этого — HS256), TTL 15 мин (допустимо 1 мин…24 ч), проверка `iss`/`aud`/`exp`, допуск 30 s, только алгоритм `EdDSA` (отсекает `alg=none` и подмену на HS256 с открытым ключом в роли секрета) | `auth/jwt.go:29–101` |
| Ключи JWT (E9.7) | Закрытый ключ (`JWT_PRIVATE_KEY`, seed 32 байта) — только у auth-service; шлюз и остальные сервисы получают `JWT_PUBLIC_KEY` и выпускать токены не могут. Конфигурация отклоняет закрытый ключ у любого другого процесса, несоответствие пары и примерную пару из `.env.example` при `APP_ENV=prod`. Пара генерируется `go run ./cmd/jwtkeygen` | `config/config.go:208–242`, `cmd/jwtkeygen/main.go`, `compose.yaml` |
| Авторизация | `user_id` только из `sub` токена; все выборки с условием `user_id`; чужой ресурс → 404, а не 403 (не раскрывает существование) | `auth/middleware.go:13–30`, репозитории `goals`, `portfolios`, `transactions` |
| Ограничение перебора | Fixed window 1 мин: 5 попыток на (действие, IP, email), 50 — на (действие, IP); 429 + `Retry-After` | `auth/ratelimit.go:26–41`, `server/build.go:36–37` |
| Валидация ввода | Строгий JSON (неизвестные поля → 422), лимит тела 64 КиБ → 413, regex денег, диапазоны в Go и `CHECK` в БД | `httpx/json.go:19–46`, `money/money.go`, миграции |
| SQL-инъекции | Только параметризованные запросы (`$1…`) через `database/sql` | все `repository.go`; тест `TestNFR04_SQLInjection` |
| Логи без секретов | В журнал попадают `request_id`, метод, маршрут, статус, длительность, `user_id`; тела запросов, пароли и токены не пишутся | `httpx/middleware.go:108–120`; тест `TestNFR01_NoSecretsInLogs` (проверено 86 682 байта логов на 19 паролей) **[П]** |
| Заголовки | `nosniff`, `no-store`, `X-Frame-Options: DENY`, `Referrer-Policy: no-referrer`; с E9 — `Content-Security-Policy: default-src 'none'; frame-ancestors 'none'`, `Cross-Origin-Resource-Policy: same-origin` | `httpx/middleware.go:57–66` |
| Изоляция Rust | Нет БД, токенов и PII; порт только в изолированной сети `calc`, где есть лишь projection-service | `compose.yaml`; тесты `TestNFR05_RustNotPublished`, `TestE9_DirectCallBypassingGatewayRejected` |
| Контейнеры | distroless `nonroot`, `read_only: true`, `no-new-privileges`; с E9 — `cap_drop: [ALL]`, `pids_limit`, `mem_limit` (Go 256 МБ, Rust 128 МБ) | `services/*/Dockerfile`, `compose.yaml` (якорь `x-go-service`) |
| Клиент | JWT в `flutter_secure_storage`; при 401 сессия сбрасывается; в release только HTTPS (cleartext разрешён только в debug и profile через network security config) | `token_storage.dart:11`, `api_client.dart:54`, `app_config.dart:34–35`, `android/app/src/{debug,profile}/` |
| Секреты в репозитории | Только `.env.example` с заглушками; `.env` в `.gitignore`; скрипт поиска секретов в APK и образах | `.env.example`, `scripts/*secrets*`, CI-задание `security` |

### 9.2. Ограничения [Ф] (`docs/SECURITY.md`, раздел «Известные ограничения MVP»)

- Нет refresh-токена и отзыва JWT: выход только клиентский, токен живёт до `exp` (15 мин).
- Утечка закрытого ключа JWT из auth-service позволяет выпускать токены; ротация — новая пара ключей и перезапуск (все выданные токены станут недействительны).
- Rate limiter (вход — в auth-service, общий лимит — в шлюзе) хранится в памяти своих процессов: сбрасывается при перезапуске и не подходит для нескольких реплик.
- IP берётся из адреса TCP-соединения шлюза; `X-Forwarded-For` не учитывается (доверенного прокси перед шлюзом нет).
- TLS не терминируется: в стенде используется HTTP `:8080`. Межсервисный трафик тоже идёт по HTTP внутри изолированных сетей Docker одного хоста; целостность и подлинность обеспечивает HMAC-подпись, конфиденциальность — изоляция сети. При разнесении по хостам нужен mTLS.
- Общая БД: сервисы разделены ролями, а не отдельными базами (сознательное решение ADR-004 ради атомарных транзакций).
- Локальный стенд без Docker (`scripts/local.sh`, `run-lite.cmd`) не создаёт сетей и ролей БД: сервисы подключаются владельцем схемы; подпись шлюза и разделение ключей JWT работают так же, как в Docker.
- Нет восстановления пароля, подтверждения email, 2FA и удаления аккаунта.

### 9.3. Механизмы безопасности между микросервисами (E9) [Ф]

| Угроза | Механизм | Реализация | Проверка **[П]** |
|---|---|---|---|
| Вызов микросервиса в обход шлюза (без JWT-проверки и лимитов) из соседнего контейнера | HMAC-SHA256 подпись каждого запроса шлюза; у каждого сервиса свой ключ ≥ 32 байт; сервис без подписи отвечает 403 | `internal/svcauth/svcauth.go:73–113, 187–209`; `gateway.go:225–245` | `svcauth` `TestRejected`; `TestMicroserviceRejectsCallsBypassingGateway`; e2e `TestE9_DirectCallBypassingGatewayRejected` (контейнер в сети `data` с валидным JWT получает 403 от auth, portfolio и learning) |
| Изменение запроса между шлюзом и сервисом | В подпись входят метод, путь с query, время, nonce, IP клиента, `X-Request-ID`, SHA-256 `Authorization`, `Idempotency-Key`, SHA-256 тела; сравнение за постоянное время | `svcauth.go:73–92, 123–153` | `TestRejected` — 11 случаев подмены |
| Повтор (replay) перехваченного внутреннего запроса | Одноразовый 128-битный nonce; сервис помнит принятые nonce 2 × 30 s; кэш ≤ 200 000 записей, при переполнении — отказ (fail closed) | `svcauth.go:51–71, 156–185` | `TestReplayRejected`, `TestNonceRequiredAndUnique`, `TestNonceCacheBounded` |
| Подделка IP клиента для обхода лимитов | Шлюз удаляет все входящие `X-Internal-*`, берёт IP из TCP-соединения и передаёт сервису только в подписанном заголовке | `gateway.go:157–180` | `TestForwardSignsAndPassesClientIP`; e2e `TestE9_ForgedInternalHeadersIgnored` |
| Выпуск токенов скомпрометированным шлюзом или сервисом | EdDSA: закрытый ключ только у auth-service | `auth/jwt.go`, `config.go:208–242` | `TestVerifierCannotIssue`, `TestJWTKeysLeastPrivilege`; e2e `TestNFR01_JWTRejected` («HS256 открытым ключом», «HS256 прежним секретом» → 401), `TestE9_NetworkSegmentation` (`JWT_PRIVATE_KEY` есть только у auth-service) |
| Флуд и «грязные» запросы | Token bucket на IP (50/с, всплеск 100, ≤ 100 000 адресов); лимит тела 64 КиБ до проксирования; отказ путям с `//`, `.`/`..`, `%2F`/`%2e`, `\`, NUL и методам вне GET/HEAD/POST/PATCH/PUT/DELETE/OPTIONS | `gateway/ratelimit.go`, `gateway.go:138–171, 196–222` | `TestRateLimitPerIP`, `TestBodyLimit`, `TestDirtyPathsAndMethodsRejected` |
| Компрометация одного сервиса → чтение чужих данных | Роль PostgreSQL на сервис: только свои таблицы, без DELETE/TRUNCATE/DDL; `svc_learning` видит в `users` только `id`; `svc_projection` — только SELECT `goals`; `CONNECTION LIMIT 25`, `statement_timeout`/`lock_timeout` 5 s, `idle_in_transaction_session_timeout` 10 s; права проверяются после каждой миграции, нарушение останавливает запуск | `db/scripts/service_roles.sql`, `assert_service_roles.sql`, `migrate.sh` | db-migrate (`service roles … OK`); e2e `TestE9_ServiceRolesLeastPrivilege` (сервисы подключены своими ролями; 4 запрещённых запроса → `permission denied`) |
| Боковое перемещение по сети | Сети Compose: `edge` (только шлюз и хост), `services`, `data`, `calc` — `internal: true`; выход в интернет (`egress`) — только у portfolio-service | `compose.yaml` | `TestE9_NetworkSegmentation`; `TestE9_DirectCallBypassingGatewayRejected` (из `data` не видны Rust и шлюз) |
| Утечка секретов через окружение | Без общего `env_file`: каждый контейнер получает только свои переменные (свой пароль роли БД, свой HMAC-ключ); ключи всех сервисов — только у шлюза; пароль владельца схемы — только у db-migrate; у Rust секретов нет | `compose.yaml` | `TestE9_NetworkSegmentation`; `docker inspect` контейнеров (раздел 16.3) |
| Секреты в логах и репозитории | В логах каждой строки поле `service`; ключи и пароли ролей не пишутся; сканер секретов ищет `JWT_PRIVATE_KEY` в Git, логах и APK | `internal/svcrun`, `scripts/verify-no-secrets.sh` | `TestNFR01_NoSecretsInLogs` (с шаблонами ключей сервисов, паролей ролей и закрытого ключа JWT); `make verify-no-secrets` → OK; негативная проверка находит подложенный ключ |

---

## 10. Развёртывание

### 10.1. Docker Compose [Ф] (`compose.yaml`)

| Сервис | Образ / сборка | Порты | Зависимости | Health |
|---|---|---|---|---|
| `postgres` | `postgres:16.15-alpine`, том `pgdata` | 5432 только в сети `data` | — | `pg_isready` |
| `db-migrate` | `db/Dockerfile` (`migrate` v4.18.3 + psql): миграции + seed + проверки + роли сервисов (E9) | — | postgres healthy | однократный запуск |
| `calculation-rust` | `services/calculation-rust/Dockerfile`: `rust:1.99.1-slim` → `distroless/cc` nonroot | `expose: 8081` в сети `calc` | — | `/healthz` |
| `auth-service`, `portfolio-service`, `projection-service`, `learning-service` (E9) | один `services/api-go/Dockerfile` с аргументом `SERVICE`: `golang:1.27.4-alpine` → `distroless/static` nonroot | `expose: 8080` в сети `services` | db-migrate выполнен; projection — Rust запущен (`service_started`) | встроенная команда `healthcheck` |
| `gateway` (E9) | тот же Dockerfile, `SERVICE=gateway` | `8080:8080` — единственный опубликованный порт | 4 сервиса запущены (`service_started`) | встроенная команда `healthcheck` |

Сети (E9): `edge` (шлюз ↔ хост), `services` (шлюз ↔ сервисы, internal), `data` (сервисы и db-migrate ↔ PostgreSQL, internal), `calc` (projection ↔ Rust, internal), `egress` (portfolio ↔ интернет). Общие настройки Go-контейнеров вынесены в якоря `x-go-service` и `x-go-env`. До E9 был один контейнер `api-go` с `env_file: .env`.

Дополнительные файлы:
- `compose.test.yaml` — тестовый стенд: проект `microinvest-test`, порт шлюза 18080, Rust 18081, БД на tmpfs; те же сети и роли, что в `compose.yaml`; postgres и Rust дополнительно подключены к сети `default` для integration-тестов Go.
- `compose.dev.yaml` — разработка: PostgreSQL и Rust на loopback хоста через отдельную сеть `dev` (основные сети internal).

### 10.2. Переменные окружения [Ф] (`.env.example`, `config/config.go`)

С E9 каждый процесс требует только свои переменные (`config.LoadService`), а `compose.yaml` передаёт каждому контейнеру только нужные.

| Группа | Переменные | Кто получает |
|---|---|---|
| БД (владелец схемы) | `POSTGRES_DB`, `POSTGRES_USER`, `POSTGRES_PASSWORD` | postgres, db-migrate |
| Роли сервисов (E9) | `DB_PASSWORD_AUTH`, `DB_PASSWORD_PORTFOLIO`, `DB_PASSWORD_PROJECTION`, `DB_PASSWORD_LEARNING` → `DATABASE_URL` своей роли | db-migrate (все); сервис — только свой |
| Приложение | `APP_ENV`, `API_ADDR`, `LOG_LEVEL` | все Go-процессы |
| JWT (E9.7) | `JWT_PRIVATE_KEY` | только auth-service |
| | `JWT_PUBLIC_KEY`, `JWT_ISSUER`, `JWT_AUDIENCE`, `JWT_TTL` | все Go-процессы |
| Подпись «шлюз → сервис» (E9) | `AUTH_SERVICE_KEY`, `PORTFOLIO_SERVICE_KEY`, `PROJECTION_SERVICE_KEY`, `LEARNING_SERVICE_KEY` | шлюз — все; сервис — свой как `INTERNAL_AUTH_KEY` |
| Шлюз (E9) | `*_SERVICE_URL`, `GATEWAY_RATE_LIMIT_PER_SEC` (50), `GATEWAY_RATE_LIMIT_BURST` (100) | шлюз |
| Внешние сервисы | `CALCULATION_URL` / `MARKET_DATA_URL` | projection / portfolio |
| Обучение | `PASS_PERCENT` | learning |
| Безопасность входа | `RATE_LIMIT_AUTH_PER_MIN`, `ARGON2_MEMORY_KIB`, `ARGON2_TIME`, `ARGON2_THREADS` | auth |
| Rust | `CALC_BIND_ADDR`, `RUST_LOG` | calculation-rust |

### 10.3. Команды запуска [Ф] (`Makefile`, `README.md`)

```bash
cp .env.example .env            # заменить пароли и ключи (комментарии в .env.example)
(cd services/api-go && go run ./cmd/jwtkeygen)   # → JWT_PRIVATE_KEY и JWT_PUBLIC_KEY в .env
docker compose up --build -d    # или make up
make ps / make logs / make down
make smoke                      # health + ключевой сценарий
```

Без Docker:
- `bash scripts/local.sh up main|test` — локальный стенд на установленных PostgreSQL, Go и Rust: шлюз 8080 (test — 18080), сервисы 8091–8094 (test — 18091–18094), Rust 8081 (18081);
- `run.sh` / `run.cmd` / `run-lite.cmd` — стенд вместе с мобильным приложением.

Мобильное приложение:
```bash
flutter run --dart-define=API_BASE_URL=http://10.0.2.2:8080
flutter build apk --release --dart-define=API_BASE_URL=https://…
```

### 10.4. CI [Ф] (`.github/workflows/ci.yml`)

9 заданий: `contract-lint`, `go-lint-test`, `go-integration`, `rust-lint-test`, `flutter-check`, `docker-build`, `integration`, `security`, `android-build`.

Конфигурация **ни разу не выполнялась на сервере CI**: у репозитория нет удалённого remote (риск R-01 в `docs/IMPLEMENTATION_STATUS.md`).

---

## 11. Тестирование

### 11.1. Условия прогона аудита [П]

| Параметр | Значение |
|---|---|
| Дата | 2026-11-19 |
| Коммит | `806b6d3` |
| ОС | Windows 11 Home 10.0.26200, Git Bash |
| Инструменты | Go 1.27.4 windows/amd64; cargo/rustc 1.99.1; Flutter 3.47.9 (stable, rev. c197ca5199) |
| Стенд | Локальный тестовый стенд без Docker (`scripts/local.sh`): PostgreSQL на 127.0.0.1:5432, БД `microinvest_test` пересоздана (`reset-test`), Go API на `:18080`, Rust на `:18081` |
| Docker | Docker Desktop не запущен (клиент 29.9.3, `failed to connect to the docker API … dockerDesktopLinuxEngine`) |

### 11.2. Результаты [П]

| Набор | Точная команда | Пройдено | Провалено | Пропущено | Время / примечание |
|---|---|---|---|---|---|
| Go, модульные | `cd services/api-go && go test -count=1 -v ./...` | **101** тест верхнего уровня (+27 подтестов), 13 пакетов `ok` | 0 | 0 | 8 пакетов без тестов |
| Go, модульные + интеграционные с БД и Rust | `cd services/api-go && TEST_DATABASE_URL='postgres://test:…@127.0.0.1:5432/microinvest_test?sslmode=disable' TEST_CALCULATION_URL=http://127.0.0.1:18081 go test -tags=integration -p 1 -count=1 -v ./...` | **153** (из них 52 — только интеграционные) | 0 | 0 | — |
| Rust | `cd services/calculation-rust && cargo test --release` | **35**: unit 17, golden 4, HTTP API 11, property-based (proptest) 3 | 0 | 0 | — |
| Flutter, анализ | `cd mobile && flutter analyze` | «No issues found!» | — | — | 8,7 s |
| Flutter, widget/unit | `cd mobile && flutter test` | **196** | 0 | **5** | 31 s; пропущены 5 групп скриншот-тестов: они включаются только `SCREENSHOTS=1` (`test/screenshots/screens_test.dart:177…328`) |
| E2E против стенда | `cd tests/e2e && E2E_STAND=local E2E_BASE_URL=http://127.0.0.1:18080 go test -tags=e2e -count=1 -v ./...` | **19** | 0 | 0 | 28,8 s |
| Контрактные | `cd tests/contract && go test -count=1 -v ./...` | **2** | 0 | 0 | 1,1 s |
| Smoke | `API_BASE_URL=http://127.0.0.1:18080 bash scripts/smoke.sh` | `SMOKE OK` | — | — | 3 s |
| Приёмка API | `STAND=local bash scripts/acceptance.sh` | `ACCEPTANCE OK (шаги 3–14)` | — | — | 20 s |

**Сбой при запуске (зафиксирован, не дефект продукта).** Первый вызов `make test-e2e-local` завершился с кодом 2: make-цель пересобирает Rust через `scripts/local.sh build`, а Windows не дал перезаписать `target/release/calculation-rust.exe` — файл занят уже запущенным стендом (`Отказано в доступе. (os error 5)`). После перезапуска стенда e2e запущены напрямую командой из таблицы и прошли.

### 11.3. Состав e2e-тестов [П] (`tests/e2e/*.go`)

| Требование | Тест | Что проверяет |
|---|---|---|
| NFR-01 | `TestNFR01_JWTRejected` | Неверные токены → 401: мусор, пустая подпись, чужой ключ, `alg=none`, `alg=HS512`, истёкший, чужие `aud` и `iss`, без `exp`, изменённый `sub`; с E9.7 — также «HS256 с открытым ключом как секретом» и «HS256 прежним общим секретом» (13 видов, `tests/e2e/auth_test.go`) |
| NFR-01 | `TestNFR01_NoSecretsInLogs` | В логах нет паролей и токенов |
| NFR-02 | `TestNFR02_ForeignResources404` | Чужие цель, портфель и операции → 404 |
| NFR-02 | `TestNFR02_NoSensitiveFields` | В ответах нет `password_hash` и т. п. |
| FR-01 | `TestFR01_LoginRateLimit` | 429 после лимита попыток |
| NFR-03 | `TestNFR03_MissingIdempotencyKey`, `_SameKeyDifferentBody409`, `_TenConcurrentSameKey`, `_TimeoutThenRetrySameKey`, `_ConnectionDroppedAfterSend` | Идемпотентность взносов |
| FR-08 | `TestFR08_RepeatLessonOneAchievement` | Достижение выдаётся один раз |
| NFR-04 | `TestNFR04_SQLInjection`, `_BodyTooLarge413`, `_MalformedAndWrongTypes` | Устойчивость к вредному вводу |
| NFR-05 | `TestNFR05_RustStopped` (503 за 1 мс), `_RustTimeout` (503 за 2,002 s), `_RustNotPublished` | Отказ Rust |
| E6 | `TestE6_CircuitBreaker` | После 5 отказов breaker открыт (503 за 0 s); прогноз восстановлен через 4,6 s после готовности Rust |
| FR-03 | `TestFR03_PersistenceAfterRestart` | Данные сохраняются после перезапуска API (с E9 — перезапуск шлюза и всех четырёх сервисов) |
| E9 | `TestE9_ReadyzListsMicroservices` | `/readyz` шлюза: все четыре сервиса, PostgreSQL и Rust — `up` |
| E9 | `TestE9_NetworkSegmentation` | По `compose.yaml`: сети каждого контейнера, `internal` у `services`/`data`/`calc`, нет `env_file`, ключи сервисов — только у шлюза, `JWT_PRIVATE_KEY` — только у auth-service, пароль владельца схемы — только у db-migrate, у Rust нет секретов, `read_only` + `cap_drop: ALL` |
| E9 | `TestE9_DirectCallBypassingGatewayRejected` | Контейнер только в сети `data` вызывает auth, portfolio и learning с валидным JWT → 403; Rust и шлюз из `data` недоступны |
| E9 | `TestE9_ServiceRolesLeastPrivilege` | Сервисы подключены своими ролями; `svc_projection` не читает `users`, `svc_learning` — `password_hash`, `svc_auth` — `virtual_transactions`, `svc_portfolio` не может `DELETE`; `statement_timeout=5s` |
| E9 | `TestE9_ForgedInternalHeadersIgnored` | Клиент присылает поддельные `X-Internal-Signature/Timestamp/Client-Ip` — шлюз их удаляет, запрос обрабатывается штатно |

Ограничение [П]: на локальном стенде проверка закрытости TCP-порта Rust (`TestNFR05_RustNotPublished`) пропускается внутри теста: Rust слушает loopback. Полная проверка выполняется только на Docker-стенде.

### 11.4. Покрытие по уровням [Ф]

- **Go.** Пакетов с модульными тестами — 13. Интеграционные тесты есть в `goals`, `portfolios`, `transactions`, `learning`, `achievements`, `projections`, `server`, `repository`, `ideas`. Тесты используют настоящую БД, на моках нет.
- **Rust.**
  - golden-тесты по эталонам `contracts/fixtures/` (общие с Go);
  - свойства (proptest, `tests/properties.rs:20–60`): при нулевой ставке прирост за месяц равен взносу, расчёт детерминирован, значения неотрицательны.
- **Flutter.** 25 файлов тестов: виджеты всех экранов, роутер, сетевой клиент, контроллер взноса, адаптивность (`test/adaptive`), синхронность фикстур с контрактом.
- **Процент покрытия кода** при аудите не измерялся (`-cover` / `--coverage` не запускались) — **НЕ ЗАПУСКАЛОСЬ**.

### 11.5. Не выполнено при аудите (НЕ ЗАПУСКАЛОСЬ)

| Проверка | Команда | Причина |
|---|---|---|
| Сборка и запуск в Docker, `make test-integration`, `make lint-contracts` при первичном аудите 2026-11-19 | `docker compose up --build -d`, `make …` | Docker Desktop не был запущен. **Выполнено в редакции 2 (раздел 11.6)** |
| `make test-contract`, `make lint` (Rust, Flutter) после E9 | `make test-contract`, `make lint` | Rust, Flutter и контракт-примеры в E9 не менялись; Go-часть `make lint` (gofmt, vet) выполнена на хосте |
| Локальный стенд без Docker после E9 | `bash scripts/local.sh up test`, `run-lite.cmd` | На машине нет `psql` в PATH; скрипты обновлены, но НЕ ЗАПУСКАЛИСЬ |
| Полный нагрузочный тест после E9 (3 прогона × 60 s) | `GATEWAY_RATE_LIMIT_PER_SEC=0 make test-stand && make load-test` | НЕ ЗАПУСКАЛСЯ; выполнен только короткий прогон 1 × 30 s (раздел 12.3) |
| Интеграционный сценарий Flutter на устройстве | `cd mobile && flutter test integration_test/app_flow_test.dart -d <device>` | Эмулятор не запускается по решению владельца: слабый ПК. Последний успешный прогон на устройстве — до E8 [Д] |
| Сборка iOS | `flutter build ios` | Нет macOS/Xcode |
| CI | GitHub Actions | Нет удалённого репозитория |
| Нагрузочное тестирование при первичном аудите | `make load-test` | Требует Docker; результаты (монолит) — раздел 12 [Д] |

### 11.6. Прогон после E9 (редакция 2, 2026-11-20) [П]

**Условия:** коммит `d98aa88`; Windows 11 Home, Git Bash; Go 1.27.4; Docker Desktop 29.9.3 (WSL2, 4 ГБ для Docker). Стенды: одноразовый `compose.test.yaml` (PostgreSQL на tmpfs, шлюз 127.0.0.1:18080) и production-like `compose.yaml` (шлюз 0.0.0.0:8080, ключи из локального `.env`).

| Набор | Точная команда | Пройдено | Провалено | Пропущено | Примечание |
|---|---|---|---|---|---|
| Go, форматирование и статический анализ | `gofmt -l .`; `go vet ./...`; `go vet -tags=integration ./...` (в `services/api-go`); `go vet -tags=e2e ./...` (в `tests/e2e`) | пусто / 0 | — | — | — |
| Go, модульные | `cd services/api-go && go test -count=1 -v ./...` | **118** тестов верхнего уровня (+40 подтестов), 15 пакетов `ok` | 0 | 0 | было 101 до E9 |
| Go, модульные + интеграционные (Docker, `-race`) | `make test-stand && make test-integration` (с `-v` для подсчёта) | **172** (из них 54 — только интеграционные, в т. ч. `TestMicroservicesUserFlowThroughGateway`, `TestMicroserviceRejectsCallsBypassingGateway`) | 0 | 0 | шлюз и 4 сервиса в одном тестовом процессе, у каждого свой ключ |
| E2E против Docker-стенда микросервисов | `make test-e2e-docker` | **24** | 0 | 0 | 37–59 s; было 19 до E9 (+5 тестов E9) |
| Smoke (тестовый стенд) | `make smoke` | `SMOKE OK` | — | — | 7–9 s |
| Приёмка API | `make acceptance` | `ACCEPTANCE OK (шаги 3–14)` | — | — | 16–29 s; шаг 13 перезапускает шлюз и все сервисы |
| Production-like стенд | `make up` → `docker compose ps` → `make smoke-up` | 7 контейнеров healthy (db-migrate — exited 0); опубликован только `gateway 0.0.0.0:8080` | — | — | `SMOKE OK` за 8 s |
| Подбор бумаг через сеть `egress` | `GET /api/v1/investment-ideas/purchase?goal_id=…&amount=100000.00` | 200 (живые данные MOEX) | — | — | `/investment-ideas` — 200 |
| Секреты в окружении контейнеров | `docker inspect microinvest-<svc>-1` | `JWT_PRIVATE_KEY` только у auth-service; 4 `*_SERVICE_KEY` только у gateway; у сервисов — свой `INTERNAL_AUTH_KEY` и `JWT_PUBLIC_KEY` | — | — | — |
| Проверка секретов | `make verify-no-secrets`; негативно — `bash scripts/verify-no-secrets.sh <каталог с подложенным JWT_PRIVATE_KEY>` | OK / exit 1 (ключ найден) | — | — | — |
| OpenAPI | `make lint-contracts` | exit 0 | — | — | — |
| Нагрузка (короткий профиль) | раздел 12.3 | `LOAD TEST OK`, 5 сценариев, 0 % неожиданных ошибок | — | — | ≈ 4 мин |

**Найдено и исправлено при прогоне.** Первый прогон e2e (до правки) дал 23 PASS и 1 FAIL: `TestE9_DirectCallBypassingGatewayRejected` сообщил «Rust доступен из сети data». Причина — не в продукте, а в тестовом стенде: в `compose.test.yaml` контейнер postgres дополнительно подключён к сети `default` (она нужна integration-тестам), где есть и Rust. Тест переписан: обход шлюза теперь проверяется из одноразового контейнера, подключённого только к сети `data` (раздел 16.2, п. 9). В production-like `compose.yaml` postgres находится только в `data` (проверяет `TestE9_NetworkSegmentation`).

---

## 12. Производительность

### 12.1. Фактический замер [Д] (`docs/performance/README.md`, сырые данные — `docs/performance/raw/`)

**Условия.**
- **Дата:** 2026-11-12, 00:58–01:14 MSK; код нагрузки — коммит `ee28ad0`.
- **Машина:** Intel Core i7-8750H, 7,8 ГБ RAM; Docker Desktop 29.9.3 (WSL2, лимит 4 ГБ / 6 CPU).
- **Стенд:** `compose.test.yaml`, PostgreSQL на tmpfs.
- **Генератор нагрузки:** k6 1.0.0 на той же машине.
- **Профиль:** 10 VU, closed model, 3 прогона × 60 s на сценарий, перед этим прогрев 60 s.

Сценарии:
- **A** — `GET /goals`;
- **B** — `GET /portfolios/{id}`;
- **C** — `POST /projections` (Go → Rust);
- **D** — C и A параллельно при остановленном Rust.

| Сценарий | RPS (3 прогона) | p50, мс | p95, мс | p99, мс | Ошибки | CPU Go / Rust / PG, % ядра | RAM Go / Rust / PG, МиБ |
|---|---|---|---|---|---|---|---|
| A | 2903 / 3055 / 2985 | 2,5–2,6 | 6,7–7,2 | 10,6–10,8 | 0 % | 189–212 / 2–3 / 70–81 | ≤ 24 / ≤ 7 / 117 |
| B | 3449 / 3613 / 3934 | 2,0–2,2 | 4,9–5,7 | 7,4–8,9 | 0 % | 149–158 / 1–3 / 97–101 | ≤ 22 / ≤ 9 / ≤ 123 |
| C | 1930 / 1990 / 2069 | 3,9–4,2 | 10,3–11,1 | 14,6–15,9 | 0 % | 242–244 / 45–47 / 0–2 | ≤ 23 / 8 / 119 |
| D: C (Rust остановлен) | 20 | 502,6 | 508,2 | 512,6 | 100 % ожидаемых 503 | — | — |
| D: A параллельно | 3469 | 2,3 | 5,6 | 8,3 | 0 % | 200 / 0 / 76 | 27 / 0 / 122 |

**Выводы автора замера.**
- p95 ≤ 500 мс для A и B подтверждено с большим запасом.
- Узкое место — CPU Go API.
- Отказ Rust не влияет на чтение целей.

**Важно для ВКР.** Замер D выполнен **до** внедрения circuit breaker (этап E6). Тогда каждый 503 занимал ≈ 500 мс из-за тайм-аута соединения. Текущее поведение после E6 проверено e2e-тестом [П]: 503 за 1 мс, при открытом breaker — за 0 s. Однако нагрузочный сценарий D после E6 **не повторялся** (НЕ ЗАПУСКАЛОСЬ).

### 12.2. Измерено при аудите [П]

| Операция | Время |
|---|---|
| `flutter test` (196 тестов) | 31 s |
| e2e (19 тестов) | 28,8 s |
| `acceptance.sh` (12 шагов API) | 20 s |
| `smoke.sh` | 3 s |
| Сборка Rust в release (с нуля для тестов) | 54 s |

Время отклика отдельных эндпоинтов при аудите не замерялось.

### 12.3. Короткий замер после E9 (микросервисы) [П]

**Условия:** 2026-11-20, коммит `d98aa88`; та же машина и тот же сценарий k6, но **сокращённый профиль**: 10 VU, 1 прогон × 30 s, прогрев 10 s. Стенд `compose.test.yaml` с выключенным лимитом шлюза. Команда: `GATEWAY_RATE_LIMIT_PER_SEC=0 make test-stand && RUNS=1 DURATION=30s WARMUP=10s PAUSE=5 LOAD_OUT=tmp/load-e9 bash scripts/load_test.sh`. Сырые данные — `tmp/load-e9/` (вне Git; файлы `docs/performance/raw/` не перезаписывались).

| Сценарий | RPS | p50, мс | p95, мс | p99, мс | Ошибки | CPU, % ядра (среднее) | RAM, МиБ (макс.) |
|---|---|---|---|---|---|---|---|
| A `GET /goals` | 1866 | 4,5 | 9,9 | 14,8 | 0 % | шлюз 111 + portfolio 118, PG 44 | шлюз 18, portfolio 37, PG 126 |
| B `GET /portfolios/{id}` | 2152 | 3,9 | 8,5 | 11,8 | 0 % | шлюз 98, PG 51 | шлюз 18 |
| C `POST /projections` | 1452 | 5,8 | 13,4 | 18,9 | 0 % | шлюз 92 + projection 169, Rust 32 | шлюз 21, projection 29, Rust 8 |
| D: C при остановленном Rust | 1139 | 7,6 | 17,0 | 23,2 | 100 % ожидаемых 503 | шлюз 128 | — |
| D: A параллельно | 941 | 9,5 | 19,4 | 25,7 | 0 % | — | — |

**Сравнение с монолитом (раздел 12.1) [П/Д].**
- Пропускная способность на чтение ниже примерно на 35–40 % (A: ≈ 2 980 → 1 866 RPS; B: ≈ 3 600 → 2 152), прогноз — на ≈ 27 % (≈ 2 000 → 1 452). p95 вырос с 5–11 мс до 8,5–13,4 мс и остаётся намного ниже порога 500 мс.
- Причина [Пр] — цена разбиения: лишний HTTP-переход внутри хоста, чтение и хэширование тела, HMAC-подпись и проверка, повторная проверка JWT (EdDSA дороже HS256) в шлюзе и в сервисе. Суммарно процессы Go тратят больше CPU, чем монолит (A: 229 % против ≈ 200 %).
- Сценарий D после circuit breaker (E6) впервые измерен под нагрузкой: 503 отдаются за p95 17 мс (до E6 — ≈ 508 мс), чтение целей при этом продолжает работать без ошибок.
- Ограничения: один короткий прогон без повторов, генератор нагрузки на той же машине. Столбец «CPU Go» в сводке `scripts/load_summary.sh` после E9 показывает только шлюз; распределение по сервисам выше посчитано по `stats_*.csv`.

### 12.4. Ограничения замеров

- Одна машина, клиент нагрузки на ней же; масштабирование по числу VU не исследовалось.
- БД на tmpfs: замер не учитывает дисковый ввод-вывод.
- Сценарий взносов (запись) и подбор бумаг MOEX под нагрузкой **не тестировались**.
- Производительность мобильного клиента (FPS, время запуска, размер APK) инструментально не измерялась. **[Пр]** Размер release-APK можно получить командой `flutter build apk --release --analyze-size`.

---

## 13. Проектные диаграммы (текстовые спецификации)

Ниже — спецификации по фактическому коду. Изображения не создавались. Более подробные версии с источниками — в `docs/diagram-specs/*.md`: Use Case, Components, Sequence (взнос и прогноз), IDEF0 A-0 и A0, ER. Диаграммы классов, развёртывания и активности приведены только здесь.

### 13.1. UML Use Case

**Акторы**
- **Гость** — неаутентифицированный пользователь.
- **Учащийся** — аутентифицированный пользователь.
- **Сервис расчётов (Rust)** — вторичный, системный.
- **MOEX ISS** — вторичный, внешний.
- **Администратор контента** — разработчик, правит JSON и запускает `coursegen`. Через UI не работает.

**Прецеденты**
- **Гость:**
  - UC1 Зарегистрироваться;
  - UC2 Войти;
  - UC0 Пройти онбординг.
- **Учащийся:**

  | Прецедент | Связи |
  |---|---|
  | UC3 Просмотреть профиль | — |
  | UC4 Выйти | — |
  | UC5 Создать цель | — |
  | UC6 Изменить цель | — |
  | UC7 Просмотреть цели | — |
  | UC8 Просмотреть портфель | — |
  | UC9 Сделать виртуальный взнос | ‹include› UC9a «Подтвердить взнос»; ‹extend› UC9b «Повторить при неизвестном исходе» |
  | UC10 Просмотреть историю операций | — |
  | UC11 Рассчитать сценарий роста | ‹include› «Выполнить расчёт» — актор Rust |
  | UC12 Получить план распределения «Куда вложить» | — |
  | UC13 Подобрать бумаги Мосбиржи | ‹include› «Получить котировки» — актор MOEX ISS; ‹extend› UC11 через «Рассчитать рост» по плану |
  | UC14 Выбрать курс | — |
  | UC15 Изучить урок | — |
  | UC16 Пройти тест | ‹include› «Проверить ответы»; ‹extend› UC17 «Получить достижение» |
  | UC18 Просмотреть достижения | — |
  | UC19 Просмотреть прогресс | — |
  | UC20 Сменить тему | — |

- **Администратор контента:** UC21 «Обновить учебный контент» — вне приложения.

### 13.2. UML Class (доменная модель Go + ключевые классы клиента)

**Доменные сущности** (`internal/*/model.go` и аналоги):

| Класс | Атрибуты |
|---|---|
| `User` | `id: UUID`, `email: string`, `passwordHash: string`, `createdAt` |
| `Goal` | `id`, `userId`, `title`, `targetAmount: Kopecks`, `contributionAmount: Kopecks`, `periodMonths: int`, `createdAt`, `updatedAt` |
| `Portfolio` | `id`, `userId`, `title`, `baseCurrency = RUB`, `totalContributed: Kopecks`, `transactionCount: int` |
| `VirtualTransaction` | `id`, `userId`, `portfolioId`, `amount: Kopecks`, `operationType = CONTRIBUTION`, `idempotencyKey: UUID`, `requestHash: string`, `createdAt` |
| `Course` | `id`, `slug`, `title`, `description`, `displayOrder`, `completionAchievementCode` |
| `Unit` | `id`, `courseId`, `slug`, `title`, `displayOrder` |
| `Module` (урок) | `id`, `unitId`, `slug`, `title`, `summary`, `estimatedMinutes`, `status: locked/available/passed` |
| `LessonCard` | `id`, `kind`, `title`, `body` |
| `Question` | `id`, `prompt`, `explanation` |
| `Option` | `id`, `text`, `isCorrect` (не отдаётся клиенту) |
| `Attempt` | `id`, `userId`, `moduleId`, `score`, `total`, `passed`, `idempotencyKey`, `results[]`, `newAchievements[]` |
| `AchievementDefinition` | `code`, `title`, `description`, `ruleType`, `threshold` |
| `UserAchievement` | `userId`, `code`, `earnedAt`, `sourceAttemptId` |
| `Plan` | `risk`, `horizon`, `allocations[]`, `expectedRatePercent` |
| `Allocation` | `instrument`, `sharePercent`, `monthlyAmount` |
| `Purchase` | `amount`, `plan`, `orders[]`, `classes[]`, `invested`, `cashLeft`, `stale`, `notes[]` |
| `Order` | `kind`, `secId`, `name`, `lots`, `lotPrice`, `cost`, `class`, `sector`, `maturity`, `yield`, `reason` |

**Связи сущностей**
- `User 1—* Goal`, `User 1—1..* Portfolio`, `Portfolio 1—* VirtualTransaction`.
- `Course 1—* Unit 1—* Module 1—* LessonCard`, `Module 1—* Question 1—* Option`.
- `User 1—* Attempt *—1 Module`.
- `User *—* AchievementDefinition` через `UserAchievement`.
- `Purchase 1—1 Plan`, `Purchase 1—* Order`, `Plan 1—* Allocation`.

**Сервисный слой** (по пакетам). Цепочка зависимостей: `Handler → Service → Repository`.
- `AuthService(Hasher, TokenIssuer, RateLimiter, UserRepo)`
- `GoalService`
- `TransactionService(TxRepo)`
- `ProjectionService(CalculationClient)`
- `CalculationClient` ◇— `Breaker`
- `LearningService(AttemptRepo, AchievementService)`
- `IdeasHandler(Market catalogue, MarketClient)`
- `MarketClient` с кэшем `Snapshot{quotes, bonds, weights, fetchedAt, stale}`

**Клиент Flutter**
- `ApiClient` используется классами `AuthRepository`, `GoalsRepository`, `PortfolioRepository`, `ProjectionRepository`, `InvestRepository`, `LearningRepository`, `AchievementsRepository`.
- `SessionController` использует `TokenStorage` (интерфейс; реализация `SecureTokenStorage`).
- `ContributionController` → sealed `ContributionState` с подклассами `Idle`, `Confirming`, `Pending`, `Succeeded`, `Uncertain`, `Failed`.

### 13.3. UML Sequence

**(а) Виртуальный взнос** — `internal/transactions`, `contribution_controller.dart`.

Участники: Пользователь, `ContributeScreen`, `ContributionController`, `ApiClient`, `gateway` (RequireAuth → sanitize → подпись HMAC), `portfolio-service` (проверка подписи → RequireAuth → TransactionHandler → Service → Repository), PostgreSQL (роль `svc_portfolio`).

1. Пользователь вводит сумму → `ContributionController` → `Confirming`.
2. Пользователь подтверждает → контроллер генерирует `key = uuid v4` → `Pending`.
3. `ApiClient` → `POST /portfolios/{id}/transactions` с заголовками `Bearer` и `Idempotency-Key`.
4. Шлюз проверяет JWT, удаляет `X-Internal-*`, подписывает запрос ключом portfolio-service и проксирует его (E9). Сервис проверяет подпись, nonce и тело, затем повторно JWT → `user_id` в контекст.
5. Handler разбирает JSON и сумму → Service считает `request_hash`.
6. Repository:
   - `BEGIN`;
   - `SELECT portfolio FOR SHARE` (`user_id`);
   - `INSERT … ON CONFLICT DO NOTHING`;
   - если записи не было → вставка;
   - `SELECT SUM`;
   - `COMMIT`.
7. Ответ `201 {transaction, portfolio_total}` → контроллер → `Succeeded` → экран обновляет итог.
8. **Альтернатива «тайм-аут или обрыв»:** `Uncertain` → пользователь нажимает «Повторить» → тот же `key` → сервер находит запись, хэш совпал → `200` (та же операция) → `Succeeded`.
9. **Альтернатива «тот же ключ, другое тело»:** `409 IDEMPOTENCY_CONFLICT` → `Failed`.

**(б) Прогноз** — `internal/projections`, `internal/calculation`, Rust `api.rs`, `forecast.rs`.

1. `ProjectionFormScreen` → `POST /projections`.
2. Шлюз → projection-service (подпись HMAC). Сервис валидирует ввод → `Breaker.Allow()`:
   - если breaker открыт → `503` сразу;
   - иначе `CalculationClient` → `POST /internal/v1/calculate` (тайм-аут 2 s).
3. Rust: `validation` → `forecast::calculate` → `200 {points[], final}`.
4. Go `verify()` проверяет 7 инвариантов: при нарушении → `502`; при успехе → `breaker.success` → `200`.
5. **Альтернатива «Rust недоступен или тайм-аут»:** `breaker.failure` → `503 CALCULATION_UNAVAILABLE` → клиент показывает ошибку с кнопкой «Повторить».

**(в) Сдача теста** — `internal/learning/attempts.go`.

1. `QuizScreen` → `POST /learning/modules/{id}/attempts` с `Idempotency-Key`.
2. Service проверяет, что урок открыт (иначе `409 MODULE_LOCKED`), и оценивает ответы.
3. Repository:
   - `BEGIN`;
   - `SELECT users FOR UPDATE`;
   - `INSERT attempt`;
   - `INSERT answers`.
4. `AchievementService.award` (CTE) → `INSERT user_achievements ON CONFLICT DO NOTHING` → `COMMIT`.
5. `201 {score, passed, results, new_achievements}` → `QuizResultScreen`.

**(г) Подбор бумаг** — `internal/ideas`, `internal/market`.

1. `InvestScreen` → `GET /investment-ideas/purchase?goal_id&risk`.
2. Handler получает цель (`user_id`) и сумму портфелей → `MarketClient.Snapshot()`:
   - кэш свежий (< 10 мин) → вернуть его;
   - иначе 3 запроса в MOEX ISS;
   - при ошибке → устаревший снимок (≤ 24 ч), иначе `503`.
3. `Market.Purchase()`: план → кандидаты → лоты → остаток → `200`.

### 13.4. UML Component

| Компонент | Предоставляет | Требует |
|---|---|---|
| `MobileApp` (Flutter) | — | «REST API» |
| `MobileApp` → внутренние компоненты | `UI(features)`, `State(Riverpod)`, `Router`, `ApiClient(dio)`, `SecureStorage` | — |
| `Gateway` (E9) | «REST API» `/api/v1` | «Signed Internal API» каждого сервиса |
| `Gateway` → внутренние компоненты | `gateway` (routes, ratelimit, sanitize, readyz), `svcauth.Sign`, `auth.TokenVerifier`, `httpx`, `config`, `svcrun` | — |
| `AuthService` | «Signed Internal API» (`auth/*`, `me`) | «SQL» (`svc_auth`) |
| `AuthService` → внутренние компоненты | `svcauth.Middleware`, `auth` (Argon2id, лимитер, TokenIssuer с закрытым ключом), `users`, `repository` | — |
| `PortfolioService` | «Signed Internal API» (`goals*`, `portfolios*`, `investment-ideas*`) | «SQL» (`svc_portfolio`), «MOEX ISS HTTP» |
| `PortfolioService` → внутренние компоненты | `svcauth.Middleware`, `goals`, `portfolios`, `transactions`, `ideas`, `market`, `money` | — |
| `ProjectionService` | «Signed Internal API» (`projections`) | «SQL» (`svc_projection`), «Calculation API» |
| `ProjectionService` → внутренние компоненты | `svcauth.Middleware`, `projections`, `calculation` (client + breaker + verify), `goals` (чтение) | — |
| `LearningService` | «Signed Internal API» (`learning/*`, `achievements`) | «SQL» (`svc_learning`) |
| `LearningService` → внутренние компоненты | `svcauth.Middleware`, `learning`, `achievements` | — |
| общее для четырёх сервисов | `server` (router, build), `httpx`, `health`, `config`, `svcrun` | — |
| `CalculationRust` | «Calculation API» `/internal/v1/calculate` | — |
| `CalculationRust` → внутренние компоненты | `api` (axum), `validation`, `forecast`, `model` | — |
| `PostgreSQL` | «SQL» | — |
| `DbMigrate` | — | «SQL» |
| `MOEX ISS` (внешний) | «MOEX ISS HTTP» | — |

Артефакты:
- `contracts/openapi.yaml` — реализует «REST API»;
- `contracts/calculation-openapi.yaml` — реализует «Calculation API».

### 13.5. UML Deployment

| Узел | Тип | Что размещено / к чему подключён |
|---|---|---|
| Смартфон | ‹device›, Android 7.0+ (API 24+) / iOS | `microinvest_edu.apk` → «execution environment» Flutter engine |
| Хост | ‹device›: ПК / сервер (Linux, или Windows + WSL2), Docker Engine | — |
| ↳ `gateway` | контейнер: distroless static, nonroot, read-only, `cap_drop: ALL` | порт 8080 опубликован; сети `edge`, `services` |
| ↳ `auth-service` | контейнер, как выше | сети `services`, `data` |
| ↳ `portfolio-service` | контейнер, как выше | сети `services`, `data`, `egress` |
| ↳ `projection-service` | контейнер, как выше | сети `services`, `data`, `calc` |
| ↳ `learning-service` | контейнер, как выше | сети `services`, `data` |
| ↳ `calculation-rust` | контейнер: distroless cc | порт 8081 только в сети `calc` |
| ↳ `postgres` | контейнер: postgres 16.15-alpine | том `pgdata`; сеть `data` |
| ↳ `db-migrate` | контейнер, однократный запуск | сеть `data` |
| `iss.moex.com` | внешний узел | — |

**Связи**
- Смартфон → `gateway`: HTTP(S)/JSON, порт 8080.
- `gateway` → 4 сервиса: HTTP 8080 с HMAC-подписью (сеть `services`).
- Сервисы → `postgres`: TCP 5432, у каждого своя роль (сеть `data`).
- `projection-service` → `calculation-rust`: HTTP 8081 (сеть `calc`).
- `portfolio-service` → `iss.moex.com`: HTTPS 443 (сеть `egress`).

**Альтернативное размещение (без Docker)**
- Процессы `gateway`, четыре сервиса (порты 8091–8094 на loopback), `calculation-rust` и PostgreSQL работают на одном ПК (`scripts/local.sh`, `run-lite.cmd`).
- Смартфон подключается по USB: `adb reverse tcp:8080` (режим `phone-lite`).

### 13.6. UML Activity

**(а) Виртуальный взнос (клиент + сервер)**

```
[старт] → ввод суммы → <сумма корректна?> —нет→ показать ошибку → (ввод)
  —да→ подтверждение → <подтвердил?> —нет→ [конец]
  —да→ создать ключ → отправить запрос →
    <ответ?>
      201/200 → обновить итог → [конец: успех]
      409/422 → показать ошибку → [конец]
      тайм-аут/обрыв → «Исход неизвестен» → <повторить?> —да→ отправить с тем же ключом
                                                         —нет→ [конец]
```

**(б) Сдача теста с выдачей достижений (сервер)**

```
[старт] → <урок открыт?> —нет→ 409 → [конец]
 —да→ <ответы валидны?> —нет→ 422 → [конец]
 —да→ посчитать score → начать транзакцию → заблокировать пользователя →
 <ключ уже был?> —да→ <хэш совпал?> —да→ вернуть сохранённое (200) → [конец]
                                    —нет→ 409 → [конец]
 —нет→ сохранить попытку и ответы → <passed?> —нет→ COMMIT → 201 → [конец]
 —да→ вычислить заслуженные достижения → вставить новые → COMMIT → 201 (+new_achievements) → [конец]
```

**(в) Подбор бумаг (сервер)**

```
[старт] → определить срок и сумму → построить план долей →
для каждого класса: <есть бумаги?> —нет→ перенести долю в денежный рынок
                                   —да→ выбрать бумаги по правилам класса
→ купить целые лоты в пределах целей → добрать по лоту в отстающие →
остаток в фонд денежного рынка → сформировать итоги и примечания → [конец]
```

### 13.7. IDEF0 A-0 (контекст)

**Функция A0:** «Обучать микроинвестированию через виртуальные накопления и курсы».

| Стрелка | Элементы |
|---|---|
| **Вход (I)** | I1 — регистрационные данные; I2 — параметры целей; I3 — суммы виртуальных взносов; I4 — параметры сценария роста; I5 — ответы на тесты; I6 — выбор риск-профиля |
| **Управление (C)** | C1 — правила валидации и лимиты (OpenAPI-контракт, CHECK БД); C2 — модель сложного процента; C3 — правила прохождения (`PASS_PERCENT` 60 %, последовательное открытие); C4 — правила достижений; C5 — таблица распределения долей и справочник рынка; C6 — требования безопасности (JWT EdDSA, Argon2id, rate limit, подпись межсервисных запросов, роли БД); C7 — учебный контент курсов |
| **Выход (O)** | O1 — сессия (JWT); O2 — состояние целей и портфеля; O3 — история операций; O4 — расчётный сценарий; O5 — результаты тестов и разбор; O6 — достижения и прогресс; O7 — план распределения и список бумаг; O8 — сообщения об ошибках |
| **Механизмы (M)** | M1 — мобильное приложение Flutter; M2 — Go-часть (с E9: шлюз и 4 микросервиса — M2a auth, M2b portfolio, M2c projection, M2d learning); M3 — Rust calculation; M4 — PostgreSQL; M5 — данные MOEX ISS; M6 — Docker / локальный стенд |

### 13.8. IDEF0 A0 (декомпозиция)

| Код | Функция | Вход | Управление | Выход | Механизм |
|---|---|---|---|---|---|
| A1 | Управлять доступом | I1 | C1, C6 | O1, O8 | M1, M2a (`auth`), M4 |
| A2 | Управлять целями | I2, O1 | C1 | O2 (цели) | M1, M2b (`goals`), M4 |
| A3 | Вести виртуальные накопления | I3, O1 | C1, идемпотентность | O2 (портфель), O3 | M1, M2b (`transactions`), M4 |
| A4 | Рассчитывать сценарий роста | I4, O2 | C2, C1 | O4, O8 (503) | M2c (`projections`, `calculation`), M3 |
| A5 | Формировать инвестиционные рекомендации | I6, O2, O3 (сумма) | C5 | O7 → (ставка) в A4 | M2b (`ideas`, `market`), M5 |
| A6 | Обучать и награждать | I5, O1 | C3, C4, C7 | O5, O6 | M1, M2d (`learning`, `achievements`), M4 |

**Связи между блоками**
- A1 передаёт O1 (сессию) в A2, A3, A5 и A6.
- A2 передаёт цель (срок) в A5.
- A3 передаёт итог накоплений в A5 и A4 (как начальную сумму).
- A5 передаёт ориентир ставки в A4.

Совпадает с `docs/diagram-specs/IDEF0_A0.md` по составу из 6 функций; формулировки здесь сверены с кодом на 2026-11-19.

---

## 14. Результаты разработки

### 14.1. Реализовано (подтверждено кодом и тестами)

- **Серверная часть.**
  - Микросервисная система (E9): API-шлюз и 4 Go-сервиса (auth, portfolio, projection, learning), stateless Rust-сервис расчётов, PostgreSQL с отдельной ролью на сервис. Границы ответственности закреплены ADR (`docs/adr/001–004`).
  - 23 маршрута API (+ fallback 404), контракт OpenAPI и контрактные тесты.
- **Безопасность и надёжность.**
  - Аутентификация (Argon2id + JWT EdDSA, выпуск токенов только в auth-service), ограничение перебора; изоляция данных пользователей (404 на чужое).
  - Межсервисная безопасность (E9): HMAC-подпись запросов шлюза с ключом на сервис и одноразовым nonce, сегментация сетей, роли БД с минимальными правами, секреты поимённо, лимит запросов на IP в шлюзе.
  - Идемпотентные денежные операции и попытки тестов, проверенные на гонках и разрывах соединения.
  - Изоляция отказов: Rust → 503 только для прогнозов; MOEX → 503 только для подбора бумаг (с устаревшим кэшем до 24 ч). Circuit breaker.
- **Функциональность.**
  - Точная денежная арифметика без float на всех уровнях.
  - Обучающая подсистема: 3 курса, 12 разделов, 45 уроков, последовательное открытие, разбор ответов; 18 достижений только за обучение.
  - Модуль «Куда вложить»: распределение по горизонту и риску, подбор реальных бумаг Мосбиржи целыми лотами с диверсификацией по классам, управляющим и секторам.
- **Мобильный клиент:** 18 экранов, светлая и тёмная темы, устойчивость к сетевым ошибкам, лёгкий режим; Android и iOS (iOS не собран).
- **Проверки:** 101 модульный и 52 интеграционных теста Go, 35 тестов Rust, 196 тестов Flutter, 19 e2e, 2 контрактных, smoke и приёмочный сценарий — все прошли 2026-11-19 **[П]**. После E9: 118 модульных и 54 интеграционных теста Go, 24 e2e на Docker-стенде микросервисов, smoke и приёмка — все прошли 2026-11-20 **[П]**.

### 14.2. Частично реализовано или не проверено

| Пункт | Состояние |
|---|---|
| iOS | Платформа добавлена, сборка не выполнялась (нет Xcode) |
| Интеграционный UI-сценарий на устройстве | Тест есть, после E8 НЕ ЗАПУСКАЛОСЬ |
| CI | Конфигурация есть, ни разу не выполнялась |
| Docker-стенд | После E9 поднят и проверен (раздел 11.6) |
| Локальный стенд без Docker после E9 | Скрипты обновлены под 5 Go-процессов, НЕ ЗАПУСКАЛИСЬ (нет `psql` в PATH) |
| Нагрузочный тест после E9 | Только короткий прогон (1 × 30 s): 0 % ошибок, p95 ≤ 13,4 мс, RPS ниже монолита на 27–40 % (раздел 12.3); полный профиль не повторялся |
| Таблицы `instruments`, `positions` | Созданы в схеме, не используются |
| Нагрузочный тест после circuit breaker (E6) | Не повторялся |
| Этап E7 «повторная приёмка v1.1» | NOT STARTED |

### 14.3. Выявленные дефекты и замечания аудита [Ф]

1. **`HALF_COURSE`** выдаётся за 9 уроков (`achievements/service.go:31–39`). После расширения до 45 уроков это уже не «половина курса». Смысловое несоответствие названия правилу.
2. **Пример `contracts/examples/progress.response.200.json`** содержит устаревшие числа (33 урока / 9 разделов).
3. **`internal/ideas/market_reference.json`** (ключевая ставка, ориентиры доходности) обновляется вручную, автоматической актуализации нет.
4. **Часть утверждений учебного курса** (ИИС, ЛДВ) помечена в `docs/LEARNING_CONTENT_SOURCES.md` как «не сверено».
5. **`make test-e2e-local`** на Windows падает, если стенд уже запущен: пересборка занятого `.exe` (раздел 11.2).
6. **Минимальная версия Android 7.0** — очень старые устройства (Android 4.x) не поддерживаются.

### 14.4. Возможные направления развития [Пр]

- Refresh-токены и серверный logout; общий стор для rate limiter (Redis) при нескольких репликах сервисов.
- mTLS между шлюзом и сервисами при развёртывании на нескольких хостах; ротация ключей JWT по `kid` без разлогина пользователей.
- Реальные позиции портфеля: задействовать `instruments` и `positions`, учитывать виртуальную «покупку» подобранных бумаг.
- Автоматическое обновление справочника ставок из открытых источников ЦБ РФ.
- Повторный нагрузочный тест с записью (взносы) и с подбором MOEX; измерение размера APK и времени запуска.
- Запуск CI на удалённом репозитории; сборка iOS на macOS.

---

## 15. Материалы для ВКР

### 15.1. Для главы 2 «Проектирование и реализация»

**Обоснование выбора технологий** (по факту использования в коде):

| Технология | Где используется | Обоснование |
|---|---|---|
| **Flutter** | Клиент | Один код на Android и iOS (обе платформы есть в репозитории); Material 3; тестирование виджетов без устройства — так получены 196 тестов и 36 скриншотов |
| **Go** | API-шлюз и 4 микросервиса | Стандартная библиотека даёт маршрутизатор с методами и параметрами пути — внешних веб-фреймворков нет, 4 прямые зависимости (`go.mod`); статический бинарник в distroless; по замеру ≤ 27 МиБ RAM |
| **Rust + rust_decimal** | Расчёт прогноза | Точная десятичная арифметика и отсутствие состояния; проверка свойств (proptest); ≤ 9 МиБ RAM по замеру |
| **PostgreSQL** | Хранение данных | Транзакции, `CHECK`/FK, `ON CONFLICT`, блокировки `FOR UPDATE` / `FOR SHARE`, `numeric` для денег |
| **Docker Compose** | Развёртывание | Воспроизводимый запуск одной командой |

**Ключевые проектные решения** — каждое сопровождается ссылкой на файл:
1. Граница сервисов: Rust stateless, Go — владелец данных (ADR-001); Go-часть — шлюз и 4 микросервиса с общей БД и раздельными ролями (ADR-004, раздел 2).
2. Деньги — целые копейки и десятичные строки (раздел 7.1).
3. Идемпотентность через уникальный ключ и хэш запроса (раздел 7.4).
4. Достижения в одной транзакции с попыткой (раздел 7.5).
5. Изоляция отказов и circuit breaker (разделы 2.3, 7.3).
6. Эвристика диверсификации с покупкой целыми лотами (раздел 7.6).
7. 404 вместо 403 для чужих ресурсов (раздел 9).
8. Доверие между сервисами: подпись HMAC с nonce, асимметричный JWT, сегментация сетей и роли БД (раздел 9.3).

**Таблицы для вставки:** 2.1 (компоненты), 5.2 (схема БД), 6.2 (API), 8.3 (экраны), 9.1 (безопасность), 10.1 (развёртывание).

**Листинги-кандидаты** (короткие и показательные):
- `services/calculation-rust/src/forecast.rs:38–77` — формула;
- `services/api-go/internal/transactions/repository.go:90–172` — идемпотентная транзакция;
- `services/api-go/internal/ideas/ideas.go:92–113` — таблица долей;
- `services/api-go/internal/ideas/purchase.go:180–232` — покупка лотами;
- `services/api-go/internal/server/router.go:50–106` — маршруты и middleware;
- `services/api-go/internal/gateway/routes.go:28–45` — таблица маршрутизации шлюза;
- `services/api-go/internal/svcauth/svcauth.go:73–113` — каноническая строка и подпись запроса;
- `db/scripts/service_roles.sql` — роли сервисов с минимальными правами;
- `mobile/lib/core/router/router.dart:18–47` — защита маршрутов;
- `mobile/lib/features/portfolio/application/contribution_controller.dart` — состояния взноса.

**Рисунки** (строит автор по разделу 13 и `docs/diagram-specs`):
- Use Case;
- Component;
- Deployment;
- ER;
- Sequence «взнос» и «прогноз»;
- Activity «тест»;
- IDEF0 A-0 и A0;
- скриншоты из `docs/screenshots/app/`: главная, «Куда вложить», урок, результат теста, прогноз — в светлой и тёмной теме.

### 15.2. Для главы 3 «Тестирование и оценка результатов»

**Методика:** пирамида тестов.
- Модульные тесты Go, Rust и Flutter.
- Интеграционные тесты Go с настоящей PostgreSQL и Rust.
- Контрактные тесты (OpenAPI ↔ примеры).
- E2E против запущенного стенда: безопасность, идемпотентность, отказы.
- Smoke и приёмочный сценарий.
- Нагрузочное тестирование k6.

**Таблицы для вставки**
- **11.2** — результаты прогона 2026-11-19 с точными командами.
- **11.3** — соответствие требований (FR/NFR) e2e-тестам.
- **12.1** — нагрузка: p95 7,2 / 5,7 / 11,1 мс для A / B / C при 10 VU, 0 % ошибок (монолит).
- **12.3** — нагрузка после E9: p95 9,9 / 8,5 / 13,4 мс; цена разбиения в пропускной способности.

**Ключевые количественные результаты [П/Д]**

| Показатель | Значение |
|---|---|
| Автоматических тестов, прошедших при аудите | 406 = 153 Go + 35 Rust + 196 Flutter + 19 e2e + 2 contract, + 27 подтестов Go; провалов 0 (2026-11-19). После E9 (2026-11-20): Go 172 (+40 подтестов), e2e 24; Rust, Flutter и контрактные тесты не менялись |
| Безопасность межсервисного взаимодействия (E9) | 403 для запросов в обход шлюза, с изменённым телом, путём, токеном, IP или ключом идемпотентности и для повтора; закрытый ключ JWT — в 1 контейнере из 5 Go-контейнеров |
| Идемпотентность | 10 параллельных запросов с одним ключом → 1 операция; повторы после тайм-аутов и разрывов не создают дублей |
| Отказ Rust | 503 за 1 мс; breaker открывается после 5 отказов; восстановление через 4,6 s после готовности Rust |
| Нагрузка | До ≈ 3 900 RPS на чтение на ноутбуке при p95 < 8 мс (монолит) [Д]; после E9 — ≈ 2 150 RPS при p95 8,5 мс (короткий прогон) [П] |
| Ресурсы | Go ≤ 27 МиБ, Rust ≤ 9 МиБ, PostgreSQL ≤ 123 МиБ RAM [Д] |

**Ограничения, которые стоит честно указать в ВКР:** разделы 11.5 и 12.4 — что не запускалось и почему.

**Соответствие цели работы.**
- Приложение реализует учебную (не реальную) модель микроинвестирования.
- Геймификация привязана только к обучению.
- Рекомендации по распределению носят ознакомительный характер — дисклеймеры есть в ответах API.

### 15.3. Существующие документы проекта, пригодные как приложения

| Документ | Содержание |
|---|---|
| `docs/ARCHITECTURE.md` | Архитектура |
| `docs/SECURITY.md` | Модель угроз и чек-лист |
| `docs/TEST_REPORT.md` | История прогонов по этапам |
| `docs/MVP_ACCEPTANCE.md` | Приёмка MVP |
| `docs/THESIS_EVIDENCE.md` | Доказательства для ВКР |
| `docs/performance/README.md` | Нагрузка |
| `docs/adr/` | Архитектурные решения (ADR-004 — микросервисы) |
| `docs/stages/E9-go-microservices.md` | Инструкция этапа E9 |
| `docs/diagram-specs/` | Спецификации диаграмм |
| `docs/DESIGN.md` | Дизайн-система |
| `docs/LEARNING_CONTENT_SOURCES.md` | Источники учебного контента |

Перед цитированием сверяйте даты: часть чисел в них относится к прошлым этапам. Например, до E8 было 33 урока.

---

## 16. Этап E9: разбиение Go-части на микросервисы и усиление безопасности (журнал изменений)

**Заказ владельца (2026-11-20):** разбить Go-часть на микросервисы, сохранить работоспособность приложения, усилить безопасность и отразить все изменения в этом отчёте. Инструкция этапа — `docs/stages/E9-go-microservices.md`, решение — `docs/adr/004-go-microservices.md`.

### 16.1. Итог [Ф/П]

- Один процесс `api-go` заменён пятью: `gateway` и `auth-service`, `portfolio-service`, `projection-service`, `learning-service` (один Go-модуль, общий код в `internal/`).
- Публичный контракт (`contracts/openapi.yaml`, 20 путей) не изменился: мобильный клиент, smoke, приёмка и e2e работают против того же порта.
- Транзакции остались атомарными: регистрация с портфелем, взнос, попытка теста с достижениями выполняются в одной транзакции PostgreSQL внутри одного сервиса.
- Безопасность усилена на пяти уровнях: подпись межсервисных запросов (с защитой от повтора), асимметричные JWT, сегментация сетей, роли БД с минимальными правами, секреты поимённо.
- Все автоматические проверки зелёные на Docker-стенде микросервисов (раздел 11.6). Объём изменений E9: 60 файлов, +3 160 / −506 строк (`git diff --stat 86207fa~1 d98aa88`).

### 16.2. Перечень изменений

| № | Коммит | Изменение | Файлы | Зачем | Проверка **[П]** |
|---|---|---|---|---|---|
| 1 | `86207fa` E9.1 | API-шлюз: маршрутизация по таблице, ранняя проверка JWT, лимит на IP, гигиена путей и заголовков, агрегированный `/readyz`, `503 SERVICE_UNAVAILABLE` | `internal/gateway/*`, `cmd/gateway` | единственная точка входа вместо монолита | `go test ./internal/gateway` |
| 2 | `86207fa` E9.1 | Четыре микросервиса: каждый собирает только свои маршруты и зависимости (`server.Build` по `cfg.Service`) | `cmd/*-service`, `internal/server/build.go`, `router.go` | разделение по владению данными и внешним зависимостям | `TestEveryOperationServedOnlyByItsMicroservice` |
| 3 | `86207fa` E9.1 | HMAC-SHA256 подпись «шлюз → сервис», ключ на сервис; IP клиента — только в подписанном заголовке | `internal/svcauth/*`, `httpx/context.go`, `auth/handler.go` | запрет обхода шлюза и подделки IP | `svcauth` `TestRejected` (11 случаев) |
| 4 | `86207fa` E9.1 | Конфигурация по сервисам: каждый процесс требует только свои переменные, ключи ≥ 32 байт, разные, не примеры в prod | `internal/config/*` | принцип минимальных секретов | `TestLoadServiceRequirements` |
| 5 | `86207fa` E9.1 | Общий запуск процесса: JSON-логи с полем `service`, повтор подключения к БД, тайм-ауты HTTP-сервера, graceful shutdown, `healthcheck` | `internal/svcrun` | одинаковое поведение пяти процессов | e2e, `make up` |
| 6 | `86207fa` E9.1 | Заголовки `Content-Security-Policy` и `Cross-Origin-Resource-Policy` | `internal/httpx/middleware.go` | защита ответов API от встраивания | `TestForwardSignsAndPassesClientIP` |
| 7 | `446683b` E9.2 | Роли PostgreSQL `svc_auth`, `svc_portfolio`, `svc_projection`, `svc_learning` с правами только на свои таблицы, лимитами соединений и тайм-аутами; проверка прав после каждой миграции | `db/scripts/service_roles.sql`, `assert_service_roles.sql`, `migrate.sh` | компрометация одного сервиса не раскрывает чужие данные | db-migrate OK; `TestE9_ServiceRolesLeastPrivilege` |
| 8 | `66b3473` E9.3 | Один Dockerfile с аргументом `SERVICE`; 5 сетей Compose (3 — internal); наружу только шлюз; без `env_file`; `cap_drop: ALL`, `pids_limit`, `mem_limit`; лимит шлюза по умолчанию 50/с, всплеск 100 | `services/api-go/Dockerfile`, `compose*.yaml`, `.env.example` | изоляция сетей и секретов | `docker compose config -q`; `TestE9_NetworkSegmentation`; `TestNFR05_RustNotPublished` |
| 9 | `1483564` E9.4 | Makefile, smoke, приёмка, нагрузка, сбор доказательств, `scripts/local.sh`, `run-lite.cmd` — под 5 Go-процессов; 5 новых e2e; integration-тест стека «шлюз + 4 сервиса». **Исправление при прогоне:** `TestE9_DirectCallBypassingGatewayRejected` ложно падал на тестовом стенде (postgres там дополнительно в сети `default` вместе с Rust) — проверка перенесена в одноразовый контейнер, подключённый только к сети `data` | `Makefile`, `scripts/*`, `run-lite.cmd`, `tests/e2e/*`, `internal/gateway/stack_integration_test.go` | приложение работает как прежде; доказательства изоляции | e2e 24/24; smoke; acceptance |
| 10 | `f27a95c` E9.6 | **Усиление: защита от повтора.** Найдено при ревью: подписанный запрос можно было повторить в окне ±30 s (а `X-Request-ID` шлюз принимает от клиента, поэтому годиться в nonce не мог). Добавлен одноразовый 128-битный nonce в подпись (формат `v2`) и кэш принятых nonce на 60 s с потолком 200 000 (при переполнении — отказ) | `internal/svcauth/svcauth.go`, `svcauth_test.go` | перехват трафика в сети `services` не даёт повторить взнос или попытку | `TestReplayRejected`, `TestNonceRequiredAndUnique`, `TestNonceCacheBounded` |
| 11 | `d98aa88` E9.7 | **Усиление: JWT на EdDSA (Ed25519).** Найдено при ревью: после разбиения общий секрет HS256 оказался в пяти контейнерах — взлом любого позволял выпускать токены за любого пользователя. Теперь закрытый ключ только у auth-service, остальные получают открытый (`NewTokenVerifier`) и выпускать токены не могут; конфигурация отклоняет закрытый ключ у других процессов и примерную пару в prod; разрешён только `alg=EdDSA`; добавлена утилита `cmd/jwtkeygen` | `internal/auth/jwt.go`, `internal/config/config.go`, `internal/server/build.go`, `internal/gateway/gateway.go`, `cmd/jwtkeygen`, `compose*.yaml`, `.env.example` | минимизация последствий компрометации сервиса | `TestVerifierCannotIssue`, `TestJWTKeysLeastPrivilege`, `TestParseRejects` («HS256 with public key»), e2e `TestNFR01_JWTRejected` |
| 12 | `d98aa88` E9.7 | `run-lite.cmd` загружает весь `.env` в окружение: без правки закрытый ключ JWT попал бы во все сервисы и шлюз, и новая проверка конфигурации остановила бы их. Ключ и `DATABASE_URL` очищаются для всех, кроме нужных процессов; `scripts/local.sh` передаёт `JWT_PRIVATE_KEY` только auth-service | `run-lite.cmd`, `scripts/local.sh` | тот же принцип минимальных секретов на стенде без Docker | `bash -n`; запуск НЕ ВЫПОЛНЯЛСЯ (нет `psql`) |
| 13 | `d98aa88` E9.7 | Сканер секретов ищет `JWT_PRIVATE_KEY` со значением в Git, каталогах доказательств и APK; разрешены только примерный (`.env.example`) и тестовый (`compose.test.yaml`) ключи; CI и `ci-local.sh` проверяют APK на `JWT_PRIVATE_KEY` | `scripts/verify-no-secrets.sh`, `scripts/ci-local.sh`, `.github/workflows/ci.yml` | новый тип секрета не должен утечь | `make verify-no-secrets` → OK; негативная проверка → exit 1 |
| 14 | `d98aa88` E9.7 | Документация запуска: `JWT_SECRET` и `api-go` заменены на ключи EdDSA и пять сервисов | `README.md`, `OVERVIEW.md`, `docs/RUNBOOK.md`, `run.sh`, `contracts/openapi.yaml` (описание `bearerAuth`) | воспроизводимость по README | `make lint-contracts` → 0 |
| 15 | E9.5 | Архитектура, модель угроз, ADR-004, этот отчёт (редакция 2), инструкция и отчёт этапа | `docs/ARCHITECTURE.md`, `docs/SECURITY.md`, `docs/adr/004-go-microservices.md`, `THESIS_TECHNICAL_REPORT.md`, `docs/stages/E9-*.md`, `docs/IMPLEMENTATION_STATUS.md`, `docs/TEST_REPORT.md` | документы соответствуют коду | ревью |

Вне Git: в локальном `.env` владельца удалён `JWT_SECRET` и сгенерирована новая пара `JWT_PRIVATE_KEY`/`JWT_PUBLIC_KEY` (`go run ./cmd/jwtkeygen`). Резервная копия прежнего `.env` — во временном каталоге сессии.

### 16.3. Распределение секретов на production-like стенде [П]

`docker inspect microinvest-<svc>-1 --format '{{range .Config.Env}}…'` (выведены только имена переменных):

| Контейнер | Ключи JWT | Ключи подписи | Пароль БД |
|---|---|---|---|
| `gateway` | `JWT_PUBLIC_KEY` | `AUTH_/PORTFOLIO_/PROJECTION_/LEARNING_SERVICE_KEY` | нет |
| `auth-service` | `JWT_PRIVATE_KEY`, `JWT_PUBLIC_KEY` | `INTERNAL_AUTH_KEY` (свой) | роль `svc_auth` |
| `portfolio-service`, `projection-service`, `learning-service` | `JWT_PUBLIC_KEY` | `INTERNAL_AUTH_KEY` (свой) | своя роль |
| `calculation-rust` | нет | нет | нет |

### 16.4. Влияние на пользователей и эксплуатацию

- Токены, выданные до E9.7 (HS256), отклоняются: клиент получает 401, сбрасывает сессию и показывает экран входа (`mobile/lib/core/network/api_client.dart:54`). Данные пользователя не затрагиваются; TTL токена и так 15 минут.
- Для нового развёртывания в `.env` нужны: пара ключей JWT, четыре пароля ролей БД и четыре ключа подписи (шаблон и команды генерации — `.env.example`).
- Ротация ключа подписи сервиса или пароля роли — правка `.env` и `docker compose up -d` (роли пересоздаются идемпотентно при каждом запуске db-migrate).

### 16.5. Остаточные риски E9

- Полный нагрузочный тест после разбиения **НЕ ЗАПУСКАЛСЯ**; короткий прогон (раздел 12.3) показал снижение пропускной способности на 27–40 % при p95 ≤ 13,4 мс и 0 % ошибок.
- Локальные стенды без Docker (`scripts/local.sh`, `run-lite.cmd`) после E9 **НЕ ЗАПУСКАЛИСЬ**; в них нет сетей и ролей БД (раздел 9.2).
- Утечка закрытого ключа JWT из auth-service по-прежнему критична; отзыва отдельных токенов нет.
- Межсервисный трафик без TLS — допустимо только на одном хосте.
- Повтор подписанного запроса при сетевом сбое внутри транспорта Go (автоматический retry `http.Transport` для идемпотентных запросов) получит 403 вместо ответа [Пр]; для изменяющих операций клиент повторяет запрос с тем же `Idempotency-Key`, и шлюз подписывает его заново.

---

*Отчёт составлен по состоянию репозитория на коммите `806b6d3` (редакция 1) и обновлён после этапа E9 по коммиту `d98aa88` (редакция 2, раздел 16). Логи прогонов — вне Git.*
