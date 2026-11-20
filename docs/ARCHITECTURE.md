# Архитектура MicroInvest Edu

> Документ описывает **фактическую** архитектуру. Плановая — §2 мастер-плана и глава 2 ВКР. Любое расхождение фиксируется в разделе «Отклонения от плана» и в ADR.

## 1. Схема развёртывания

С E9 Go-часть — API-шлюз и четыре микросервиса ([ADR-004](adr/004-go-microservices.md)).

```text
[Flutter mobile app (Android MVP)]
      | HTTPS (REST/JSON, Authorization: Bearer)              сеть edge
      v
[gateway :8080 — единственный публичный порт: JWT, лимит на IP, гигиена путей, подпись HMAC]
      |  HTTP + X-Internal-Signature (ключ на сервис)          сеть services (internal)
      +-------------------+---------------------+----------------------+
      v                   v                     v                      v
[auth-service]   [portfolio-service]   [projection-service]   [learning-service]
 users            goals, portfolios,     проверка goal_id      курсы, попытки,
                  взносы, ideas          + Rust                достижения
      |                   |   \ egress           |  \ calc (internal)     |
      |  SQL, своя роль   |    v                 |   v                    |
      +--------> [PostgreSQL] <------------------+  [Rust Calculation :8081] |
                 сеть data (internal)  <--------------------------------------+
                          [MOEX ISS] (интернет, только portfolio-service)
```

## 2. Узлы и ответственность

| Узел | Технологии | Ответственность |
|---|---|---|
| Мобильный клиент | Flutter / Dart, Riverpod, Dio, go_router | UI, навигация, состояние запросов, хранение access-token в secure storage, отображение ошибок |
| `gateway` | Go, `net/http`, `httputil.ReverseProxy` | Единственный вход: маршрутизация `/api/v1/*` по `internal/gateway/routes.go`, ранняя проверка JWT, лимит запросов на IP, лимит тела, отказ «грязным» путям, удаление `X-Internal-*` клиента, HMAC-подпись запроса ключом сервиса, агрегированный `/readyz`. БД нет |
| `auth-service` | Go, `database/sql` + pgx | Регистрация (пользователь + учебный портфель в одной транзакции), вход, лимит попыток, `GET /me` |
| `portfolio-service` | Go | Цели, портфели, идемпотентные взносы, «Куда вложить» и подбор бумаг (MOEX ISS) |
| `projection-service` | Go | Прогнозы: проверка владения `goal_id`, вызов Rust через circuit breaker, проверка ответа |
| `learning-service` | Go | Курсы, уроки, попытки тестов, выдача достижений в той же транзакции |
| Расчётный сервис | Rust, axum, tokio, rust_decimal | Детерминированная десятичная арифметика прогноза; без состояния |
| СУБД | PostgreSQL | Единственное постоянное бизнес-хранилище |
| Инфраструктура | Docker Compose | PostgreSQL + миграции и роли + Rust + шлюз + 4 сервиса, healthchecks, 5 сетей |
| Контракты | OpenAPI 3.1 | Публичный (`/api/v1`, обслуживает шлюз) и внутренний (`/internal/v1`) API |

## 3. Архитектурные правила

1. Flutter не подключается к PostgreSQL, Rust или микросервисам — только к шлюзу.
1a. Микросервис принимает `/api/*` только с подписью шлюза; сервисы не вызывают друг друга.
1b. Каждый сервис ходит в БД своей ролью и видит только свои таблицы (`db/scripts/service_roles.sql`).
2. Rust не знает о пользователях, токенах, портфелях и БД; не получает PII.
3. Go владеет всеми транзакциями и авторизацией; распределённых транзакций Go/Rust нет.
4. Виртуальный взнос и попытка теста не вызывают Rust.
5. Недоступность Rust → контролируемый `503` только у прогнозов.
6. Без Kafka/RabbitMQ/gRPC/Kubernetes/Redis в MVP.
7. Порт Rust не публикуется на хосте в production-like Compose.
8. Структурированные JSON-логи без паролей, токенов и секретов.

## 4. Решения уровня реализации

Принятые по умолчанию решения перечислены в §0.1 мастер-плана («Реализационные решения»). По мере реализации здесь фиксируется, где именно они воплощены (файлы, контракты).

| Решение | Статус | Где зафиксировано / реализовано |
|---|---|---|
| Граница Go/Rust — два процесса по HTTP | принято | [ADR-001](adr/001-service-boundary.md) |
| JWT — EdDSA (Ed25519): закрытый ключ только у auth-service, остальные проверяют открытым; подпись «шлюз → сервис» v2 с одноразовым nonce (защита от повтора) | реализовано (E9.6, E9.7) | `internal/auth/jwt.go`, `internal/svcauth`, `cmd/jwtkeygen`, [ADR-004](adr/004-go-microservices.md) |
| Go-часть — шлюз и 4 микросервиса, общая БД с раздельными ролями, подпись HMAC «шлюз → сервис» | принято (2026-11-20, E9) | [ADR-004](adr/004-go-microservices.md); `internal/{gateway,svcauth,svcrun}`, `cmd/*`, `compose.yaml` |
| `/readyz` шлюза: опрос `/readyz` всех сервисов (1,5 s); `ready` — только если готовы все; `components.postgres` — `up`, если все сервисы видят БД; `components.calculation` — по данным projection (информационно) | реализовано (E9) | `internal/gateway/gateway.go` |
| Сервис за шлюзом недоступен → `503 SERVICE_UNAVAILABLE` только для его маршрутов; тайм-ауты шлюза: соединение 1 s, заголовки ответа 10 s | реализовано (E9) | `internal/gateway/gateway.go` |
| Серия дней (E2) удалена | принято (2026-11-16) | [ADR-002](adr/002-remove-learning-streak.md) |
| Миграции — golang-migrate + psql для seed в отдельном job `db-migrate` (образ `db/Dockerfile`: postgres 16.15 + migrate v4.18.3) | контракт (P1) | `db/Dockerfile`, `db/scripts/migrate.sh`, `compose.yaml` |
| 201 — новая операция, 200 — идемпотентный повтор (взносы и попытки тестов) | реализовано (P4, P6) | `contracts/openapi.yaml` (`createContribution`, `createAttempt`); `internal/transactions/handler.go`, `internal/learning/handler.go` |
| Баланс в ответе на повтор — текущий снимок (`current_total_contributed`), не исторический: `id`/`amount`/`created_at` операции неизменны, сумма считается `SUM` в той же транзакции и может вырасти, если между повторами были другие взносы. Снимок ответа не хранится | реализовано (P4) | `ContributionResponse`; `Repository.Contribute`; тест `TestContributionCreateAndReplay` |
| Идемпотентность взноса: одна транзакция READ COMMITTED — `SELECT … FOR SHARE` владения портфелем → `INSERT … ON CONFLICT (user_id, idempotency_key) DO NOTHING` → чтение существующей строки и сравнение `request_hash` (иное → 409) → `SUM`. Предварительной проверки ключа вне транзакции нет. `request_hash` = SHA-256 от `v1\nuser_id\nportfolio_id\nCONTRIBUTION\nсумма(2 знака)`; ключ в хэш не входит | реализовано (P4) | `internal/transactions/{hash,repository}.go` |
| Порядок проверок POST взноса: токен (401) → `Idempotency-Key` (422) → UUID портфеля (422) → тело (400/413/422) → владение (404) → идемпотентность (200/409). Владение проверяется до сравнения ключа, поэтому чужой портфель всегда 404 | реализовано (P4) | `internal/transactions/handler.go` |
| Деньги в Go — `money.Kopecks` (`int64` копеек); в SQL передаются строкой с `::numeric`, читаются `::text`; агрегаты — `numeric(16,2)` | реализовано (P4) | `internal/money` |
| Время в ответах API — UTC, RFC 3339 с точностью до секунды; порядок в списках задаётся БД (`created_at` с микросекундами, затем `id`) | реализовано (P3–P4) | `httpx.Timestamp` |
| Go → Rust: Go сначала сам валидирует и нормализует вход (`"6"` → `"6.0000"`, `"100"` → `"100.00"`) и отправляет только 4 канонических поля; ответ проверяется строго (`verify.go`): эхо = отправленному, `months+1` точек по порядку, MoneyOut, точка 0 = P0, независимая сверка `S_m = P0 + m·C` в копейках, итог = последней точке, инвариант нулевой ставки | реализовано (P5) | `internal/calculation/{client,verify}.go` |
| Маппинг отказов Rust: 422 → 422 (код и поле Rust, сообщение Go); тайм-аут/refused/DNS/5xx → 503; прочие коды, битый или неконтрактный ответ, > 512 KiB → 502 + лог `calculation_contract_violation`; повторов нет; бюджет 2 s (dial 500 ms) | реализовано (P5) | `internal/projections/service.go` |
| Circuit breaker Go → Rust: 5 подряд `ErrUnavailable` → open на 5 s (сразу 503, Rust не вызывается) → half-open с одним пробным вызовом; 422/502 и успех сбрасывают счётчик; отмена запроса клиентом не считается отказом; переходы — `WARN calculation_circuit`; `/readyz` проверяет Rust напрямую | реализовано (E6) | `internal/calculation/breaker.go` |
| `/readyz`: `components.calculation` информационно (GET `/healthz` Rust, 300 ms); статус — только по PostgreSQL. `api-go` в Compose зависит от Rust через `service_started` | реализовано (P5) | `compose.yaml`, `internal/server/build.go` |
| Тестовый стенд публикует Rust на `127.0.0.1:18081` (только `compose.test.yaml`) для golden end-to-end; в `compose.yaml` порт Rust не публикуется | реализовано (P5) | `compose.test.yaml` |
| `offset` ограничен 1 000 000 (защита от дорогих OFFSET); больше — 422 | реализовано (P4) | `httpx.ParsePage` |
| Чужой ресурс → 404; невалидный UUID в path → 422 | контракт (P1) | `info.description` OpenAPI |
| Синтаксически битый JSON → 400; типы/диапазоны/лишние поля/заголовки → 422 | контракт (P1) | OpenAPI Go и Rust |
| Пагинация `limit`/`offset`, ответ `{items, limit, offset, has_more}` во всех коллекциях | контракт (P1) | `components.schemas.Page` |
| Коды ошибок дополнены `OUT_OF_RANGE`, `PAYLOAD_TOO_LARGE`, `BAD_GATEWAY` | контракт (P1) | `components.schemas.Error` |
| Прогноз, не помещающийся в формат денег (12 цифр целой части), → 422 `OUT_OF_RANGE` | контракт (P1), реализация — P2 | `calculation-openapi.yaml`, `forecast.rs` |
| `disclaimer` прогноза добавляет Go, Rust его не возвращает | контракт (P1) | `CalculateResponse` |
| `goal_id` в прогнозе — только проверка владения, значения цели не подставляются | контракт (P1) | `createProjection` |
| `user_achievements.source_attempt_id` (уточнение §5.8): достижение помечается попыткой, которая его выдала. `new_achievements` новой попытки — строки из `INSERT … ON CONFLICT (user_id, achievement_code) DO NOTHING RETURNING` (только новые); при идемпотентном повторе — `SELECT … WHERE source_attempt_id = <id попытки>`, поэтому повтор возвращает тот же список с тем же `earned_at`. `ON DELETE SET NULL` — достижение переживает удаление попытки | реализовано (P6) | `000001_init.up.sql`; `internal/achievements/service.go` |
| Попытка теста — одна транзакция READ COMMITTED: `SELECT 1 FROM users WHERE id=$1 FOR UPDATE` (сериализует попытки одного пользователя; без неё параллельные сдачи разных модулей теряют `THREE_LESSONS_PASSED` — проверено негативным тестом) → `INSERT quiz_attempts … ON CONFLICT (user_id, idempotency_key) DO NOTHING` → ответы → при `passed` достижения; конфликт ключа → сравнение `request_hash` (иное → 409). Хэш = SHA-256 от `v1\nuser_id\nmodule_id\n` + пары `question:option`, отсортированные по вопросу | реализовано (P6) | `internal/learning/attempts.go`, `grading.go` |
| Курс (E1): контент — `db/content/course/*.json`, `cmd/coursegen` проверяет его и генерирует seed и ключи ответов для тестов. Статус урока — `lag(passed) OVER (ORDER BY display_order)`: первый открыт, следующий — после прохождения предыдущего. Попытка закрытого урока → 409 `MODULE_LOCKED` до оценки, но повтор уже сохранённого ключа проходит. `results` (верный вариант + пояснение) — только в ответе на попытку. Достижения за раздел — `UNIT_COMPLETED_<SLUG>`, за курс — `COURSE_COMPLETED`, в той же транзакции | реализовано (E1) | `internal/learning/repository.go`, `service.go`, `internal/achievements` |
| Оценку выполняет только сервер: `passed = score*100 >= total*PASS_PERCENT` (целочисленно); `score`/`passed` в запросе — 422 (строгий JSON). Порядок проверок: токен → `Idempotency-Key` → UUID модуля → тело → модуль опубликован (404) → ответы (422) → идемпотентность (200/409). Ошибки валидации не сообщают, какой ответ верный; верный ответ после FAIL не возвращается | реализовано (P6) | `internal/learning/{grading,service,handler}.go` |
| Серии дней нет: доработка E2 отменена в E4 (ADR-002, §21 п.4) — `learning_activity_days`, `users.time_zone`, `PATCH /me`, `GET /learning/streak` и `STREAK_*` удалены миграцией `000004` | удалено (E4) | `docs/adr/002-remove-learning-streak.md` |
| Защита ключей ответов структурная: публичный SQL не выбирает `is_correct`, публичные DTO без поля правильности, ключ оценки — неэкспортируемый тип без json-тегов; автотест рекурсивно ищет запрещённые ключи во всех ответах обучения | реализовано (P6) | `internal/learning/dto.go`, `testutil.AssertNoForbiddenKeys` |
| Составные FK владения `virtual_transactions(portfolio_id,user_id)` и `quiz_attempt_answers(option_id,question_id)` | схема (P1) | `000001_init.up.sql`; проверено `assert_constraints.sql` |
| Не более одного верного варианта — частичный уникальный индекс; «ровно один» — `assert_seed.sql` | схема (P1) | `quiz_options_one_correct_idx` |
| Справочник `instruments`/`positions` есть в схеме, но API для них в MVP не реализуется (позиции пусты, портфель показывает сумму взносов, §5.4) | сознательное сокращение | — |
| Локальная проверка БД без Docker — портативный PostgreSQL 16.15 на 127.0.0.1:5433 | инструмент разработки | `scripts/local-pg.ps1` |

## 5. Отклонения от плана

- Пакет HTTP-слоя называется `internal/httpx` (а не `internal/http`, чтобы не затенять stdlib); пагинация — `internal/httpx/pagination.go` (в инструкции P4 — `internal/http/pagination.go`).
- У `portfolios` нет отдельного сервисного слоя: только чтение, владелец передаётся в SQL прямо из обработчика.
