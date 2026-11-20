# Отчёт о тестировании MicroInvest Edu

> Только фактически выполненные команды с реальными exit codes. Не запускавшиеся проверки помечены «НЕ ЗАПУСКАЛОСЬ» с причиной.

## Окружение прогонов

| Параметр | Значение |
|---|---|
| Машина | Windows 11 Home 10.0.26200, Intel i7-8750H (6C/12T), 7.8 ГБ RAM |
| PostgreSQL (локально) | 16.15 portable (EDB), 127.0.0.1:5433 |
| Rust | rustc/cargo 1.99.1 (stable-x86_64-pc-windows-msvc) |
| Go | 1.27.3 |
| Node.js / Redocly CLI | v26.13.0 portable (`C:\dev\node`) / @redocly/cli 2.71.2 |
| Docker | 29.9.3 / Compose v5.7.0 — демон работает с 2026-11-11 (B-01 закрыт) |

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
| `docker compose run --rm db-migrate` | 0 | выполнено после закрытия B-01 (см. P2) |
| Проверка `contracts/examples/*` на соответствие схемам | — | НЕ ЗАПУСКАЛОСЬ: перенесено в контрактные тесты P8 (формы auth/me проверены integration-тестами P3) |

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
| `docker compose build db-migrate calculation-rust` (после B-01, 2026-11-11) | 0 | образы собраны; `calculation-rust` 40.2 MB (distroless `cc-debian12:nonroot`); теги `rust:1.99.1-slim-bookworm`, `postgres:16.15-alpine`, `migrate/migrate:v4.18.3` существуют |
| `docker compose up -d postgres calculation-rust` | 0 | оба `healthy` (healthcheck `--healthcheck` в контейнере работает) |
| `docker compose run --rm db-migrate` ×2 | 0 / 0 | миграции + seed + `assert_seed: OK`; повтор идемпотентен |
| `docker port microinvest-calculation-rust-1` | 0 | пусто — порт наружу не опубликован |
| `curl` из контейнера в сети Compose → `POST http://calculation-rust:8081/internal/v1/calculate` (golden g1) | 0 | HTTP 200, `estimated_final_value` "300.00", 4 точки |
| `docker inspect` | 0 | `User=nonroot`, `ReadonlyRootfs=true`, в env только `RUST_LOG`, `CALC_BIND_ADDR` (нет `DATABASE_URL`/`JWT_SECRET`) |
| `docker compose stop -t 10 calculation-rust` (SIGTERM) | 0 | контейнер завершился с кодом 0; в логе `shutdown signal received` → `calculation-rust stopped gracefully` |

## P3 — Go API: каркас и аутентификация (2026-11-11)

| Команда (в `services/api-go`, если не указано иное) | Exit | Результат |
|---|---|---|
| `gofmt -l .` | 0 | пусто |
| `go vet ./...` / `go vet -tags=integration ./...` | 0 / 0 | — |
| `go test -count=1 ./...` | 0 | 26 тестов: config, httpx (strict JSON, 413, ошибки, request id, recover, логи без секретов), health, auth (Argon2id, валидация, 15 негативных JWT, middleware, лимитер), server (404 JSON) |
| `go test -tags=integration -count=1 ./...` (`TEST_DATABASE_URL` → `compose.test.yaml`, PostgreSQL 16.15 на tmpfs) | 0 | 35 тестов (26 + 9 integration): register 201 + Argon2id + ровно 1 портфель; 409 для email в другом регистре; 422/400/413 + `request_id` = `X-Request-ID`; одинаковые 401 для неверного пароля и неизвестного email; `/me` 401/200 без `password_hash`; 429 + `Retry-After` на 6-ю попытку; `readyz`; откат пользователя при принудительной ошибке второго INSERT; `ErrEmailTaken`. 0 SKIP |
| `go test -tags=integration -race ./...` на Windows | 1 | `-race requires cgo` (нет gcc) — запуск перенесён в контейнер ↓ |
| `docker run golang:1.27.3 … CGO_ENABLED=1 go test -tags=integration -race -count=1 ./...` (сеть `microinvest-test_default`) | 0 | все пакеты ok, гонок нет |
| `docker compose up --build -d --wait` (корень) | 0 | postgres, calculation-rust, api-go — healthy; db-migrate exited 0; образ api-go 22.8 MB |
| `curl` `/healthz`, `/readyz` | 0 | 200 `{"status":"ok"}`; 200 `postgres: up` |
| `curl` register / register (EMAIL В ВЕРХНЕМ РЕГИСТРЕ) / login / me | 0 | 201 / 409 / 200 / 200 (`id`, `email`, `created_at`) |
| `curl` `/me` без токена | 0 | 401 + `WWW-Authenticate: Bearer realm="microinvest"` |
| `curl` 6 неверных входов на новый email | 0 | `401 ×5`, затем `429`, `Retry-After: 60` |
| `docker compose logs api-go` → поиск пароля, неверного пароля, токена, `Bearer`, `argon2id` | 0 | 0 совпадений; строка лога: `route`="GET /api/v1/me", `user_id`, `status`, `duration_ms` |
| `psql … select count(*) filter (where password_hash like '$argon2id$%')` | 0 | 2 из 2 |
| `docker compose stop postgres` → `curl /readyz`, `/healthz` | 0 | 503 `postgres: down`; healthz 200; после `start` → 200 |
| `docker run --env-file .env -e JWT_SECRET= microinvest-api-go` | 1 | `invalid configuration: JWT_SECRET is required` (значение не выводится) |
| то же с `JWT_SECRET=short` | 1 | `JWT_SECRET must be at least 32 bytes` |
| `docker compose stop -t 15 api-go` (SIGTERM) | 0 | exit code контейнера 0, `shutdown signal received` → `server stopped` |
| `docker inspect microinvest-api-go-1` | 0 | `User=nonroot`, `ReadonlyRootfs=true` |
| Проверка `contracts/examples/*` на соответствие JSON-схемам | — | НЕ ЗАПУСКАЛОСЬ: формы auth/me проверены integration-тестами по полям; полный контрактный тест по схемам — в P8 |

## P4 — цели, портфель, виртуальные взносы (2026-11-11)

Рабочая копия перенесена из OneDrive в `C:\Users\maxim\Desktop\microinvestments` (ASCII-путь, B-02); все прогоны ниже — из новой папки.

| Команда (в `services/api-go`, если не указано иное) | Exit | Результат |
|---|---|---|
| `gofmt -l .` | 0 | пусто |
| `go vet ./...` / `go vet -tags=integration ./...` | 0 / 0 | — |
| `go test -count=1 ./...` | 0 | 39 тестов (+13 к P3): `money` (Parse/String/ParseTotal/лимиты/переполнение), `httpx` (ParsePage, PageResponse, Idempotency-Key), `transactions` (канонический хэш: `"15"`=`"15.0"`=`"15.00"`, фиксированная форма, различение полей) |
| `go test -tags=integration -count=1 ./...` (`compose.test.yaml`, PostgreSQL 16.15 на tmpfs) | 0 | 69 тестов, 0 FAIL, 0 SKIP; +21 integration: goals 6 (CRUD, частичный PATCH и рост `updated_at`, 19 случаев валидации POST, 8 — PATCH (`{}`, `null`), изоляция, пагинация без дублей, SQL-инъекция в `title`), portfolios 3 (новый пользователь — 1 портфель `"0.00"`/0, агрегат, изоляция), transactions 12 (история: порядок с равными `created_at`, пагинация, пустая; взнос: 201→200 с тем же `id`/`created_at`, текущий баланс на повторе, `"15"`→`"15.00"` 200, 409 без изменения баланса, тот же ключ в другом своём портфеле → 409, ключ другого пользователя независим, 15 случаев валидации без записи; конкурентность; IDOR; инъекции) |
| `go test -tags=integration -count=30 -run 'Concurrent\|LostResponse' ./internal/transactions/` | 0 | 120 прогонов без сбоев: 10 горутин/1 ключ/1 тело → 1×201 + 9×200, один `id`, 1 строка; 10/1 ключ/разные тела → 1×201 + 9×409, баланс = сумма победителя; 10 разных ключей → 10×201; «потерянный ответ» и клиентский тайм-аут 1 ms + повтор → по одной строке на ключ |
| `docker run golang:1.27.3 … CGO_ENABLED=1 go test -tags=integration -race -count=1 ./...` (сеть `microinvest-test_default`) | 0 | все пакеты ok, гонок нет |
| `grep -rn float64 internal/money internal/transactions` (без тестов) | 1 | пусто |
| `grep -rn calculation internal/{transactions,goals,portfolios}` | 1 | пусто — взносы не обращаются к Rust |
| `npx @redocly/cli@2.71.2 lint` (оба контракта, после `offset.maximum`) | 0 | `Your API descriptions are valid` |
| `docker compose up --build -d --wait` (корень) | 0 | postgres, calculation-rust, api-go — healthy; db-migrate exited 0 |
| `curl`: register ×2, `GET /portfolios/{pid}` | 0 | `{"total_contributed":"0.00","transaction_count":0}` |
| `curl`: `POST /goals` | 0 | 201 |
| `curl`: `POST …/transactions` с ключом K, 1500.00 → повтор → 999.00 → пользователь B с K | 0 | 201 → 200 (тот же `id` `184bd1f0-…`, тот же `created_at`) → 409 `IDEMPOTENCY_CONFLICT` → 404 `NOT_FOUND`; история — 1 операция |
| `psql … select count(*) from virtual_transactions where idempotency_key = K` | 0 | 1 |
| `docker compose logs api-go` → поиск `Bearer`, `eyJ`, пароля | 1 | 0 совпадений |

## P5 — интеграция Go ↔ Rust (2026-11-11)

| Команда (в `services/api-go`, если не указано иное) | Exit | Результат |
|---|---|---|
| `gofmt -l .` | 0 | пусто |
| `go vet ./...` / `go vet -tags=integration ./...` | 0 / 0 | — |
| `go test -count=1 ./...` | 0 | 60 тестов (+21 к P4): `calculation` — клиент на `httptest` (OK; медленный ответ и медленное тело → `ErrUnavailable` за ~2 s; refused; DNS `.invalid`; 500/502/503; 422 `OUT_OF_RANGE`/`VALIDATION_ERROR`+field; 422 с чужим кодом и 400/404/413/201/204 → `ErrBadGateway`; ровно 1 вызов без повторов; health 300 ms; `Rate`), `verify` — 21 мутация ответа + сырые тела (битый/хвостовой JSON, массив, пусто, 1 MiB, `text/plain`) + горизонт 600 мес.; `projections` — нормализация, Rust не вызывается на невалидном входе, владение `goal_id`, маппинг ошибок, golden Go-side (11 valid + 1 out_of_range проходят, P0+n·C в копейках = fixture, 22 invalid → 422 с ожидаемым полем) |
| `go test -tags=integration -count=1 ./...` на Windows | 1 | `fork/exec …\goals.test.exe: An Application Control policy has blocked this file` — Smart App Control заблокировал свежесобранный тестовый бинарник (окружение, от прогона к прогону блокируются разные пакеты; все запущенные тесты прошли). Полный прогон — в контейнере ↓ |
| `docker run --network microinvest-test_default -v <repo>:/repo -w /repo/services/api-go -e CGO_ENABLED=1 -e TEST_DATABASE_URL=…@postgres:5432/… -e TEST_CALCULATION_URL=http://calculation-rust:8081 golang:1.27.3 go test -tags=integration -race -count=1 -v ./...` | 0 | 97 тестов, 0 FAIL, 0 SKIP, гонок нет. Golden end-to-end через живой Rust: все 11 valid совпали с fixture полностью (эхо, итог, каждая точка), `o1` → 422 `OUT_OF_RANGE`, 22 invalid → 422 с полем; ответы детерминированы; refused → 503 за 1.5 ms; зависание Rust → 503 за 2.002 s, пока висит — me/goals/portfolios/transactions 2xx, `readyz` 200 c `calculation: down`; фейковый Rust: 502 на битый JSON/лишнюю точку/413, 503 на 500, тексты Rust клиенту не передаются, в теле к Rust нет PII и токена |
| `docker compose config -q`; `docker compose up --build -d --wait` | 0 / 0 | все сервисы healthy; `readyz` → `{"calculation":"up","postgres":"up"}` |
| `docker inspect <calculation-rust> .Config.Env` | 0 | `RUST_LOG`, `CALC_BIND_ADDR`, `PATH`, `SSL_CERT_FILE` — нет `DATABASE_URL`, `JWT_SECRET`, `POSTGRES_*`; `User=nonroot`, `ReadonlyRootfs=true`; `docker port` — пусто |
| `curl -w '%{http_code} %{time_total}'` `POST /api/v1/projections` (1500.00 / 3000.00 / 36 / 6.0000), ×5 | 0 | 200 за 0.032 / 0.022 / 0.005 / 0.012 / 0.022 s; `estimated_final_value` "119803.34", `total_contributed` "109500.00", 37 точек, disclaimer |
| `docker compose stop calculation-rust` → прогноз ×3 | 0 | 503 `CALCULATION_UNAVAILABLE` за 0.516 / 0.525 / 0.519 s; `GET /goals` 200, `POST …/transactions` 201, `readyz` 200 (`calculation: down`) |
| `docker compose start calculation-rust` → прогноз | 0 | 200 за 0.023 s |
| `docker compose pause calculation-rust` (TCP принимается, ответа нет) → прогноз ×3 | 0 | 503 за 2.005 / 2.010 / 2.018 s; goals 200, transactions 201, `readyz` 200 (`calculation: down`) |
| `docker compose unpause calculation-rust` → прогноз | 0 | 200 за 0.021 s; контейнер снова healthy |
| `grep -rln calculation internal/{transactions,goals,portfolios}` | 1 | пусто (`internal/learning` проверен в P6) |

## P6 — обучение, тесты и достижения (2026-11-11)

| Команда (в `services/api-go`, если не указано иное) | Exit | Результат |
|---|---|---|
| `gofmt -l .` | 0 | пусто |
| `go vet ./...` / `go vet -tags=integration ./...` | 0 / 0 | — |
| `go test -count=1 ./...` на Windows | 1 | `learning.test.exe: An Application Control policy has blocked this file` (Smart App Control, окружение). Прогон в контейнере ↓ |
| `docker run … golang:1.27.3 go test -count=1 ./...` | 0 | все пакеты ok; `learning` unit: 0..3 из 3 (2/3 проходит, 1/3 нет), граница `score*100 >= total*60` (3/5, 2/5, 5/9, 6/10, 59/100, 60/100), PASS_PERCENT=70 → 2/3 не проходит, 7 случаев валидации ответов, хэш не зависит от порядка, публичные DTO без полей правильности, `gradingOption` сериализуется в `{}` |
| `docker run … golang:1.27.3 go test -tags=integration -race -count=1 -v ./...` | 0 | 111 PASS, 0 FAIL, 0 SKIP, гонок нет. Learning: 3 модуля по `display_order`, все `not_started`; рекурсивный поиск `is_correct`/`correct`/`correct_option_id`/`answer` в ответах modules, module, attempts, progress — 0; у вариантов только `id`/`label`; неопубликованный модуль не в списке и 404; 1/3 → FAIL без наград; 2/3, 3/3 → PASS; повтор тем же ключом (ответы в другом порядке) → 200, тот же `attempt_id`/`created_at`/`new_achievements`/`earned_at`, попыток не прибавилось; тот же ключ с другими ответами или модулем → 409; 11 случаев 422 (нет ключа, нет/пустые ответы, не все вопросы, дубликат, чужой вопрос, вариант другого вопроса/модуля, битый UUID, `score`/`passed` от клиента) — попытки не созданы; повторная сдача модуля 1 → `new_achievements=[]`; прогресс 0→33→66→100; третий модуль → `THREE_LESSONS_PASSED`; `source_attempt_id` = выдавшая попытка; 3 модуля параллельно ×5 раундов → оба достижения ровно по разу; 10 параллельных запросов с одним ключом → один 201, одна попытка; пользователь B не видит прогресс/достижения/статусы A, ключ A у B создаёт попытку B |
| Негативная проверка: `SELECT 1 FROM users WHERE id=$1` без `FOR UPDATE`, `-run TestParallelPassesAwardBothOnce -count=3` | 1 | 3/3 FAIL: `awarded map[FIRST_LESSON_PASSED:1]` — `THREE_LESSONS_PASSED` теряется; файл восстановлен из копии (`git status` — без изменений `attempts.go`) |
| `grep -rn calculation internal/learning internal/achievements` | 1 | пусто — обучение и награды Rust не вызывают |
| `docker compose up --build -d api-go` | 0 | контейнер пересобран, `readyz` 200 |
| `curl …/learning/modules/<m1> \| jq . \| grep -ic correct` | 1 | `0` |
| `POST …/learning/modules/<m1>/attempts` (ответы из `learning_answer_key.json`) ×2 с одним ключом | 0 | 201, затем 200 `{"score":3,"passed":true,"new":["FIRST_LESSON_PASSED"]}` |
| то же для модуля 2 ×2, затем тот же ключ с вариантом не из модуля | 0 | 201 200 422 |
| `GET /learning/progress`; `GET /achievements` | 0 | `{"total_modules":3,"passed_modules":1,"progress_percent":33}`; FIRST `unlocked:true`, THREE `false` |
| `docker compose logs api-go --since 2m \| grep -ic "is_correct\|password"` | 1 | `0` |

## P7 — Flutter-клиент (2026-11-11)

Окружение: Windows 11 Home 10.0.26200, i7-8750H, 7.8 ГБ RAM; Flutter 3.47.9 / Dart 3.13.7; Android SDK 35, эмулятор `microinvest_api35` (x86_64, `-gpu swiftshader_indirect -memory 1536 -no-window`); backend — `docker compose` (проект `microinvest`, `127.0.0.1:8080`, из эмулятора `10.0.2.2:8080`); Gradle `-Xmx2g`.

| Команда (из `mobile/`) | Exit | Время | Результат |
|---|---|---|---|
| `flutter analyze` | 0 | 19 s | No issues found |
| `dart format --output=none --set-exit-if-changed lib test integration_test test_driver` | 0 | 1 s | 67 файлов, 0 изменено |
| `flutter test` | 0 | 40 s | 109 PASS, 0 FAIL (в т.ч. `test/adaptive/layout_test.dart` — 17 экранов × 3 конфигурации) |
| `flutter test integration_test/app_flow_test.dart -d emulator-5554 --dart-define=API_BASE_URL=http://10.0.2.2:8080` | 0 | 01:21 (+ сборка ~50 s) | All tests passed: регистрация → 0,00 ₽ → цель → взнос 1 500,00 → история → прогноз 19 500,00 / 20 095,86 ₽ с дисклеймером → 3 урока → «Получено 2 из 2» → главная 1 500,00 ₽ |
| `bash scripts/extract-screenshots.sh <лог>` (из корня) | 0 | 1 s | 13 PNG 1080×2400 в `docs/screenshots/`, сигнатура PNG проверена |
| `grep -rn SharedPreferences lib/` | — | — | 1 совпадение — комментарий «никогда — в SharedPreferences» |
| `grep -rnE "localhost\|127\.0\.0\.1\|10\.0\.2\.2\|eyJ" lib/` | — | — | 1 совпадение — doc-комментарий `app_config.dart` |

Предыдущие прогоны (исправлены до итогового): `flutter drive` — изолят не отдавал `ext.flutter.driver` > 10 мин (обход — `flutter test`); assertion суммы «0,00 ₽» — ключ висел на самом `Text` (`matchRoot: true`); ожидание кнопки теста вне видимой области ленивого списка (ожидание заголовка «Отвечено 0 из N»); сборка Gradle с шаблонными `-Xmx8G` — TimeoutException.

## P8 — E2E, безопасность, fault injection (2026-11-11)

Окружение: Windows 11 Home 10.0.26200, i7-8750H, 7.8 ГБ RAM; Docker 29.9.3 / Compose 5.7.0 (WSL2); Go 1.27.3 (e2e — на хосте, остальные Go-тесты — в `golang:1.27.3`); Rust 1.99.1; Flutter 3.47.9; PostgreSQL 16.15 (tmpfs). Стенд — `compose.test.yaml` (проект `microinvest-test`, API `127.0.0.1:18080`). Итоговый прогон — с чистого стенда, команды из корня репозитория в Git Bash.

| Команда | Exit | Время | Результат |
|---|---|---|---|
| `make reset-test-db` | 0 | 3 s | стенд удалён (`down -v`); защита: `COMPOSE_TEST_PROJECT=microinvest bash scripts/reset-test-db.sh` → exit 1 «ожидался microinvest-test» |
| `make test-e2e` (поднимает стенд `--wait`) | 0 | 44 s | 18 PASS, 0 FAIL — список ниже |
| `make smoke` | 0 | 2 s | `SMOKE OK`: healthz/readyz → регистрация → me → портфель 0.00 → цель → взнос 1500.00 → повтор тем же ключом (200, тот же id) → прогноз 13 точек → модули без `is_correct` → попытка 3/3 → `FIRST_LESSON_PASSED`; на основном стенде (`API_BASE_URL=http://localhost:8080`) — тоже OK |
| `make acceptance` | 0 | 12 s | `ACCEPTANCE OK (шаги 3–14)`: прогноз 1500+3000×36 @6 % — 37 точек, внесено 109500.00, оценка 119803.34; stop Rust → 503 `CALCULATION_UNAVAILABLE` за 608 мс, взнос 201; start → 200; restart Go → данные на месте; второй пользователь → 404 |
| `make test-integration` | 0 | 22 s | Go `-tags=integration -race` в контейнере: 13 пакетов ok (auth, calculation, config, goals, health, httpx, learning, money, portfolios, projections, repository, server, transactions); в сообщении коммита P8.1 ошибочно указано 12 |
| `make verify-no-secrets` | 0 | 7 s | Git, логи обоих стендов, debug-APK — OK. Негативная проверка: `JWT_SECRET=…` и `BEGIN RSA PRIVATE KEY` в индексированном файле → FAIL, exit 1 (файл удалён из индекса) |
| `make lint` | 0 | 27 s | gofmt/vet, `cargo fmt --check`/clippy `-D warnings`, `dart format`/`flutter analyze` — без замечаний |
| `make test` | 2 → 0 | 106 s | первый запуск: Rust `properties-*.exe` заблокирован Smart App Control (`os error 4551`, R-02); после повтора — doc-тесты `E0463 can't find crate for thiserror` (устаревший артефакт в `target/`, исправлено `cargo clean -p thiserror -p thiserror-impl`). Итог: Go 10 пакетов ok (`-race`, контейнер), Rust 35 passed (17 unit, 4 golden, 11 HTTP, 3 property) + 0 doc, Flutter 109 passed |

**E2E (`tests/e2e`, `go test -tags=e2e -count=1 -v ./...`) — соответствие сценариям P8 §5:**

| № | Тест | Факт |
|---|---|---|
| 1 | `TestNFR04_SQLInjection` | инъекции в email → 422, login → 401/422, path → 4xx; title `x'); DROP TABLE users;--` сохранён как текст; таблиц и `users` не изменилось |
| 2 | `TestNFR02_ForeignResources404` | 6 запросов B к ресурсам A → 404 без email/id/сумм A; баланс и цель A неизменны |
| 3 | `TestNFR01_JWTRejected` | 11 видов токенов → 401 `UNAUTHENTICATED`; валидный тестовый → 200 |
| 4 | `TestNFR03_MissingIdempotencyKey` | без ключа / не-UUID / пробелы → 4xx, 0 строк |
| 5 | `TestNFR03_SameKeyDifferentBody409` | 409 `IDEMPOTENCY_CONFLICT`, баланс 1500.00; для попыток — 409 по ответам и по модулю |
| 6 | `TestNFR03_TenConcurrentSameKey` | один 201, один id, 1 строка; 10 параллельных попыток — один `attempt_id`, одно достижение |
| 7 | `TestNFR03_TimeoutThenRetrySameKey`, `TestNFR03_ConnectionDroppedAfterSend` | тайм-ауты 1–250 мс: 1 мс → повтор 201, ≥ 5 мс → 200; разрыв сокета после отправки ×5 → повтор 201 (сервер откатывает); всегда ровно 1 строка на ключ. Случай «COMMIT, ответ потерян» детерминированно — P4 `TestLostResponseRetry` |
| 8 | `TestFR08_RepeatLessonOneAchievement` | 3 сдачи → 1 достижение, 3 попытки; 3 урока → 2 достижения; баланс 0.00 |
| 9 | `TestNFR04_BodyTooLarge413` | ≈ 72 KiB на 7 write-эндпоинтах → 413 `PAYLOAD_TOO_LARGE` |
| 10 | `TestNFR04_MalformedAndWrongTypes` | 3 × 400, 13 × 422 с верным `details.field`, `text/plain` → 422 |
| 11 | `TestNFR02_NoSensitiveFields` + проверка каждого ответа в `client.do` | `password_hash`, `is_correct`, `$argon2id$` не найдены |
| 12 | `TestFR01_LoginRateLimit` | 5 × 401, 6-й → 429 `RATE_LIMITED`, `Retry-After` в 1..60 |
| 13 | `TestNFR05_RustStopped` | 503 за 0.50 s; цели/взнос/история/уроки/достижения работают; `readyz` calculation=down; после start → 200 |
| 14 | `TestNFR05_RustTimeout` | `pause` → 503 за 2.004 s; основные операции работают |
| 15 | — (unit/integration P5) | `TestCalculateUnexpectedClientErrorIsBadGateway`, `TestCalculateServerErrors`, `TestProjectionRustFailuresMapped` |
| 16 | `TestNFR05_RustNotPublished` | `127.0.0.1:8081` отклоняет; в `compose.yaml` у Rust/Postgres нет `ports` |
| 17 | `TestNFR01_NoSecretsInLogs` | ≈ 300 KB логов api-go + calculation-rust: нет паролей 18 пользователей прогона, JWT, `$argon2id$`, `Authorization: Bearer`, секретов стенда; `request_id` есть |
| 18 | `TestFR03_PersistenceAfterRestart` | `restart api-go` → тот же токен, цель/баланс/прогресс на месте, вход работает |

**Найденные дефекты P8:**

| # | Дефект | Серьёзность | Статус |
|---|---|---|---|
| 1 | `scripts/lib.sh`: тело запроса через аргумент `--data` в Git Bash на Windows искажало кириллицу (название цели «Обучение» сохранялось как «��������») | средняя (скрипт, не API) | исправлено в P8.7: `--data-binary @file` |
| 2 | `verify-no-secrets.sh` (черновик): шаблон `-----BEGIN…` воспринимался `git grep` как опция; после правки allow-list — пустая альтернатива `'|…'` отключала все проверки (exit 0 при подложенном секрете) | высокая (ложный PASS) | исправлено до коммита P8.6; негативная проверка добавлена в отчёт |
| 3 | Rust doc-тесты на Windows: `E0463 thiserror` из-за устаревшего артефакта в `target/` | низкая (окружение) | `cargo clean -p thiserror -p thiserror-impl` |

Дефектов в Go API и Rust e2e-прогоны не выявили. Мобильный E2E (P7.13, эмулятор) — **НЕ ЗАПУСКАЛОСЬ**: блокер B-05 (нет места на диске).

## P9 — CI, замеры, релизная сборка (2026-11-12)

Окружение: то же, что P8; Go обновлён до 1.27.4 (`winget upgrade GoLang.Go`, после GO-2026-6859). Команды — из корня репозитория в Git Bash.

| Команда | Exit | Время | Результат |
|---|---|---|---|
| `grep -rn ':latest' compose*.yaml .github` | 1 | — | совпадений нет |
| `make up` + `docker ps` | 0 | ~1 min | `api-go 0.0.0.0:8080->8080`, `calculation-rust 8081/tcp`, `postgres 5432/tcp` (без проброса); `/readyz` → ready |
| `make load-test` | 0 | 16 min | A/B/C × 3 × 60 s × 10 VU + D; все check 100 %; таблица и выводы — `docs/performance/README.md` |
| `flutter build apk --release --dart-define=API_BASE_URL=https://api.example.invalid` | 0 | 225 s | 53.2 MB; merged manifest (оба файла `release`) — `usesCleartextTraffic="false"`, `"true"` нет; debug network config в release не попадает |
| `flutter build apk --debug --dart-define=API_BASE_URL=http://10.0.2.2:8080` + `adb install -r` | 0 | 39 s | эмулятор `microinvest_api35`; вход через UI → Go: `POST /auth/login 200`, `GET /portfolios`, `/goals`, `/learning/progress`, `/portfolios/{id}` → 200; скриншот `docs/screenshots/p9_debug_apk_dashboard.png` |
| `bash scripts/verify-no-secrets.sh` | 0 | 9 s | Git, логи стенда, debug- и release-APK — OK |
| `make ci-local` | — | ~10 min | contract-lint PASS, go-lint-test PASS (10 пакетов + `-race`), go-integration PASS (13 пакетов); rust-lint-test — FAIL окружения (Smart App Control, `os error 4551` на build-скрипте `zmij`, R-02); flutter-check — format/analyze OK, затем процесс **остановлен системой из-за нехватки RAM** (не провал проверок); docker-build, integration, security, android-build в этом запуске НЕ ЗАПУСКАЛИСЬ |
| Rust в контейнере `rust:1.99.1-slim-bookworm` (`cargo fmt --check`, `clippy -D warnings`, `cargo test --all --locked`) | 0 | ~4 min | 35 passed (17 unit, 4 golden, 11 HTTP, 3 property) |
| `dart format --set-exit-if-changed .`, `flutter test` | 0 | 40 s | 109 passed |
| `make test-stand && make smoke && make acceptance` | 0 | 3 s / 11 s | `SMOKE OK`, `ACCEPTANCE OK (шаги 3–14)` |
| `make test-e2e` | 1 | — | **НЕ ЗАПУСКАЛОСЬ** по существу: компиляция тестов на хосте блокируется Smart App Control (`link.exe` из toolchain в кэше модулей, после установки Go 1.27.4 — `asm.exe`), 8 повторов. Последний зелёный прогон — P8 (18 PASS) |
| security (`govulncheck`, `cargo audit`, `gitleaks`), android-build | 0 | — | прогнаны при коммите P9.5 (`2f635aa`): 0 достижимых уязвимостей, 0 advisories, no leaks; APK без секретов |

**CI на сервере НЕ ЗАПУСКАЛСЯ** (R-01: удалённого репозитория нет). Badge не добавлен.

**Найдено в P9:**

| # | Наблюдение | Серьёзность | Статус |
|---|---|---|---|
| 1 | GO-2026-6859 в `net/http` go1.27.3 (достижимая) | высокая | исправлено: Go 1.27.4 (`ec63e8d`) |
| 2 | При остановленном Rust 503 приходит через ~500 мс (DialTimeout), прогнозы — 20 RPS на 10 VU | низкая (бюджет 2 s соблюдён) | записано; circuit breaker — предложение |
| 3 | Docker Desktop завис на 3-м прогоне сценария A (первая попытка нагрузочного теста) | окружение | перезапуск Docker/WSL, полный повторный прогон; описано в RUNBOOK |
| 4 | Первый вход в APK после простоя — 10,5 s на сервере (swap при запущенном эмуляторе, 8 ГБ RAM), клиент показывает «Нет связи с сервером» по `receiveTimeout` 10 s | окружение (B-04) | повторный вход — 0,4 s; описано в RUNBOOK |

## Детали P1

Проверенные ограничения (`assert_constraints.sql`): канонический email, уникальность email, только Argon2id-хэши, `period_months` 0/601, пустой `title`, `target_amount < 1.00`, `contribution_amount = 0`, валюта ≠ RUB, сумма взноса 0 и > 1 000 000.00, `operation_type` ≠ CONTRIBUTION, взнос в чужой портфель (составной FK), повтор `idempotency_key`, `request_hash` не hex, второй верный вариант, ответ вариантом другого вопроса, `score > total`, дубль достижения, неизвестный код достижения, не-демо инструмент, отрицательные `units`.

## E1 — курс финансовой грамотности (2026-11-12)

| Команда | Код | Время | Результат |
|---|---|---|---|
| `go run ./cmd/coursegen -check` + `go test ./cmd/coursegen` (контейнер `golang:1.27.4`) | 0 | <1 s | 5 разделов, 17 уроков; сгенерированные файлы актуальны; проверка контента отклоняет плохие данные и запрещённые слова |
| `db-migrate` на БД со старым seed и попыткой по модулю 1 → новый seed ×2 | 0 | — | `assert_seed` OK, `assert_constraints` OK (29 случаев), попытка и её ответы сохранены; 85 карточек / 85 вопросов / 255 вариантов / 9 достижений / 5 разделов |
| `migrate down 1 → up`, seed ×2, assert'ы | 0 | — | OK |
| `make test-integration` (`-race`) | 0 | ~1 мин | все пакеты ok, в т.ч. `learning`: блокировка, разбор, весь курс с наградами на каждом шаге, конкурентная сдача последнего урока раздела, перенос прогресса старого модуля |
| `make test-contract` | 0 | <1 s | examples соответствуют схемам |
| `make test-e2e-docker` | 0 | 19 s | 18/18 PASS (в т.ч. отказ Rust, перезапуск Go, отсутствие утечек вне `results`) |
| `make smoke` | 0 | 3 s | SMOKE OK, включая 409 `MODULE_LOCKED` и разбор 5/5 |
| `make acceptance` | 0 | 14 s | шаги 3–14 OK, прогресс 3 из 17 |
| `flutter analyze` / `flutter test` | 0 / 0 | 30 s | без замечаний / 112 passed |
| `flutter test integration_test/app_flow_test.dart -d emulator-5554 --dart-define=API_BASE_URL=http://10.0.2.2:8080` | 0 | 01:13 | All tests passed: … → 3 урока по карточкам → «Получено 2 из 9» → главная |
| Rust fmt/clippy/test (контейнер `rust:1.99.1-slim-bookworm`) | 0 | ~1 мин | 35 тестов ok |
| `make lint` на хосте | 2 | — | `cargo clippy`: SAC блокирует `serde_derive-*.dll` (R-02); Go/Dart/Rust-части прогнаны отдельно → 0 |

Найдено и исправлено:

| Дефект | Как найден | Исправление |
|---|---|---|
| В генерируемом seed не было `;` после вставки карточек | `db-migrate` на тестовом стенде | `cmd/coursegen` |
| При переходе урок → урок оставалась последняя страница карточек предыдущего урока | Flutter integration test на эмуляторе (урок 2) | `ValueKey` по id в маршруте и widget-тест |
| `LinearProgressIndicator` с `semanticsValue` внутри `PageView` вызывал assert семантики в flutter_test | widget-тесты | semantics-параметры убраны, страница показана текстом «N / M» |

## E2 — стрик обучения (2026-11-12)

| Команда | Код | Время | Результат |
|---|---|---|---|
| `go test ./internal/streak/` (контейнер `golang:1.27.4`) | 0 | <1 s | серия до сегодня/вчера, разрыв, граница месяца; 20:59 UTC = 12.11 в Москве и 13.11 во Владивостоке; проверка поясов (`Local`, пустой, `../etc/passwd` отклоняются) |
| `migrate up` / `down 1` → `up` на тестовом стенде, `assert_constraints` | 0 | — | 32 случая OK (в т.ч. день с чужой попыткой и повтор `first_attempt_id` отклоняются) |
| `make test-integration` (`-race`) | 0 | ~1 мин | `learning`: 3 дня подряд → `STREAK_3`, пропуск → 0 и longest 3, «вчера» → `today_completed=false`, FAIL не засчитывает, две попытки за день → 1 строка, повтор по ключу на следующий день → тот же streak, 23:59/00:01 МСК vs Владивосток, 10 параллельных → 1 день и одна `extended_today`, изоляция; `users`: `PATCH /me` (валидация, лимит 24 ч по фиксированным часам, `Retry-After: 82800`, 5 параллельных смен → одна успешная) |
| `go test -tags=integration -race -count=30 -run 'TestStreakConcurrentSameDay\|TestStreakSameDayFailedAndReplay' ./internal/learning/` | 0 | 42 s | 30/30 |
| `make test-contract`; redocly lint | 0 / 0 | <1 s | examples соответствуют схемам; описание валидно |
| `make test-e2e-docker` | 0 | 24 s | 19/19 PASS; новый `TestE2_StreakAfterLesson`; при остановленном Rust стрик работает (`checkCoreWorks`) |
| `make smoke` / `make acceptance` / `make verify-no-secrets` | 0 / 0 / 0 | 6 s / 12 s / — | OK |
| Основной стенд (distroless): `PATCH /api/v1/me {"time_zone":"Asia/Vladivostok"}` | — | — | 200, `time_zone` в ответе; `/learning/streak` считает в этом поясе |
| `flutter analyze` / `flutter test` | 0 / 0 | 32 s | без замечаний / 121 passed |
| `flutter test integration_test/app_flow_test.dart -d emulator-5554 --dart-define=API_BASE_URL=http://10.0.2.2:8080` | 1 → 0 | 01:15 | 1-й прогон: регистрация 500 — Go 11 s не мог разрешить `postgres` во время загрузки эмулятора (B-04); повтор без изменений кода → All tests passed, «Серия: 1 день подряд», на главной «1 день / Сегодня занятие выполнено»; эмулятор (GMT) вызвал `PATCH /me` → 200 |
| `make load-test` (опционально) | 124 | 580 s (тайм-аут) | A: 3 прогона, p95 7,19–7,27 мс, 100 % проверок (P9: 6,7–7,2 мс); B/C не завершились; сырые данные P9 восстановлены из Git |

Найдено и исправлено:

| Дефект | Как найден | Исправление |
|---|---|---|
| Подсказка «серию из 3 дня» — неверный падеж | widget-тест | текст «Серия: N дней подряд. Пройдите урок сегодня, чтобы её сохранить» |

## E3 — зелёный современный дизайн (2026-11-13)

| Команда | Код | Время | Результат |
|---|---|---|---|
| `grep -rn "Color(0x" mobile/lib --include=*.dart \| grep -v lib/core/theme/` | 1 (нет совпадений) | <1 s | литералы цветов только в `core/theme/` |
| `dart format --set-exit-if-changed lib test integration_test` | 0 | — | OK |
| `flutter analyze` | 0 | 8 s | No issues |
| `flutter test` | 0 | 26 s | 188 passed: `contrast_test` (WCAG, текст ≥ 4,5:1, крупное ≥ 3:1, обе темы), `design_widgets_test` (компоненты, семантика, зона ≥ 48, disableAnimations, 200 %), `accessibility_test` (главная, цели, путь курса, профиль, достижения × светлая/тёмная — tap target, labels, text contrast; онбординг), `layout_test` (320×568 и 200 % — все экраны), `navigation_test`, `path_test`, `theme_mode_test` |
| `flutter test integration_test/app_flow_test.dart -d emulator-5554 --dart-define=API_BASE_URL=http://10.0.2.2:8080` против `docker compose up --build -d --wait` | 1 → 0 | 01:21 | 1-й прогон: на результате прогноза не найден дисклеймер — он уходил под график за экран; исправлено (закреплён внизу экрана), повтор → All tests passed: регистрация → цель → взнос → прогноз → 3 урока → «Получено 2 из 12» → главная → путь курса → тёмная тема через профиль |
| `bash scripts/extract-screenshots.sh itest.log docs/screenshots` | 0 | — | 18 PNG (01–14 светлая, 15–18 тёмная) |
| `flutter build apk --debug --dart-define=API_BASE_URL=http://10.0.2.2:8080` | 0 | ~100 s | 189,9 МБ (в P9 размер debug не записывался) |
| `flutter build apk --release --dart-define=API_BASE_URL=https://api.example.invalid` | 0 | — | 54,1 МБ (P9: 53,2 МБ; +0,9 МБ — Manrope 4 начертания и `flutter_timezone`) |
| `make verify-no-secrets` | 0 | — | Git, логи, debug- и release-APK — OK |
| Генерация PNG-иконок (`mobile/tool/generate_launcher_icons.py`, Pillow 11.0.0 в `python:3.12.8-slim`) | 0 | — | mdpi…xxxhdpi; визуально проверено |

Найдено и исправлено:

| Дефект | Как найден | Исправление |
|---|---|---|
| Легенда графика прогноза переполнялась при 320 px и 200 % | `layout_test` | текст легенды `Flexible` |
| Дисклеймер прогноза под графиком не виден без прокрутки | integration test на эмуляторе | закреплён в `bottomNavigationBar` экрана результата |

## P10 — итоговая приёмка (2026-11-13)

Подробный протокол — `docs/MVP_ACCEPTANCE.md` §1.

| Команда | Код | Время | Результат |
|---|---|---|---|
| Чистый клон 1 (`1bb4e7d`): `make up` / `ps` / `smoke` / `test` / `test-integration` / `test-e2e` | 0 / 0 / **2** / **2** / 0 / **2** | — | 3 сбоя по README/Makefile: smoke смотрит на тестовый стенд; test-go требовал сеть тестового стенда, cargo и e2e на хосте блокирует R-02 → исправлено P10.1 (`8e5f603`) |
| Чистый клон 2 (`8e5f603`, новый `.env`): `make up`, `ps`, `smoke-up`, `test`, `test-integration`, `test-e2e-docker`, `lint-contracts`, `test-contract`, `smoke`, `acceptance`, `verify-no-secrets` | все 0 | 36 s … 384 s | Go 12 ok, Rust 35, Flutter 188, integration 16 ok, e2e 19 PASS, `ACCEPTANCE OK` за 16 s |
| `make lint` (контейнерный, клон 1 после правки Makefile) | 0 | 200 s | gofmt/vet (+ `-tags=integration`), cargo fmt/clippy `-D warnings`, dart format, flutter analyze |
| `go test -run 'OpenAPI\|Routes' ./internal/server/` | 0 | <1 s | `TestRoutesMatchOpenAPI`, `TestOpenAPIOperationsAreServed` — 22 операции совпадают; негатив: путь `/learning/streak` переименован в контракте → оба теста FAIL (контракт восстановлен) |
| `make down` → `make up` на основном стенде | 0 / 0 | — | users / virtual_transactions / quiz_attempts: 19 / 12 / 19 до и после; том `microinvest_pgdata` сохранён |
| Шпаргалка демонстрации (RUNBOOK §8) на основном стенде | — | — | тот же ключ: 201 → 200, `transaction_count` 1; Rust остановлен — `readyz` `calculation: down`, `status: ready`; второй пользователь → 404 |
| `bash scripts/collect-evidence.sh` | 0 | — | `evidence/20261113-0842.tar.gz`, 56 МБ; проверка каталога на секреты — OK |
| `bash scripts/verify-no-secrets.sh evidence/neg` (JWT, Authorization, значение `JWT_SECRET` из `.env`) | 1 | — | все три найдены — негативная проверка режима каталога |
| `make test-go` и gofmt/vet на HEAD P10 | 0 | 21 s | 12 ok |

Не выполнялось: репетиция демонстрации **человеком** по таймеру на чистой БД. Удалить том демо-стенда можно только с явного подтверждения владельца (`make destroy-volumes CONFIRM=yes`). Автоматизированные части прошли: шаги 3–14 (`make acceptance`, 16 s) и UI-сценарий на эмуляторе (01:21, E3).

## E4 — отказ от серии дней (2026-11-16)

Окружение: та же машина (Windows 11, 7,8 ГБ RAM). Go на хосте заблокирован Smart App Control целиком (`go.exe`: «An Application Control policy has blocked this file», R-02). Поэтому все Go-проверки выполнялись в контейнере `golang:1.27.4`.

| Команда | Код | Результат |
|---|---|---|
| `migrate up 3` → данные E2 (пользователь с `Asia/Vladivostok`, попытка, день активности, `STREAK_3` + `FIRST_LESSON_PASSED`) → `migrate up` | 0 | users 1, attempts 1, достижения `FIRST_LESSON_PASSED`; `STREAK_DAYS` 0, колонок `time_zone*` 0, таблицы дней 0 |
| `migrate down 1` → `up`; seed ×2; `assert_seed.sql`; `assert_constraints.sql` | 0 | `assert_seed: OK`, 29 случаев отклонены |
| `go run ./cmd/coursegen` + `go test ./cmd/coursegen` | 0 | 5 разделов, 17 уроков, без `STREAK_*` |
| `make lint-contracts` / `make test-contract` | 0 / 0 | OpenAPI валиден; примеры соответствуют схемам |
| `make lint` | 0 | gofmt/vet (+integration), cargo fmt/clippy, dart format (82 файла), flutter analyze |
| `make test-go` / `make test-rust` / `flutter test` | 0 / 0 / 0 | Go 11 ok, Rust 35, Flutter 178 |
| `make test-integration` | 0 | 13 пакетов ok, `-race` |
| `make test-e2e-docker` | 0 | 18 PASS (было 19: удалён `streak_test.go`) |
| `make smoke` | 2 → 0 | первый запуск: `/readyz` 503 — стенд ещё перезапускался после fault-injection e2e; повтор → `SMOKE OK` |
| `make acceptance` | 0 | `ACCEPTANCE OK (шаги 3–14)` за 28 s |
| `TestStreakRoutesRemoved` | 0 | `GET /learning/streak`, `PATCH /me` → 404; в OpenAPI операций серии нет |

Не запускалось: integration test на эмуляторе — выполняется в E7.

## E5 — курс инвестирования (2026-11-16)

Окружение то же, что в E4. Go-проверки выполнялись в контейнере `golang:1.27.4` (R-02).

| Команда | Код | Результат |
|---|---|---|
| `migrate down 1` → `up` (000005); seed ×2; `assert_seed.sql`; `assert_constraints.sql` | 0 | `assert_seed: OK`, 34 случая отклонены (E5.1) |
| `docker compose -p microinvest-test run --rm db-migrate` ×2 на заполненной БД | 0 | `db-migrate: done` оба раза; financial-literacy 5/17, investing-masters 4/16 |
| `go run ./cmd/coursegen` | 1 → 0 | первый запуск: запрещённое слово «Покупайте» в неверном варианте ответа (урок `fear-and-greed`), формулировка исправлена; повтор: 9 разделов, 33 урока |
| `go test ./cmd/coursegen` | 0 | `TestCourseShape`: 2 курса, 9 разделов, 33 урока (17 + 16); `TestValidateCourses` |
| `make lint-contracts` / `make test-contract` | 0 / 0 | OpenAPI валиден, `courses.response.200.json` соответствует `CourseList` |
| `make lint` | 0 | gofmt/vet (+integration), cargo fmt/clippy, dart format (83 файла), flutter analyze |
| `make test-go` / `make test-rust` / `flutter test` | 0 / 0 / 0 | Go 11 ok, Rust ok, Flutter 182 (было 178: +4 `courses_test.dart`) |
| `make test-integration` | 1 → 0 | первый запуск: `TestAchievementsAndProgressThroughCourse` ждал, что после первого курса открыты все достижения; проверка уточнена (открыты ровно награды первого курса); повтор: все пакеты ok, `-race`; `TestInvestingCourseIndependentChain` PASS |
| `make test-e2e-docker` | 0 | 18 PASS |
| `make smoke` | 2 → 0 | первый запуск: `/readyz` 503, стенд перезапускался после acceptance; повтор: `SMOKE OK`, каталог из 2 курсов |
| `make acceptance` | 0 | `ACCEPTANCE OK (шаги 3–14)` за 27 s; шаг 10a: каталог 17/16, `MODULE_LOCKED` на 2-м уроке второго курса, 1-й урок сдан без первого курса |

Не запускалось: integration test на эмуляторе — выполняется в E7.

## E6 — circuit breaker Go→Rust (2026-11-16)

| Команда | Код | Результат |
|---|---|---|
| `go test -race -count=3 -run Breaker ./internal/calculation` | 0 | 5 тестов × 3 PASS: порог 4/5, open не вызывает Rust, half-open с одним пробным вызовом, повторное открытие, сброс счётчика на 422/502/200, отмена клиентом, 50 конкурентных вызовов в half-open — до Rust дошёл ровно 1 |
| `make test-go` | 0 | 11 пакетов ok |
| `make test-integration` | 0 | все пакеты ok, `-race` |
| `make lint`; `go vet -tags=e2e ./...` (tests/e2e) | 0 / 0 | без замечаний |
| `make test-e2e-docker` | 0 | 19 PASS (+`TestE6_CircuitBreaker`): 5 отказов по 502 ms, затем 503 за 1 ms; взносы и обучение работают; после готовности Rust прогноз 200 через 3,8 s; в логах Go есть `calculation_circuit` |

Не запускалось: нагрузочный тест прогнозов в отказе Rust (`scripts/load_test.sh`) после E6.

## E8 — «Куда вложить», подбор бумаг Мосбиржи, курс «Практика инвестирования», яркая тема, лёгкий режим (2026-11-19)

Проверки шли на хосте без Docker. Docker Desktop не запущен, поэтому использовался локальный стенд `scripts/local.sh`: PostgreSQL 16 на хосте, БД `microinvest_test`.

| Команда | Код | Результат |
|---|---|---|
| `go run ./cmd/coursegen` | 1 → 0 | первый запуск: запрещённые слова («купите», «покупайте») в уроках, формулировки исправлены; повтор: 3 курса, 12 разделов, 45 уроков |
| `gofmt -l .`, `go vet ./...` (+`-tags=integration`) | 0 | замечаний нет |
| `go test -count=1 ./...` | 0 | 13 пакетов ok, включая `ideas` (план, подбор, инварианты «вложено + остаток = сумма», 503/422/404) и `market` (разбор ISS, кэш, устаревшие данные ≤ 24 ч) |
| `go test -tags live -run TestLivePurchase ./internal/ideas/` | 0 | живой MOEX ISS: 250 000 ₽, 60 мес., умеренный профиль → 5 классов, лесенка ОФЗ из 3 выпусков, 5 акций разных секторов, остаток ≤ 1 ₽ |
| `make local-test-stand` | 0 | миграции 1–5, `assert_seed: OK` |
| `go test -tags=integration -p 1 ./...` на стенде | 1 → 0 | первый запуск: `TestCourseShape` и `TestAchievementsAndProgressThroughCourse` ждали 2 курса / 33 урока / 5 общих достижений; ожидания исправлены на 3 / 45 / 6 (E8.6); повтор: все пакеты ok (без `-race`: на хосте нет gcc) |
| `STAND=local bash scripts/acceptance.sh` | 0 | `ACCEPTANCE OK (шаги 3–14)` за 9 с |
| `curl` `/investment-ideas`, `/investment-ideas/purchase` на стенде | — | план для цели на 48 мес. → ориентир 14,45 %; подбор на 2 500 000 ₽ → 15 бумаг в 5 классах, вложено 2 499 999,48 ₽, остаток 0,52 ₽; чужая цель → 404, `amount=abc` → 422 (`field: amount`), без токена → 401 |
| `flutter analyze` / `dart format --set-exit-if-changed` | 0 / 0 | No issues |
| `flutter test` | 0 | 195 passed (было 182): `invest_test.dart` — 6 сценариев (виджет на главной, план и подбор, смена профиля, 503 биржи, нулевые накопления, переход в расчёт со ставкой); `password_strength_test`; контраст `onBrand`; `/invest` в проверке адаптивности (320×568, 800×360, шрифт 200 %, обе темы) |
| `bash run.sh apk-light` | 1 → 0 | первый запуск: R8 в profile не видел классы плагинов; R8 оставлен только для release; повтор: armeabi-v7a 27,0 МБ, arm64 29,1 МБ |
| `flutter build apk --release --split-per-abi` (android-arm, arm64) | 0 | armeabi-v7a 16,5 МБ, arm64 18,9 МБ (общий APK был 54,1 МБ); секретов в APK нет |

НЕ ЗАПУСКАЛОСЬ:
- интеграционный сценарий `integration_test/app_flow_test.dart` на эмуляторе. В него добавлены шаги 9b («Куда вложить») и 10c (третий курс), а также тёмная тема `/invest`. Лёгкий эмулятор загрузился, но владелец попросил его остановить: ПК сильно тормозил. Прогон — на телефоне по USB: `flutter test integration_test/app_flow_test.dart -d <телефон> --dart-define=API_BASE_URL=http://127.0.0.1:8080` после `adb reverse tcp:8080 tcp:8080`;
- `make test-e2e-local`, `make lint` (cargo clippy) — Rust в E8 не менялся;
- Docker-цели (`make test-integration`, `make smoke`): Docker Desktop не запущен.

## E9 — Go-часть на микросервисах и усиление безопасности (2026-11-20)

Машина: Windows 11 Home, Git Bash, Go 1.27.4, Docker Desktop 29.9.3 (WSL2, 4 ГБ). Коммит `d98aa88`.

| Команда | Код | Результат |
|---|---|---|
| `gofmt -l .`; `go vet ./...`; `go vet -tags=integration ./...` (services/api-go); `go vet -tags=e2e ./...` (tests/e2e) | 0 | без замечаний |
| `go test -count=1 -v ./...` (services/api-go) | 0 | 118 тестов верхнего уровня (+40 подтестов), 15 пакетов ok |
| `make test-stand` | 0 | postgres, db-migrate (`service roles (least privilege)`, проверка прав OK), Rust, шлюз и 4 сервиса healthy |
| `make test-integration` (`-race`, с `-v`) | 0 | 172 теста верхнего уровня, из них 54 интеграционных, в т. ч. `TestMicroservicesUserFlowThroughGateway`, `TestMicroserviceRejectsCallsBypassingGateway` |
| `make test-e2e-docker` | 0 | 24 PASS, 0 SKIP: +`TestE9_ReadyzListsMicroservices`, `_NetworkSegmentation`, `_DirectCallBypassingGatewayRejected`, `_ServiceRolesLeastPrivilege`, `_ForgedInternalHeadersIgnored`; Rust остановлен — 503 за 2 ms, пауза — 503 за 2,004 s, breaker открыт — 503 за 1 ms, восстановление через 4,7 s |
| `make smoke`; `make acceptance` | 0 / 0 | `SMOKE OK` за 7–9 s; `ACCEPTANCE OK (шаги 3–14)` за 16–29 s |
| `make up`; `docker compose ps`; `make smoke-up` | 0 | 7 контейнеров healthy, опубликован только `gateway 0.0.0.0:8080`; `SMOKE OK` за 8 s; подбор бумаг MOEX через сеть `egress` — 200 |
| `docker inspect microinvest-<svc>-1` (имена переменных) | 0 | `JWT_PRIVATE_KEY` только у auth-service; 4 `*_SERVICE_KEY` только у gateway |
| `make verify-no-secrets`; негативно — каталог с подложенным `JWT_PRIVATE_KEY=<ключ>` | 0 / 1 | OK / ключ найден |
| `make lint-contracts` | 0 | OpenAPI валиден |
| `GATEWAY_RATE_LIMIT_PER_SEC=0 make test-stand && RUNS=1 DURATION=30s WARMUP=10s PAUSE=5 LOAD_OUT=tmp/load-e9 bash scripts/load_test.sh` | 0 | A 1866 RPS p95 9,9 ms; B 2152 / 8,5; C 1452 / 13,4; D: 503 за p95 17 ms, A параллельно 941 / 19,4; 0 % неожиданных ошибок |

Первый прогон e2e: 23 PASS, 1 FAIL — `TestE9_DirectCallBypassingGatewayRejected` («Rust доступен из сети data»). Причина — тестовый стенд: postgres в `compose.test.yaml` дополнительно подключён к сети `default`, где есть Rust. Тест переписан на одноразовый контейнер только в сети `data`, повторный прогон — 24 PASS.

Не запускалось: полный нагрузочный профиль (3 × 60 s) после E9; `scripts/local.sh up` и `run-lite.cmd` после E9 (нет `psql` в PATH); `make lint` для Rust и Flutter (не менялись).
