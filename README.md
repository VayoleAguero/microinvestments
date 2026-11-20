# MicroInvest Edu

> **Учебный симулятор. Все операции и суммы виртуальные. Расчёты не гарантируют будущую доходность.**
> Никаких реальных денег, брокерских поручений, банковских интеграций и биржевой торговли.

Образовательный мобильный MVP микроинвестирования с геймификацией: пользователь ставит цель в RUB, делает условные (виртуальные) взносы в демонстрационный портфель, смотрит расчётный сценарий накоплений, проходит короткие уроки и получает достижения **за обучение**.

**Что реализовано, запуск одной командой (`bash run.sh`) и чек-лист ручной проверки — [`OVERVIEW.md`](OVERVIEW.md).**

Проект выполняется в рамках ВКР; инженерный контракт — [`AGENT_IMPLEMENTATION_PLAN_MICROINVEST_GO_RUST.md`](AGENT_IMPLEMENTATION_PLAN_MICROINVEST_GO_RUST.md), пошаговые инструкции — [`docs/stages/`](docs/stages/README.md), текущий статус — [`docs/IMPLEMENTATION_STATUS.md`](docs/IMPLEMENTATION_STATUS.md).

## Архитектура

```text
[Flutter mobile app (Android)]
      | HTTPS (REST/JSON, Bearer JWT)
      v
[Go API — единственный публичный backend]
      |                          |
      | SQL (транзакции)          | внутренний HTTP/JSON, таймаут 2 s
      v                          v
[PostgreSQL]            [Rust Calculation Service (stateless, без БД)]
```

Подробнее — [`docs/ARCHITECTURE.md`](docs/ARCHITECTURE.md), обоснование границы Go/Rust — [`docs/adr/001-service-boundary.md`](docs/adr/001-service-boundary.md), отказ от серии дней — [`docs/adr/002-remove-learning-streak.md`](docs/adr/002-remove-learning-streak.md).

## Структура репозитория

| Каталог | Содержимое | Появляется на этапе |
|---|---|---|
| `docs/` | статус, архитектура, ADR, инструкции этапов, отчёты | P0 |
| `contracts/` | OpenAPI публичного и внутреннего API, примеры, fixtures | P1 |
| `db/` | миграции, seed, SQL-скрипты | P1 |
| `services/calculation-rust/` | Rust-сервис прогнозов | P2 |
| `services/api-go/` | Go API | P3–P6 |
| `mobile/` | Flutter-приложение | P7 |
| `scripts/`, `Makefile`, `compose*.yaml` | запуск, тесты, нагрузка | P1–P9 |

## Требования к окружению

| Инструмент | Версия (зафиксирована при аудите P0) | Назначение |
|---|---|---|
| Git | 2.56 | контроль версий |
| Docker Desktop (WSL2 backend) + Compose v2 | см. `docs/IMPLEMENTATION_STATUS.md` | запуск PostgreSQL, Go, Rust |
| Go | 1.27.x | Go API (локальные тесты) |
| Rust (rustup, stable, MSVC) + VS Build Tools C++ | 1.99.x | Rust-сервис (локальные тесты) |
| Flutter / Dart | 3.47.9 / 3.13.7 | мобильный клиент |
| Android Studio + Android SDK, эмулятор | API 34+ | сборка и запуск APK |
| GNU Make, jq, bash (Git Bash) | любые актуальные | `make`-цели и скрипты |

Фактические версии и известные ограничения стенда — в [`docs/IMPLEMENTATION_STATUS.md`](docs/IMPLEMENTATION_STATUS.md#окружение).

> **Windows:** путь к рабочей копии должен состоять из ASCII-символов и находиться вне OneDrive (например, `C:\Users\<имя>\Desktop\microinvestments` или `C:\dev\microinvest-edu`) — иначе Flutter/Gradle и bind-mount Docker работают нестабильно. Скрипты `.sh` запускаются через Git Bash: `"C:\Program Files\Git\bin\bash.exe" scripts/smoke.sh`.

## Быстрый старт

Нужны только Git, Git Bash (Windows), GNU Make, jq, curl и Docker с Compose v2. Go, Rust и Node на хосте не требуются: тесты и линтеры идут в контейнерах. Flutter нужен для мобильного клиента.

```bash
git clone <url> microinvestments && cd microinvestments   # Windows: ASCII-путь вне OneDrive
cp .env.example .env
# в .env: ключи JWT ← (cd services/api-go && go run ./cmd/jwtkeygen); POSTGRES_PASSWORD, DB_PASSWORD_*
# и *_SERVICE_KEY ← openssl rand -hex 24 / -hex 32 (подробно — комментарии в .env.example)
make up                     # сборка, миграции, seed курса, запуск (docker compose up --build -d --wait)
make ps                     # postgres, calculation-rust, gateway и 4 Go-сервиса — healthy
make smoke-up               # ключевой сценарий против основного стенда (localhost:8080), ≤ 30 с
```

Мобильный клиент (эмулятор Android, стенд запущен):

```bash
cd mobile
flutter run -d emulator-5554 --dart-define=API_BASE_URL=http://10.0.2.2:8080
```

Подробности — [`docs/RUNBOOK.md`](docs/RUNBOOK.md): реальный телефон, APK, типичные проблемы, бэкап.

### Проверки

| Команда | Что делает | Стенд |
|---|---|---|
| `make lint` | gofmt/vet, cargo fmt/clippy (в контейнерах), dart format/analyze | — |
| `make lint-contracts`, `make test-contract` | OpenAPI (redocly) и примеры по схемам | — |
| `make test` | unit Go (`-race`) и Rust в контейнерах, `flutter test` | — |
| `make test-integration` | Go integration с одноразовой БД | поднимает тестовый |
| `make test-e2e-docker` | 19 HTTP-сценариев безопасности, идемпотентности и отказа Rust (`make test-e2e` — то же на хосте, нужен Go; на Windows со Smart App Control используйте `-docker`) | поднимает тестовый |
| `make smoke`, `make acceptance` | smoke и сценарий приёмки §15 | тестовый (`make test-stand`, 127.0.0.1:18080) |
| `make verify-no-secrets` | секреты в Git, логах и APK | — |

Тестовый стенд (`microinvest-test`, БД на tmpfs) никогда не трогает основной; удалить — `make reset-test-db`.

### Запуск без Docker (лёгкий режим)

Если Docker Desktop слишком тяжёл для машины, тот же стенд поднимается нативно: PostgreSQL 16 на хосте, Go API и Rust — обычные процессы на loopback (`scripts/local.sh`). Нужны Go 1.27, Rust 1.99, PostgreSQL 16 (`psql`), `migrate`; для `-race` — gcc в `PATH` (Windows: `winget install BrechtSanders.WinLibs.POSIX.UCRT`). На Windows Smart App Control должен быть выключен — иначе он блокирует `go.exe` и сборку Rust (R-02).

```bash
winget install PostgreSQL.PostgreSQL.16      # пароль суперпользователя → .env.pgsuper: PGSUPER_PASSWORD=...
go install -tags postgres github.com/golang-migrate/migrate/v4/cmd/migrate@v4.18.3
bash scripts/local.sh db-init                # роли и БД microinvest, microinvest_test (один раз)
make local-up                                # сборка, миграции, seed, запуск: API 127.0.0.1:8080, Rust 127.0.0.1:8081
make smoke-local                             # ключевой сценарий против основного стенда
make local-down                              # остановить оба стенда (данные в PostgreSQL сохраняются)
```

| Команда | Аналог в Docker |
|---|---|
| `make lint-local` | `make lint` |
| `make test-local` (`GO_RACE=` — без `-race`) | `make test` |
| `make test-integration-local` | `make test-integration` |
| `make test-e2e-local` (`E2E_STAND=local`) | `make test-e2e-docker` |
| `make acceptance-local` | `make test-stand && make acceptance` |
| `CONFIRM=yes bash scripts/local.sh destroy-main` | `make destroy-volumes CONFIRM=yes` |

**Слабый ПК или старый телефон (E8).** `bash run.sh phone-lite` запускает стенд и ставит на телефон, подключённый по USB, быструю AOT-сборку только для ARM: armeabi-v7a — 27 МБ, debug — 190 МБ. Эмулятор не нужен, Gradle останавливается сразу после сборки. `bash run.sh apk-light` только собирает такие APK. Release-APK с R8 занимает 16,5 МБ (armeabi-v7a). Минимальная версия Android — 7.0 (API 24): ниже Flutter не работает.

**Данные биржи (E8).** Подбор бумаг `GET /investment-ideas/purchase` читает открытые котировки MOEX ISS по адресу `MARKET_DATA_URL` (по умолчанию `https://iss.moex.com/iss`; токен не нужен). Данные кэшируются на 10 минут. Если биржа недоступна, сервер до 24 часов отдаёт последние полученные данные, а после этого отвечает 503 `MARKET_DATA_UNAVAILABLE`. Значение `MARKET_DATA_URL=off` отключает биржу: тестовый стенд Docker работает без внешней сети.

Тестовый стенд без Docker: API 127.0.0.1:18080, Rust 127.0.0.1:18081, БД `microinvest_test` пересоздаётся перед каждым прогоном. Остановка, пауза и перезапуск Rust/Go в e2e выполняются через `scripts/local.sh ctl`. Логи — `tmp/local/*.log` (проверяются `make verify-no-secrets`). Эмулятор Android обращается к стенду так же: `http://10.0.2.2:8080`.

### Пример API

```bash
cp .env.example .env                     # заменить ключи JWT (go run ./cmd/jwtkeygen), пароли БД и ключи сервисов
docker compose up --build -d --wait      # postgres + db-migrate + calculation-rust + gateway + 4 сервиса
curl -s localhost:8080/readyz            # {"components":{"postgres":"up"},"status":"ready"}
curl -s -H 'Content-Type: application/json' \
  -d '{"email":"student@example.org","password":"ChangeMe_12345"}' \
  localhost:8080/api/v1/auth/register    # 201 + access_token
curl -s -H "Authorization: Bearer <token>" localhost:8080/api/v1/me

# цели и учебный портфель (все суммы — строки, виртуальные)
curl -s -H "Authorization: Bearer <token>" -H 'Content-Type: application/json' \
  -d '{"title":"Обучение","target_amount":"120000.00","contribution_amount":"3000.00","period_months":36}' \
  localhost:8080/api/v1/goals                              # 201
curl -s -H "Authorization: Bearer <token>" localhost:8080/api/v1/portfolios   # items[0].id = <pid>, "0.00"

# виртуальный взнос: повтор с тем же Idempotency-Key → 200 и тот же id; другое тело → 409
KEY=$(uuidgen)   # PowerShell: [guid]::NewGuid()
curl -s -H "Authorization: Bearer <token>" -H "Idempotency-Key: $KEY" -H 'Content-Type: application/json' \
  -d '{"amount":"1500.00","operation_type":"CONTRIBUTION"}' \
  localhost:8080/api/v1/portfolios/<pid>/transactions -w '\n%{http_code}\n'    # 201, затем 200
curl -s -H "Authorization: Bearer <token>" localhost:8080/api/v1/portfolios/<pid>/transactions

# учебный прогноз через Rust (Go — единственная точка входа; Rust наружу не опубликован)
curl -s -H "Authorization: Bearer <token>" -H 'Content-Type: application/json' \
  -d '{"initial_amount":"1500.00","periodic_contribution":"3000.00","months":36,"annual_rate_percent":"6.0000"}' \
  localhost:8080/api/v1/projections                        # 200, 37 точек
docker compose pause calculation-rust                      # прогноз → 503 через ~2 s, взносы/цели работают
docker compose unpause calculation-rust

# обучение: два курса — «Финансовая грамотность» (5 разделов, 17 уроков) и «Инвестирование: уроки великих
# инвесторов» (4 раздела, 16 уроков); уроки открываются по очереди внутри курса, карточки без ключей ответов,
# сдача теста (оценивает сервер) с разбором, прогресс и достижения. Контент — db/content/course/*.json
curl -s -H "Authorization: Bearer <token>" localhost:8080/api/v1/learning/courses  # каталог курсов с прогрессом
curl -s -H "Authorization: Bearer <token>" localhost:8080/api/v1/learning/course   # курс по умолчанию; ?course_id=<id> — другой
M=10000000-0000-4000-8000-000000000004                     # первый урок курса
curl -s -H "Authorization: Bearer <token>" localhost:8080/api/v1/learning/modules/$M   # карточки, вопросы и варианты (id, label)
curl -s -H "Authorization: Bearer <token>" -H "Idempotency-Key: $(uuidgen)" -H 'Content-Type: application/json' \
  -d '{"answers":[{"question_id":"<qid>","option_id":"<oid>"}, …]}' \
  localhost:8080/api/v1/learning/modules/$M/attempts       # 201 {score,total,passed,new_achievements,results}; повтор → 200; закрытый урок → 409 MODULE_LOCKED
curl -s -H "Authorization: Bearer <token>" localhost:8080/api/v1/learning/progress   # {"passed_modules":1,"total_modules":17,"progress_percent":5,…}
curl -s -H "Authorization: Bearer <token>" localhost:8080/api/v1/achievements
```

Выход из аккаунта выполняется на клиенте (удаление токена); выданный токен действует до `exp` (15 минут) — см. [`docs/SECURITY.md`](docs/SECURITY.md).

### Тесты Go API

```bash
cd services/api-go
gofmt -l . && go vet ./... && go test ./...                       # unit

# integration — одноразовая БД на tmpfs (127.0.0.1:15432) и живой Rust (127.0.0.1:18081)
docker compose -p microinvest-test -f compose.test.yaml up -d --build --wait postgres calculation-rust
docker compose -p microinvest-test -f compose.test.yaml run --rm db-migrate
TEST_DATABASE_URL='postgres://test:test_only_pw@127.0.0.1:15432/microinvest_test?sslmode=disable' \
TEST_CALCULATION_URL=http://127.0.0.1:18081 \
  go test -tags=integration -count=1 ./...
docker compose -p microinvest-test -f compose.test.yaml down -v
```

Без `TEST_DATABASE_URL` integration-тесты пропускаются с сообщением «НЕ ЗАПУСКАЛОСЬ»; без `TEST_CALCULATION_URL` — только golden end-to-end с живым Rust (отказы Rust проверяются на фейковых серверах всегда). `-race` требует cgo: на Windows без gcc запускайте в контейнере `golang:1.27.4`, смонтировав корень репозитория (golden-fixture лежит в `contracts/`), — команда в `docs/TEST_REPORT.md` (P5). Если Windows Smart App Control блокирует `*.test.exe` («An Application Control policy has blocked this file»), повторите запуск или используйте тот же контейнер.

## Правила разработки

- Работа ведётся этапами P0–P10, после каждого пункта — коммит (`P<n>.<k>: ...`), см. §0.2 мастер-плана.
- Деньги в API — только десятичные строки (`"1500.00"`), никаких float.
- Секреты — только в `.env` (не коммитится).
