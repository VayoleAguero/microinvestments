# P1 — Контракты (OpenAPI) и миграции PostgreSQL

> **Мастер-план:** §4 (соглашения данных), §5 (схема БД), §6 (публичный API), §7.1 (внутренний API), §14 P1.
> **Зависит от:** [P0](P0-audit.md)  **Следующий этап:** [P2 — Rust](P2-rust-calculation.md)
> **Где работать:** `contracts/`, `db/`, `compose.yaml` (минимальный: только postgres + db-migrate).

---

## 1. Цель этапа

Зафиксировать **единый источник правды** для всех последующих этапов: OpenAPI-контракты публичного Go API и внутреннего Rust API, первую миграцию со всеми ограничениями и идемпотентный seed учебного контента. Все дальнейшие этапы реализуют то, что описано здесь; любое изменение — сначала в контракт.

## 2. Результат (артефакты)

| Файл | Назначение |
|---|---|
| `contracts/openapi.yaml` | OpenAPI 3.1, все маршруты §6 |
| `contracts/calculation-openapi.yaml` | OpenAPI 3.1, `POST /internal/v1/calculate`, `GET /healthz` |
| `contracts/examples/*.json` | примеры запросов/ответов (register, goal, contribution, projection, attempt, ошибки) |
| `contracts/fixtures/projection_golden.json` | golden-кейсы §7.3 — **общие** для тестов Rust (P2) и Go (P5) |
| `db/migrations/000001_init.up.sql` / `.down.sql` | схема §5 |
| `db/seeds/001_learning.sql` | 3 модуля × 3 вопроса, 2 достижения, (опц.) демо-инструменты |
| `db/scripts/assert_seed.sql` | SQL-проверки целостности seed |
| `db/scripts/migrate.sh` | entrypoint для job `db-migrate` |
| `compose.yaml` (минимальный) | `postgres` + `db-migrate`; расширяется в P2/P3/P5 |

## 3. Решения, которые нужно принять и записать (в OpenAPI `description` и `docs/ARCHITECTURE.md`)

| Вопрос | Решение по умолчанию |
|---|---|
| Инструмент миграций | `golang-migrate` (образ `migrate/migrate:v4.x`, версия закреплена) + `psql` для seed |
| Повтор идемпотентного взноса | **`201` — новая операция, `200` — повтор** с тем же `id/created_at` |
| Баланс в ответе на повтор | `current_total_contributed` — **текущий** снимок (§8.3, вариант 1) |
| Чужой ресурс | всегда `404 NOT_FOUND` (политика скрытия существования) |
| Невалидный UUID в path | `422 VALIDATION_ERROR` с `details.field` |
| Пагинация | `limit` (1..100, default 20) + `offset` (≥0, default 0); ответ `{items, limit, offset, has_more}` |
| Прогноз вне диапазона | `422`, код `OUT_OF_RANGE` (добавить в перечень кодов §4.3) |
| Повтор попытки теста → какие `new_achievements` | те, что выданы этой попыткой (через `user_achievements.source_attempt_id`, см. DDL) |

## 4. OpenAPI — что обязательно описать

### 4.1. Общие компоненты (`components`)

```yaml
components:
  securitySchemes:
    bearerAuth: { type: http, scheme: bearer, bearerFormat: JWT }
  parameters:
    IdempotencyKey:
      name: Idempotency-Key
      in: header
      required: true
      schema: { type: string, format: uuid }
    RequestId:
      name: X-Request-ID
      in: header
      required: false
      schema: { type: string, format: uuid }
    Limit:  { name: limit,  in: query, schema: { type: integer, minimum: 1, maximum: 100, default: 20 } }
    Offset: { name: offset, in: query, schema: { type: integer, minimum: 0, default: 0 } }
  schemas:
    Money:
      type: string
      pattern: '^(0|[1-9][0-9]{0,11})(\.[0-9]{1,2})?$'
      examples: ['1200.50']
    MoneyOut:            # в ответах — ровно 2 знака
      type: string
      pattern: '^(0|[1-9][0-9]{0,11})\.[0-9]{2}$'
    Percent:
      type: string
      pattern: '^-?(0|[1-9][0-9]?)(\.[0-9]{1,4})?$'
    Error:
      type: object
      required: [error]
      properties:
        error:
          type: object
          required: [code, message, request_id]
          additionalProperties: false
          properties:
            code:
              type: string
              enum: [VALIDATION_ERROR, UNAUTHENTICATED, FORBIDDEN, NOT_FOUND, CONFLICT,
                     IDEMPOTENCY_CONFLICT, RATE_LIMITED, CALCULATION_UNAVAILABLE,
                     OUT_OF_RANGE, PAYLOAD_TOO_LARGE, BAD_GATEWAY, INTERNAL_ERROR]
            message: { type: string }
            details: { type: object }
            request_id: { type: string, format: uuid }
```

Все write-схемы — `additionalProperties: false`. Все деньги — `$ref: Money` / `MoneyOut`, **никогда** `type: number`.

### 4.2. Маршруты (чек-лист покрытия)

| Метод и путь | Auth | Коды |
|---|---|---|
| `POST /api/v1/auth/register` | — | 201, 409, 422, 429 |
| `POST /api/v1/auth/login` | — | 200, 401, 422, 429 |
| `GET /api/v1/me` | bearer | 200, 401 |
| `POST /api/v1/goals`, `GET /api/v1/goals` | bearer | 201/200, 401, 422 |
| `GET/PATCH /api/v1/goals/{id}` | bearer | 200, 401, 404, 422 |
| `GET /api/v1/portfolios`, `GET /api/v1/portfolios/{id}` | bearer | 200, 401, 404 |
| `GET /api/v1/portfolios/{id}/transactions` | bearer | 200, 401, 404, 422 |
| `POST /api/v1/portfolios/{id}/transactions` | bearer + Idempotency-Key | 201, 200, 400/422, 401, 404, 409, 413 |
| `POST /api/v1/projections` | bearer | 200, 401, 404 (чужой goal_id), 422, 502, 503 |
| `GET /api/v1/learning/modules`, `GET /api/v1/learning/modules/{id}` | bearer | 200, 401, 404 |
| `POST /api/v1/learning/modules/{id}/attempts` | bearer + Idempotency-Key | 201, 200, 401, 404, 409, 422 |
| `GET /api/v1/learning/progress`, `GET /api/v1/achievements` | bearer | 200, 401 |
| `GET /healthz`, `GET /readyz` | — | 200, 503 |

Опционально (только если решено включить справочник инструментов §1): `GET /api/v1/instruments`, `GET /api/v1/portfolios/{id}/positions` — read-only. Если не включаете — записать это в `ARCHITECTURE.md` как сознательное сокращение.

Ответ взноса:

```json
{
  "transaction": {"id":"uuid","portfolio_id":"uuid","amount":"1500.00","operation_type":"CONTRIBUTION","created_at":"2026-11-08T12:30:00Z"},
  "current_total_contributed": "4500.00"
}
```

### 4.3. Внутренний контракт Rust (`calculation-openapi.yaml`)

Запрос — `initial_amount`, `periodic_contribution`, `months` (integer 1..600), `annual_rate_percent`; `additionalProperties: false`; **никаких** `user_id`/`email`/`token`. Ответ — структура из §6.5 без `disclaimer` (его добавляет Go) либо с ним — выбрать и зафиксировать. Ошибки — тот же `Error`.

### 4.4. Валидация контракта

```bash
docker run --rm -v "$PWD/contracts:/spec" redocly/cli:1.x lint /spec/openapi.yaml /spec/calculation-openapi.yaml
```

(Версию образа закрепить точной.) Дополнительно — проверка, что `contracts/examples/*.json` соответствуют схемам (например, тест в Go в P3 через `kin-openapi`).

## 5. Миграция `000001_init.up.sql`

Опорный DDL (уточнять под §5, ничего не ослаблять):

```sql
CREATE EXTENSION IF NOT EXISTS pgcrypto;  -- gen_random_uuid()

CREATE TABLE users (
  id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  email         varchar(254) NOT NULL UNIQUE CHECK (email = lower(btrim(email)) AND email <> ''),
  password_hash text NOT NULL CHECK (password_hash LIKE '$argon2id$%'),
  created_at    timestamptz NOT NULL DEFAULT now(),
  updated_at    timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE goals (
  id                  uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id             uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  title               varchar(100) NOT NULL CHECK (btrim(title) <> ''),
  target_amount       numeric(14,2) NOT NULL CHECK (target_amount >= 1.00 AND target_amount <= 1000000000.00),
  contribution_amount numeric(14,2) NOT NULL CHECK (contribution_amount > 0 AND contribution_amount <= 1000000.00),
  period_months       int NOT NULL CHECK (period_months BETWEEN 1 AND 600),
  created_at          timestamptz NOT NULL DEFAULT now(),
  updated_at          timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX goals_user_id_idx ON goals(user_id);

CREATE TABLE portfolios (
  id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id       uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  title         varchar(100) NOT NULL DEFAULT 'Учебный портфель',
  base_currency char(3) NOT NULL DEFAULT 'RUB' CHECK (base_currency = 'RUB'),
  created_at    timestamptz NOT NULL DEFAULT now(),
  updated_at    timestamptz NOT NULL DEFAULT now(),
  UNIQUE (id, user_id)            -- для составного FK из virtual_transactions
);
CREATE INDEX portfolios_user_id_idx ON portfolios(user_id);

CREATE TABLE instruments (
  id      uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  symbol  varchar(32) NOT NULL UNIQUE,
  name    text NOT NULL,
  kind    varchar(32) NOT NULL,
  is_demo boolean NOT NULL DEFAULT true CHECK (is_demo)
);

CREATE TABLE positions (
  id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  portfolio_id  uuid NOT NULL REFERENCES portfolios(id) ON DELETE CASCADE,
  instrument_id uuid NOT NULL REFERENCES instruments(id),
  units         numeric(20,6) NOT NULL CHECK (units >= 0),
  UNIQUE (portfolio_id, instrument_id)
);

CREATE TABLE virtual_transactions (
  id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  portfolio_id    uuid NOT NULL,
  user_id         uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  amount          numeric(14,2) NOT NULL CHECK (amount >= 0.01 AND amount <= 1000000.00),
  operation_type  varchar(24) NOT NULL CHECK (operation_type IN ('CONTRIBUTION')),
  idempotency_key uuid NOT NULL,
  request_hash    char(64) NOT NULL CHECK (request_hash ~ '^[0-9a-f]{64}$'),
  created_at      timestamptz NOT NULL DEFAULT now(),
  UNIQUE (user_id, idempotency_key),
  -- операция не может ссылаться на чужой портфель даже при ошибке в коде
  FOREIGN KEY (portfolio_id, user_id) REFERENCES portfolios(id, user_id) ON DELETE CASCADE
);
CREATE INDEX vt_portfolio_created_idx ON virtual_transactions(portfolio_id, created_at DESC, id DESC);

CREATE TABLE learning_modules (
  id            uuid PRIMARY KEY,
  slug          varchar(64) NOT NULL UNIQUE,
  title         varchar(200) NOT NULL,
  body          text NOT NULL,
  display_order int NOT NULL UNIQUE,
  is_published  boolean NOT NULL DEFAULT true
);

CREATE TABLE quiz_questions (
  id            uuid PRIMARY KEY,
  module_id     uuid NOT NULL REFERENCES learning_modules(id) ON DELETE CASCADE,
  prompt        text NOT NULL,
  display_order int NOT NULL,
  UNIQUE (module_id, display_order),
  UNIQUE (id, module_id)
);

CREATE TABLE quiz_options (
  id            uuid PRIMARY KEY,
  question_id   uuid NOT NULL REFERENCES quiz_questions(id) ON DELETE CASCADE,
  label         text NOT NULL,
  is_correct    boolean NOT NULL,
  display_order int NOT NULL,
  UNIQUE (question_id, display_order),
  UNIQUE (id, question_id)
);
-- ровно один верный вариант: не более одного на уровне индекса, «не менее» — в assert_seed.sql
CREATE UNIQUE INDEX quiz_options_one_correct ON quiz_options(question_id) WHERE is_correct;

CREATE TABLE quiz_attempts (
  id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id         uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  module_id       uuid NOT NULL REFERENCES learning_modules(id),
  score           int NOT NULL CHECK (score >= 0),
  total           int NOT NULL CHECK (total > 0 AND score <= total),
  passed          boolean NOT NULL,
  idempotency_key uuid NOT NULL,
  request_hash    char(64) NOT NULL,
  created_at      timestamptz NOT NULL DEFAULT now(),
  UNIQUE (user_id, idempotency_key)
);
CREATE INDEX qa_user_module_created_idx ON quiz_attempts(user_id, module_id, created_at DESC);

CREATE TABLE quiz_attempt_answers (
  attempt_id  uuid NOT NULL REFERENCES quiz_attempts(id) ON DELETE CASCADE,
  question_id uuid NOT NULL,
  option_id   uuid NOT NULL,
  PRIMARY KEY (attempt_id, question_id),
  FOREIGN KEY (option_id, question_id) REFERENCES quiz_options(id, question_id)
);

CREATE TABLE achievement_definitions (
  code        varchar(64) PRIMARY KEY,
  title       varchar(160) NOT NULL,
  description text NOT NULL,
  rule_type   varchar(32) NOT NULL
);

CREATE TABLE user_achievements (
  id                uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id           uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  achievement_code  varchar(64) NOT NULL REFERENCES achievement_definitions(code),
  source_attempt_id uuid NULL REFERENCES quiz_attempts(id) ON DELETE SET NULL, -- уточнение реализации, см. P6
  earned_at         timestamptz NOT NULL DEFAULT now(),
  UNIQUE (user_id, achievement_code)
);
CREATE INDEX ua_user_idx ON user_achievements(user_id);
```

`000001_init.down.sql` — `DROP TABLE` в обратном порядке (`user_achievements` → … → `users`). В шапке комментарий: «только для disposable dev/test».

> Составные FK `(portfolio_id,user_id)` и `(option_id,question_id)` — это защита в глубину, разрешённая §5 («CHECK реальны»). Если считаете это отклонением — запишите в ADR, но не удаляйте молча.

## 6. Seed `db/seeds/001_learning.sql`

- Фиксированные UUID (литералы) для модулей/вопросов/вариантов, чтобы повторный запуск был идемпотентным.
- `INSERT ... ON CONFLICT (id) DO UPDATE SET title = EXCLUDED.title, ...` для контента; `ON CONFLICT (code) DO UPDATE` для достижений.
- Модули (пример тем): «Что такое регулярные взносы», «Риск и доходность», «Диверсификация и горизонт». Тексты — учебные, без рекомендаций купить конкретный актив.
- Достижения: `FIRST_LESSON_PASSED` (`rule_type='LESSONS_PASSED_COUNT'`, порог 1), `THREE_LESSONS_PASSED` (порог 3).
- Обернуть в `BEGIN; ... COMMIT;`.

`db/scripts/assert_seed.sql`:

```sql
DO $$
BEGIN
  IF (SELECT count(*) FROM learning_modules WHERE is_published) < 3 THEN
    RAISE EXCEPTION 'seed: less than 3 published modules'; END IF;
  IF EXISTS (SELECT 1 FROM learning_modules m
             WHERE (SELECT count(*) FROM quiz_questions q WHERE q.module_id = m.id) < 3) THEN
    RAISE EXCEPTION 'seed: module with < 3 questions'; END IF;
  IF EXISTS (SELECT 1 FROM quiz_questions q
             WHERE (SELECT count(*) FROM quiz_options o WHERE o.question_id = q.id AND o.is_correct) <> 1) THEN
    RAISE EXCEPTION 'seed: question without exactly one correct option'; END IF;
  IF (SELECT count(*) FROM achievement_definitions
      WHERE code IN ('FIRST_LESSON_PASSED','THREE_LESSONS_PASSED')) <> 2 THEN
    RAISE EXCEPTION 'seed: achievements missing'; END IF;
END $$;
```

## 7. Минимальный `compose.yaml` и `db/scripts/migrate.sh`

```yaml
name: microinvest
services:
  postgres:
    image: postgres:16-alpine          # закрепить minor, например 16.4-alpine
    environment:
      POSTGRES_DB: ${POSTGRES_DB}
      POSTGRES_USER: ${POSTGRES_USER}
      POSTGRES_PASSWORD: ${POSTGRES_PASSWORD}
    volumes: [pgdata:/var/lib/postgresql/data]
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U $${POSTGRES_USER} -d $${POSTGRES_DB}"]
      interval: 5s
      timeout: 3s
      retries: 20
  db-migrate:
    image: migrate/migrate:v4.17.1     # пример; закрепить
    depends_on: { postgres: { condition: service_healthy } }
    volumes: [./db:/db:ro]
    entrypoint: ["/bin/sh", "/db/scripts/migrate.sh"]
    environment:
      DATABASE_URL: postgres://${POSTGRES_USER}:${POSTGRES_PASSWORD}@postgres:5432/${POSTGRES_DB}?sslmode=disable
    restart: "no"
volumes:
  pgdata: {}
```

`migrate.sh`: `set -eu`; `migrate -path /db/migrations -database "$DATABASE_URL" up`; затем seed и assert через `psql` (в образе `migrate/migrate` нет `psql` → либо собственный маленький образ `postgres:16-alpine` + бинарь migrate, либо отдельный сервис `db-seed` на образе postgres). Выбрать вариант и записать. Повторный запуск должен давать exit 0 (`no change`).

## 8. Проверка

```bash
docker compose up -d postgres
docker compose run --rm db-migrate                    # exit 0
docker compose run --rm db-migrate                    # повтор — exit 0, данные не задублированы
docker compose exec postgres psql -U microinvest -d microinvest -c '\dt'
docker compose exec postgres psql -U microinvest -d microinvest -c '\d virtual_transactions'
docker compose exec postgres psql -U microinvest -d microinvest -c 'select count(*) from quiz_options'
# down/up на одноразовой БД:
migrate ... down -all && migrate ... up
```

Негативные SQL-проверки (руками или скриптом): вставка `amount=0` → ошибка CHECK; второй `is_correct=true` на вопрос → ошибка уникального индекса; `base_currency='USD'` → ошибка.

## Коммиты этапа

Этап несёт фундамент для всех остальных — каждую часть коммитить отдельно, проверив её до коммита:

| # | Сообщение | Содержимое | Проверка перед коммитом |
|---|---|---|---|
| 1 | `P1.1: начальная миграция схемы БД` | `db/migrations/000001_init.{up,down}.sql` | up → down → up на одноразовой БД |
| 2 | `P1.2: seed учебного контента и job миграций` | `db/seeds/001_learning.sql`, `db/scripts/{assert_seed.sql,migrate.sh}`, минимальный `compose.yaml` | `db-migrate` дважды → exit 0, assert проходит |
| 3 | `P1.3: OpenAPI публичного Go API` | `contracts/openapi.yaml`, `contracts/examples/*` | `redocly lint` → 0 ошибок |
| 4 | `P1.4: внутренний контракт Rust и golden fixtures` | `contracts/calculation-openapi.yaml`, `contracts/fixtures/projection_golden.json` | lint; fixture — валидный JSON |
| 5 | `P1.5: решения по контрактам в ARCHITECTURE.md` | раздел 3 этой инструкции в `docs/ARCHITECTURE.md` | — |
| 6 | `P1: отчёт этапа` + тег `p1-done` | STATUS, TEST_REPORT | — |

## 9. Definition of Done

- [ ] Оба OpenAPI-файла проходят lint без ошибок; все маршруты §6 описаны с кодами ошибок и примерами.
- [ ] Ни одно денежное поле в контрактах не `number`.
- [ ] Миграция up применяется к чистой БД; down → up повторяемо.
- [ ] Seed запускается дважды без дублей; `assert_seed.sql` проходит.
- [ ] `\d` показывает все PK/FK/UNIQUE/CHECK и индексы §5.9.
- [ ] `contracts/fixtures/projection_golden.json` содержит кейсы 1–7 из §7.3.
- [ ] Решения из раздела 3 записаны в `ARCHITECTURE.md`.
- [ ] Отчёт §19 в `IMPLEMENTATION_STATUS.md`.

## 10. Типичные ошибки

- `float`/`number` в схеме денег; `numeric` без масштаба.
- Seed со случайными UUID (`gen_random_uuid()`) — повторный запуск плодит дубликаты.
- Миграции запускаются из каждого инстанса Go при старте → гонка. Только отдельный job.
- Публичный порт PostgreSQL в базовом compose: dev-порт `127.0.0.1:5432` выносится в override-файл (см. P9).
