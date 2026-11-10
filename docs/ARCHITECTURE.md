# Архитектура MicroInvest Edu

> Документ описывает **фактическую** архитектуру. Плановая — §2 мастер-плана и глава 2 ВКР. Любое расхождение фиксируется в разделе «Отклонения от плана» и в ADR.

## 1. Схема развёртывания

```text
[Flutter mobile app (Android MVP)]
      | HTTPS (REST/JSON, Authorization: Bearer)
      v
[Go API :8080 — единственный публичный backend, источник бизнес-истины]
      |                          |
      | SQL (транзакции)          | внутренний HTTP/JSON, таймаут 2 s
      v                          v
[PostgreSQL]            [Rust Calculation Service :8081 (stateless)]
                         без БД, без пользовательских токенов, без PII
```

## 2. Узлы и ответственность

| Узел | Технологии | Ответственность |
|---|---|---|
| Мобильный клиент | Flutter / Dart, Riverpod, Dio, go_router | UI, навигация, состояние запросов, хранение access-token в secure storage, отображение ошибок |
| Основной сервис | Go, `net/http`, `database/sql` + pgx | Аутентификация, авторизация, правила, SQL-транзакции, цели, портфели, операции, уроки, достижения, проксирование прогнозов |
| Расчётный сервис | Rust, axum, tokio, rust_decimal | Детерминированная десятичная арифметика прогноза; без состояния |
| СУБД | PostgreSQL | Единственное постоянное бизнес-хранилище |
| Инфраструктура | Docker Compose | PostgreSQL + миграции + Go + Rust, healthchecks |
| Контракты | OpenAPI 3.1 | Публичный (`/api/v1`) и внутренний (`/internal/v1`) API |

## 3. Архитектурные правила

1. Flutter не подключается к PostgreSQL или Rust — только к публичному Go API.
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
| Миграции — golang-migrate + psql для seed в отдельном job `db-migrate` (образ `db/Dockerfile`: postgres 16.15 + migrate v4.18.3) | контракт (P1) | `db/Dockerfile`, `db/scripts/migrate.sh`, `compose.yaml` |
| 201 — новая операция, 200 — идемпотентный повтор (взносы и попытки тестов) | контракт (P1), реализация — P4/P6 | `contracts/openapi.yaml` (`createContribution`, `createAttempt`) |
| Баланс в ответе на повтор — текущий снимок (`current_total_contributed`), не исторический | контракт (P1), реализация — P4 | `ContributionResponse` |
| Чужой ресурс → 404; невалидный UUID в path → 422 | контракт (P1) | `info.description` OpenAPI |
| Синтаксически битый JSON → 400; типы/диапазоны/лишние поля/заголовки → 422 | контракт (P1) | OpenAPI Go и Rust |
| Пагинация `limit`/`offset`, ответ `{items, limit, offset, has_more}` во всех коллекциях | контракт (P1) | `components.schemas.Page` |
| Коды ошибок дополнены `OUT_OF_RANGE`, `PAYLOAD_TOO_LARGE`, `BAD_GATEWAY` | контракт (P1) | `components.schemas.Error` |
| Прогноз, не помещающийся в формат денег (12 цифр целой части), → 422 `OUT_OF_RANGE` | контракт (P1), реализация — P2 | `calculation-openapi.yaml`, `forecast.rs` |
| `disclaimer` прогноза добавляет Go, Rust его не возвращает | контракт (P1) | `CalculateResponse` |
| `goal_id` в прогнозе — только проверка владения, значения цели не подставляются | контракт (P1) | `createProjection` |
| `user_achievements.source_attempt_id` (повтор попытки возвращает те же `new_achievements`) | схема (P1), реализация — P6 | `000001_init.up.sql` |
| Составные FK владения `virtual_transactions(portfolio_id,user_id)` и `quiz_attempt_answers(option_id,question_id)` | схема (P1) | `000001_init.up.sql`; проверено `assert_constraints.sql` |
| Не более одного верного варианта — частичный уникальный индекс; «ровно один» — `assert_seed.sql` | схема (P1) | `quiz_options_one_correct_idx` |
| Справочник `instruments`/`positions` есть в схеме, но API для них в MVP не реализуется (позиции пусты, портфель показывает сумму взносов, §5.4) | сознательное сокращение | — |
| Локальная проверка БД без Docker — портативный PostgreSQL 16.15 на 127.0.0.1:5433 | инструмент разработки | `scripts/local-pg.ps1` |

## 5. Отклонения от плана

Пока нет.
