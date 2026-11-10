# Отчёт о тестировании MicroInvest Edu

> Только фактически выполненные команды с реальными exit codes. Не запускавшиеся проверки помечены «НЕ ЗАПУСКАЛОСЬ» с причиной.

## Окружение прогонов

| Параметр | Значение |
|---|---|
| Машина | Windows 11 Home 10.0.26200, Intel i7-8750H (6C/12T), 7.8 ГБ RAM |
| PostgreSQL (локально) | 16.15 portable (EDB), 127.0.0.1:5433 |
| Rust | rustc/cargo 1.99.1 (stable-x86_64-pc-windows-msvc) |
| Go | 1.27.3 |
| Node.js / Redocly CLI | v26.13.0 portable / @redocly/cli 2.71.2 |
| Docker | 29.9.3 / Compose v5.7.0 — демон недоступен до перезагрузки (B-01) |

## P1 — контракты и миграции (2026-11-11)

| Команда | Exit | Результат |
|---|---|---|
| `psql -f db/migrations/000001_init.up.sql` (чистая БД `microinvest_test`) | 0 | 13 таблиц созданы |
| `psql -f db/migrations/000001_init.down.sql` | 0 | 0 таблиц, расширение `pgcrypto` удалено |
| `psql -f db/migrations/000001_init.up.sql` (повтор) | 0 | схема восстановлена |
| `psql -f db/seeds/001_learning.sql` ×2 | 0 / 0 | 3 модуля, 9 вопросов, 27 вариантов, 9 верных, 2 достижения — дублей нет |
| `psql -f db/scripts/assert_seed.sql` | 0 | `assert_seed: OK` |
| `psql -f db/scripts/assert_constraints.sql` | 0 | 22/22 запрещённых операций отклонены, данные откатаны |
| мутационный тест `assert_constraints.sql` (допустимый `period_months=5` вместо `0`) | 3 | скрипт корректно упал: `accepted forbidden operations: goal period 0` |
| `powershell -File scripts/local-pg.ps1 reset-db` | 0 | БД пересоздана, миграции + seed + обе проверки |
| `npx @redocly/cli@2.71.2 lint` (оба контракта) | 0 | `Your API descriptions are valid` — 0 ошибок, 0 предупреждений |
| `docker compose run --rm db-migrate` | — | НЕ ЗАПУСКАЛОСЬ: демон Docker недоступен (B-01) |
| Проверка `contracts/examples/*` на соответствие схемам | — | НЕ ЗАПУСКАЛОСЬ: выполняется контрактным тестом Go в P3 |

## P2 — Rust Calculation Service (2026-11-11)

| Команда (в `services/calculation-rust`) | Exit | Результат |
|---|---|---|
| `cargo fmt --check` | 0 | — |
| `cargo clippy --all-targets -- -D warnings` | 0 | 0 предупреждений |
| `cargo test --all` | 0 | 35 passed: unit 17, golden 4, properties 3 (×200 случаев), http_api 11 |
| `cargo build --release` | 0 | — |
| `calculation-rust.exe` + `POST /internal/v1/calculate` golden 3 | 0 | 200, `total_contributed` "200.00", `estimated_final_value` "201.00", 2 точки |
| то же, тело `{"initial_amount":12.5}` | — | 422 |
| `calculation-rust.exe --healthcheck` (сервер запущен / остановлен) | 0 / 1 | ожидаемо |
| `docker compose build calculation-rust` | — | НЕ ЗАПУСКАЛОСЬ (B-01) |

## Детали P1

Проверенные ограничения (`assert_constraints.sql`): канонический email, уникальность email, только Argon2id-хэши, `period_months` 0/601, пустой `title`, `target_amount < 1.00`, `contribution_amount = 0`, валюта ≠ RUB, сумма взноса 0 и > 1 000 000.00, `operation_type` ≠ CONTRIBUTION, взнос в чужой портфель (составной FK), повтор `idempotency_key`, `request_hash` не hex, второй верный вариант, ответ вариантом другого вопроса, `score > total`, дубль достижения, неизвестный код достижения, не-демо инструмент, отрицательные `units`.
