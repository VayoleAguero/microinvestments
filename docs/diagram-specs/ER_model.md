# ER-модель

Сверено: 2026-11-13, коммит `5521048`. Основание: `db/migrations/000001_init.up.sql`, `000002_learning_course.up.sql`, `000003_learning_streak.up.sql`. Проверка ограничений — `db/scripts/assert_constraints.sql`, `assert_seed.sql`.

Все `id` — `uuid`, время — `timestamptz`, деньги — `numeric(14,2)`. Агрегаты в запросах — `numeric(16,2)`.

## Соответствие 10 сущностям главы 2

| Сущность главы 2 | Таблица |
|---|---|
| User | `users` |
| InvestmentGoal | `goals` |
| Portfolio | `portfolios` |
| VirtualTransaction | `virtual_transactions` |
| Instrument | `instruments` (в MVP не используется) |
| PortfolioPosition | `positions` (в MVP не используется) |
| LearningModule | `learning_modules` |
| QuizAttempt | `quiz_attempts` |
| AchievementDefinition | `achievement_definitions` |
| UserAchievement | `user_achievements` |

Детализирующие таблицы:

- `quiz_questions`, `quiz_options`, `quiz_attempt_answers` (§21 п.2);
- `learning_units`, `lesson_cards` (E1, курс);
- `learning_activity_days` (E2, серия дней).

## Сущности и атрибуты

**users**

| Атрибут | Тип и ограничения |
|---|---|
| `id` | PK |
| `email` | `varchar(254)`, UNIQUE `users_email_key`; CHECK `email = lower(btrim(email))`, не пустой |
| `password_hash` | `text`, CHECK начинается с `$argon2id$` |
| `time_zone` | `varchar(64)`, по умолчанию `Europe/Moscow`, CHECK не пустой (E2) |
| `time_zone_changed_at` | NULL (E2) |
| `created_at`, `updated_at` | — |

**goals**

| Атрибут | Тип и ограничения |
|---|---|
| `id` | PK |
| `user_id` | FK → `users.id` ON DELETE CASCADE |
| `title` | `varchar(100)`, CHECK не пустой |
| `target_amount` | CHECK 1.00–1000000000.00 |
| `contribution_amount` | CHECK > 0 и ≤ 1000000.00 |
| `period_months` | CHECK 1–600 |
| `created_at`, `updated_at` | — |

Индекс `(user_id)`.

**portfolios**

| Атрибут | Тип и ограничения |
|---|---|
| `id` | PK |
| `user_id` | FK → `users.id` ON DELETE CASCADE |
| `title` | по умолчанию «Учебный портфель» |
| `base_currency` | `char(3)`, CHECK `= 'RUB'` |
| `created_at`, `updated_at` | — |

UNIQUE `(id, user_id)` — цель составного FK.

**instruments**

| Атрибут | Тип и ограничения |
|---|---|
| `id` | PK |
| `symbol` | UNIQUE |
| `name`, `kind` | — |
| `is_demo` | CHECK `is_demo` (только демо-инструменты) |

**positions**

| Атрибут | Тип и ограничения |
|---|---|
| `id` | PK |
| `portfolio_id` | FK → `portfolios.id` ON DELETE CASCADE |
| `instrument_id` | FK → `instruments.id` |
| `units` | `numeric(20,6)`, CHECK ≥ 0 |

UNIQUE `(portfolio_id, instrument_id)`.

**virtual_transactions**

| Атрибут | Тип и ограничения |
|---|---|
| `id` | PK |
| `portfolio_id`, `user_id` | составной FK `(portfolio_id, user_id)` → `portfolios(id, user_id)` ON DELETE CASCADE; `user_id` также FK → `users.id` |
| `amount` | CHECK 0.01–1000000.00 |
| `operation_type` | CHECK `IN ('CONTRIBUTION')` |
| `idempotency_key` | `uuid` |
| `request_hash` | `char(64)`, CHECK hex |
| `created_at` | — |

UNIQUE `(user_id, idempotency_key)`, индекс `(portfolio_id, created_at DESC, id DESC)`.

**learning_units** (E1)

| Атрибут | Тип и ограничения |
|---|---|
| `id` | PK |
| `slug` | UNIQUE |
| `title` | CHECK не пустой |
| `description` | — |
| `display_order` | UNIQUE, CHECK > 0 |

**learning_modules**

| Атрибут | Тип и ограничения |
|---|---|
| `id` | PK |
| `slug` | UNIQUE |
| `title`, `body`, `summary` | `summary` — E1 |
| `display_order` | UNIQUE |
| `is_published` | — |
| `unit_id` | FK → `learning_units.id`, NULL (E1) |
| `estimated_minutes` | CHECK 1–30 (E1) |

**lesson_cards** (E1)

| Атрибут | Тип и ограничения |
|---|---|
| `id` | PK |
| `module_id` | FK → `learning_modules.id` ON DELETE CASCADE |
| `display_order` | UNIQUE `(module_id, display_order)` |
| `kind` | CHECK `IN ('text','example','tip','term','warning')` |
| `title` | — |
| `body` | CHECK не пустой |

**quiz_questions**

| Атрибут | Тип и ограничения |
|---|---|
| `id` | PK |
| `module_id` | FK → `learning_modules.id` ON DELETE CASCADE |
| `prompt` | — |
| `explanation` | E1 |
| `display_order` | UNIQUE `(module_id, display_order)` |

UNIQUE `(id, module_id)`.

**quiz_options**

| Атрибут | Тип и ограничения |
|---|---|
| `id` | PK |
| `question_id` | FK → `quiz_questions.id` ON DELETE CASCADE |
| `label` | — |
| `is_correct` | только на сервере |
| `display_order` | UNIQUE `(question_id, display_order)` |

UNIQUE `(id, question_id)`; частичный уникальный индекс `quiz_options_one_correct_idx (question_id) WHERE is_correct` — не более одного верного варианта.

**quiz_attempts**

| Атрибут | Тип и ограничения |
|---|---|
| `id` | PK |
| `user_id` | FK → `users.id` ON DELETE CASCADE |
| `module_id` | FK → `learning_modules.id` |
| `score`, `total` | CHECK `0 ≤ score ≤ total`, `total > 0` |
| `passed` | — |
| `idempotency_key` | — |
| `request_hash` | CHECK hex |
| `created_at` | — |

UNIQUE `(user_id, idempotency_key)`, UNIQUE `(id, user_id)` (E2), индекс `(user_id, module_id, created_at DESC)`.

**quiz_attempt_answers**

| Атрибут | Тип и ограничения |
|---|---|
| PK | `(attempt_id, question_id)` |
| `attempt_id` | FK → `quiz_attempts.id` ON DELETE CASCADE |
| `option_id`, `question_id` | составной FK `(option_id, question_id)` → `quiz_options(id, question_id)` |

**achievement_definitions**

| Атрибут | Тип и ограничения |
|---|---|
| `code` | PK, `varchar(64)` |
| `title`, `description`, `rule_type` | — |

**user_achievements**

| Атрибут | Тип и ограничения |
|---|---|
| `id` | PK |
| `user_id` | FK → `users.id` ON DELETE CASCADE |
| `achievement_code` | FK → `achievement_definitions.code` |
| `source_attempt_id` | FK → `quiz_attempts.id` ON DELETE SET NULL, NULL |
| `earned_at` | — |

UNIQUE `(user_id, achievement_code)` — каждое достижение один раз.

**learning_activity_days** (E2)

| Атрибут | Тип и ограничения |
|---|---|
| PK | `(user_id, activity_date)` |
| `user_id` | FK → `users.id` ON DELETE CASCADE |
| `activity_date` | `date` |
| `first_attempt_id` | составной FK `(first_attempt_id, user_id)` → `quiz_attempts(id, user_id)` ON DELETE CASCADE; UNIQUE `(first_attempt_id)` |
| `created_at` | — |

## Связи и кардинальности

| Связь | Кардинальность | Обеспечение |
|---|---|---|
| users — goals | 1 : 0..N | FK `goals.user_id` |
| users — portfolios | 1 : 1 на практике (0..N по схеме) | ровно один портфель создаётся в транзакции регистрации (`TestNewUserHasOneEmptyPortfolio`); UNIQUE `(user_id)` в схеме нет |
| portfolios — virtual_transactions | 1 : 0..N | составной FK `(portfolio_id, user_id)`: операция всегда принадлежит владельцу портфеля |
| users — virtual_transactions | 1 : 0..N | FK `user_id`; ключ идемпотентности уникален в пределах пользователя |
| portfolios — positions — instruments | 1 : 0..N, N : 1 | в MVP строк нет |
| learning_units — learning_modules | 1 : 1..N (`unit_id` NULL по схеме) | FK `unit_id` |
| learning_modules — lesson_cards | 1 : 1..N | FK; в seed у каждого урока есть карточки |
| learning_modules — quiz_questions | 1 : 1..N | FK |
| quiz_questions — quiz_options | 1 : 2..N; ровно 1 верный | FK, частичный уникальный индекс + `assert_seed.sql` |
| users — quiz_attempts | 1 : 0..N | FK |
| learning_modules — quiz_attempts | 1 : 0..N | FK |
| quiz_attempts — quiz_attempt_answers | 1 : 1..N (по ответу на каждый вопрос) | FK, PK `(attempt_id, question_id)` |
| quiz_options — quiz_attempt_answers | 1 : 0..N | составной FK `(option_id, question_id)`: вариант относится к тому же вопросу |
| users — user_achievements — achievement_definitions | связь M : N через `user_achievements`, не более 1 раза на пару | UNIQUE `(user_id, achievement_code)` |
| quiz_attempts — user_achievements | 1 : 0..N (`source_attempt_id` NULL) | FK ON DELETE SET NULL |
| users — learning_activity_days | 1 : 0..N, не более 1 строки в день | PK `(user_id, activity_date)` |
| quiz_attempts — learning_activity_days | 1 : 0..1 | UNIQUE `(first_attempt_id)`, составной FK с `user_id` |
