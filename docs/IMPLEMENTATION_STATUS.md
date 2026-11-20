# Статус реализации MicroInvest Edu

> Обновляется в конце каждого этапа (отчёт по формату §19 мастер-плана). Статусы: **PASS** / **PARTIAL** / **FAIL** / **NOT STARTED**.

## Этапы

| Этап | Название | Статус | Дата | Тег | Блокеры |
|---|---|---|---|---|---|
| P0 | Аудит и каркас репозитория | PASS | 2026-11-11 | `p0-done` | — (B-01, B-02 зафиксированы в P0, оба закрыты 2026-11-11) |
| P1 | Контракты и миграции | PASS | 2026-11-11 | `p1-done` | — (Compose-прогон `db-migrate` выполнен после закрытия B-01) |
| P2 | Rust Calculation Service | PASS | 2026-11-11 | `p2-done` | — (был PARTIAL до закрытия B-01) |
| P3 | Go skeleton + auth | PASS | 2026-11-11 | `p3-done` | — |
| P4 | Goals, portfolio, transactions | PASS | 2026-11-11 | `p4-done` | — |
| P5 | Go ↔ Rust | PASS | 2026-11-11 | `p5-done` | — |
| P6 | Learning + achievements | PASS | 2026-11-11 | `p6-done` | — |
| P7 | Flutter | PASS | 2026-11-11 | `p7-done` | — |
| P8 | E2E, безопасность | PASS | 2026-11-11 | `p8-done` | — (мобильный E2E — в P7.13, пройден) |
| P9 | CI, замеры, релиз | PASS | 2026-11-12 | `p9-done` | R-01 (CI на сервере не запускался — нет удалённого репозитория), R-02 |
| E1 | Курс финансовой грамотности (доработка) | PASS | 2026-11-12 | `e1-done` | R-02 (make lint на хосте — clippy; прогнано в контейнере) |
| E2 | Стрик обучения (доработка) | PASS | 2026-11-12 | `e2-done` | B-04 (первый прогон integration_test — сбой DNS в Docker при нехватке памяти); E2.7 не делался (опционально) |
| E3 | Зелёный современный дизайн (доработка) | PASS | 2026-11-13 | `e3-done` | B-04 (эмулятор и стенд одновременно — медленная сборка Gradle) |
| P10 | Приёмка, материалы ВКР | PASS | 2026-11-13 | `p10-done`, `v1.0-mvp` | R-01, R-02 (обойдены контейнерными целями); E2 vs §21 п.4 — на согласование |
| E4 | Отказ от серии дней (доработка) | PASS | 2026-11-16 | `e4-done` | R-02 (Go на хосте заблокирован полностью — все Go-проверки в контейнерах) |
| E5 | Курс инвестирования (доработка) | PASS | 2026-11-16 | `e5-done` | R-02 (Go-проверки в контейнерах) |
| E6 | Circuit breaker Go→Rust (доработка) | PASS | 2026-11-16 | `e6-done` | R-02 (Go-проверки в контейнерах) |
| E7 | Повторная приёмка v1.1 | NOT STARTED | — | — | — |
| E8 | «Куда вложить», подбор бумаг Мосбиржи, практический курс, яркая тема, лёгкий режим (доработка) | PASS | 2026-11-19 | `e8-done` | интеграционный сценарий на эмуляторе НЕ ЗАПУСКАЛСЯ (ПК не тянет эмулятор, остановлен по просьбе владельца); Docker не запущен — проверки на локальном стенде |
| E9 | Go-часть на микросервисах (шлюз + 4 сервиса) и усиление безопасности (доработка) | PASS | 2026-11-20 | `e9-done` | нагрузочный тест — только короткий прогон; локальные стенды без Docker после E9 НЕ ЗАПУСКАЛИСЬ |

**Текущий этап:** E7. P0–P10, E1–E3 закрыты (v1.0-mvp, 2026-11-13). Решения владельца от 2026-11-16: серию дней (E2) не делать — удалить (E4); удалённый репозиторий (R-01) — позже, сам; диаграммы строит сам; доработать остальное (E6, E7) и добавить курс инвестирования (E5). Решения владельца от 2026-11-19: сделать приложение инструментом инвестиций — подсказка «куда вложить» с подбором бумаг Мосбиржи, практический курс, яркая тема (E8, PASS); тикеры в подборе разрешены, в тексте курсов — нет; лёгкий режим без эмулятора. Решение владельца от 2026-11-20: разбить Go-часть на микросервисы и усилить безопасность (E9, PASS).

## Окружение

Аудит выполнен 2026-11-11.

### Машина

| Параметр | Значение |
|---|---|
| ОС | Windows 11 Домашняя для одного языка, 10.0.26200, x64 |
| CPU | Intel Core i7-8750H @ 2.20 GHz, 6 ядер / 12 потоков |
| RAM | 7.8 ГБ |
| Свободно на C: | ~72 ГБ (до установки инструментов) |
| Виртуализация | гипервизор присутствует (`HypervisorPresent=True`) → VT-x включён |
| Рабочий каталог | `C:\Users\maxim\Desktop\microinvestments` (ASCII, вне OneDrive; перенесён 2026-11-11 из `C:\Users\maxim\OneDrive\Рабочий стол\microinvestments` — см. B-02) |

### Инструменты

| Инструмент | Требуется | Фактически | Статус | Как установлен |
|---|---|---|---|---|
| Git | любая актуальная | 2.56.0.windows.4 | OK | `winget install Git.Git` |
| Go | ≥ 1.22 | go1.27.4 windows/amd64 (обновлён 2026-11-12, P9) | OK | `winget install GoLang.Go` / `winget upgrade GoLang.Go` |
| Rust (rustup) | stable | rustup 1.29.3; rustc/cargo 1.99.1, `stable-x86_64-pc-windows-msvc` | OK | `winget install Rustlang.Rustup` |
| VS Build Tools (C++ для линковки Rust MSVC) | VC Tools x64 | 17.14.44 | OK | `winget install Microsoft.VisualStudio.2022.BuildTools` (workload VCTools) |
| Docker Desktop | Compose v2 | Docker 29.9.3 (демон работает), Compose v5.7.0 | OK | `winget install Docker.DockerDesktop` |
| WSL2 | для Docker Desktop | активирован после перезагрузки | OK | `wsl --install --no-distribution` |
| Flutter / Dart | stable | Flutter 3.47.9 (stable, rev c197ca5199), Dart 3.13.7 | OK | `git clone -b stable --depth 1` в `C:\dev\flutter`, `C:\dev\flutter\bin` в PATH пользователя |
| Android Studio | любая актуальная | AI-262.10968.63 (build 2622.16730706) | OK | `winget install Google.AndroidStudio` |
| Android SDK | API 34+ | cmdline-tools 23.0, platform-tools 37.0.1, emulator 37.2.13, platforms/android-37.0, build-tools 37.0.0, system-image android-35 google_apis x86_64; `ANDROID_HOME=%LOCALAPPDATA%\Android\Sdk` | OK | cmdline-tools из `dl.google.com` (SHA-1 сверен) + `sdkmanager --install` |
| Android NDK / CMake | для сборки APK (плагины Flutter) | NDK 28.2.13676358, CMake 3.22.1 | OK | NDK: `sdkmanager --package_file=<файл с ndk;28.2.13676358>` (sdkmanager.bat разбивает `;` в аргументе); CMake поставлен Gradle автоматически при первой сборке (P7) |
| Эмулятор | AVD | `microinvest_api35` (pixel_6, API 35, x86_64) | OK | `avdmanager create avd` |
| Java | для Gradle | OpenJDK 25.0.4 (JBR Android Studio), `JAVA_HOME` = `…\Android Studio\jbr` | OK | вместе с Android Studio |
| `flutter doctor` | без ошибок для Android | Flutter ✓, Android toolchain ✓ (SDK 37.0.0), Visual Studio ✓; Chrome ✗ (web не требуется) | OK | — |
| PostgreSQL (локальный, без Docker) | для проверки миграций до B-01 | 16.15 portable (EDB binaries) в `C:\dev\pgsql`, кластер `C:\dev\pgdata-test` на `127.0.0.1:5433`, trust только для localhost | OK | zip `postgresql-16.15-1-windows-x64-binaries.zip` |
| Node.js | для `npx @redocly/cli` | v26.13.0 portable в `C:\dev\node` (не в `PATH`: запуск `PATH="/c/dev/node:$PATH" npx …`) | OK | zip-архив Node.js |
| GNU Make | любая | 4.4.1 | OK | `winget install ezwinports.make` |
| jq | любая | 1.8.2 | OK | `winget install jqlang.jq` |
| bash | для `scripts/*.sh` | GNU bash 5.3.15 (Git Bash, `C:\Program Files\Git\bin\bash.exe`) | OK | вместе с Git |
| psql | не обязателен | не установлен | — | использовать `docker compose exec postgres psql` |

Примечание: `bash` из `PATH` (`WindowsApps\bash.exe`) — это WSL-лаунчер, а не Git Bash. Для скриптов использовать явный путь к Git Bash либо WSL после B-01.

Проверка тулчейнов: `cargo new` + `cargo run` → exit 0 («Hello, world!»); `go run main.go` → «go ok».

### Настройки Git репозитория

- Локально: `user.name=maxim`, `user.email=maximk111004@gmail.com`, `core.autocrlf=false`, `core.quotepath=false`.
- `.gitattributes`: `* text=auto eol=lf` (критично для `.sh` в контейнерах).

## Блокеры и риски

| ID | Описание | Влияет на | Что сделать | Статус |
|---|---|---|---|---|
| B-01 | Docker Desktop установлен, но WSL2 активируется только после перезагрузки Windows; демон Docker недоступен | P1 (проверка миграций), P2–P9 (Compose) | Перезагрузить ПК → запустить Docker Desktop → `docker info` и `docker run --rm hello-world` | CLOSED (2026-11-11: `docker info` → 29.9.3, `docker run --rm hello-world` → «Hello from Docker!») |
| B-02 | Рабочий каталог в OneDrive и с кириллицей/пробелом в пути (`Рабочий стол`) | P7 (Flutter/Gradle на Windows не работают с не-ASCII путями), производительность сборок (синхронизация `target/`, `build/`) | Перенести репозиторий целиком (вместе с `.git`) в ASCII-путь вне OneDrive до начала P7 — решение за владельцем | CLOSED (2026-11-11: по решению владельца перенесён в `C:\Users\maxim\Desktop\microinvestments` через `robocopy /E` — 4340 файлов, 0 ошибок; `git status` чист, `git fsck` без ошибок; рабочий стол Windows по-прежнему перенаправлен в OneDrive, поэтому папка не видна на рабочем столе) |
| B-03 | Android SDK/эмулятор не установлены | P7 | Установлены без GUI через `sdkmanager`, лицензии приняты, AVD создан | CLOSED |
| B-04 | 7.8 ГБ RAM: Docker (Postgres+Go+Rust) + Android-эмулятор + Gradle одновременно будут на пределе | P7–P9 (замеры производительности) | Создан `%USERPROFILE%\.wslconfig` (`memory=4GB`, `swap=4GB`); эмулятор запускать с 2 ГБ RAM; нагрузочные тесты — без эмулятора; указать в отчёте | MITIGATED |
| R-01 | Репозиторий только локальный, удалённого нет (`git remote -v` пусто, проверено 2026-11-11) → CI (P9) на сервере не запустится | P9 | Решение владельца о публикации; иначе `scripts/ci-local.sh` | RISK |
| R-02 | Windows Smart App Control время от времени блокирует только что собранные `*.test.exe` («An Application Control policy has blocked this file»); от прогона к прогону блокируются разные пакеты. Кроме того, `-race` на Windows без gcc не работает | P3–P9 (локальные `go test`) | Полные прогоны Go-тестов — в контейнере `golang:1.27.4` в сети `microinvest-test_default` (команда в `docs/TEST_REPORT.md` → P5/P6, описание в README); локально — повторный запуск | MITIGATED |
| B-05 | На диске C: свободно 3,2 ГБ (238 ГБ, занято 99 %). Эмулятор отказывается стартовать: «FATAL | Not enough space to create userdata partition. Available: 3181.28 MB …, need 12288.00 MB» (AVD `microinvest_api35`, раздел данных 10G) | P7.13 (интеграционный тест на эмуляторе, скриншоты), DoD P7 «сценарий на эмуляторе» | Освободить на C: ≥ 13 ГБ (или ≥ 5 ГБ и запускать с `-partition-size 2048`) — что удалять, решает владелец; затем: `emulator -avd microinvest_api35 -no-snapshot -no-audio -no-boot-anim -gpu swiftshader_indirect` → `cd mobile && flutter drive --driver=test_driver/integration_test.dart --target=integration_test/app_flow_test.dart -d emulator-5554 --dart-define=API_BASE_URL=http://10.0.2.2:8080`. Запуск на Windows desktop не годится: нет `windows/` и R-02 (Smart App Control) | CLOSED (2026-11-11: освобождено место — удалены `mobile/build`, `target/` Rust, кэш Go, Docker build cache; эмулятор сам выбирает раздел данных 6 ГБ; при 7,8 ГБ RAM — Gradle `-Xmx2g`, эмулятор `-memory 1536 -no-window`. `flutter drive` зависал на ожидании расширения драйвера → прогон `flutter test integration_test/app_flow_test.dart -d emulator-5554 --dart-define=API_BASE_URL=http://10.0.2.2:8080`, скриншоты — `scripts/extract-screenshots.sh`; результат — All tests passed, 13 скриншотов) |

## Отчёты этапов

### Этап P0 — Аудит исходного состояния и каркас репозитория
**Статус:** PASS
**Реализовано:** `.gitattributes`, `.gitignore`, `.editorconfig`, `.env.example`, `README.md`, `AGENTS.md`, `docs/IMPLEMENTATION_STATUS.md`, `docs/ARCHITECTURE.md`, `docs/adr/001-service-boundary.md`. Установлены инструменты (см. «Окружение»).
**Архитектурные изменения:** ADR-001 (граница Go/Rust — два процесса по HTTP/JSON).
**Команды проверки:**
- `go version` → exit 0, go1.27.3
- `cargo new` + `cargo run` (scratchpad) → exit 0, «Hello, world!» (линковка MSVC работает)
- `go run main.go` (scratchpad) → exit 0, «go ok»
- `flutter doctor` → Android toolchain ✓, Flutter ✓, Visual Studio ✓; Chrome ✗ (не требуется)
- `docker --version` → 29.9.3; `docker info` → демон недоступен (B-01, нужна перезагрузка)
- `git add --renormalize .` после `.gitattributes` → изменений нет; `git check-ignore .env` → игнорируется
**Демонстрация:** `git log --oneline` — коммиты P0.1–P0.3; `type docs\adr\001-service-boundary.md`.
**Коммиты:** `501b291` P0.1 служебные файлы; `352afb4` P0.2 README/AGENTS/аудит; `1c3b4e2` P0.3 ADR-001; `080afce` P0: отчёт этапа; тег `p0-done`.
**Остаточные дефекты/риски:** B-01 (Docker после перезагрузки) — блокирует Compose-проверки P1+; B-02 (путь с кириллицей/OneDrive) — блокирует P7, решение за владельцем; R-01 (нет удалённого репозитория для CI).
**Дополнение (2026-11-11):** B-01 закрыт до P3 (Docker работает), B-02 закрыт в P4 (репозиторий перенесён в `C:\Users\maxim\Desktop\microinvestments`). Открытым остаётся только R-01.
**Следующий этап:** P1

### Этап P1 — Контракты и миграции
**Статус:** PASS (Compose-прогон job'а миграций — после B-01)
**Реализовано:** `contracts/openapi.yaml` (17 операций), `contracts/calculation-openapi.yaml`, `contracts/examples/` (19), `contracts/fixtures/{projection_golden,learning_answer_key}.json`, `db/migrations/000001_init.{up,down}.sql` (13 таблиц), `db/seeds/001_learning.sql`, `db/scripts/{assert_seed,assert_constraints}.sql`, `db/scripts/migrate.sh`, `db/Dockerfile`, `compose.yaml` (postgres + db-migrate), `scripts/local-pg.ps1`, `redocly.yaml`.
**Архитектурные изменения:** реализационные решения внесены в `docs/ARCHITECTURE.md` §4 (без изменения границ).
**Команды проверки:** см. `docs/TEST_REPORT.md` → P1: up/down/up → 0; seed ×2 → 0; assert_seed → 0; assert_constraints 22/22 → 0; мутационный тест → 3 (ожидаемо); redocly lint → 0.
**Демонстрация:** `powershell -File scripts/local-pg.ps1 reset-db` → `assert_seed: OK`, `assert_constraints: OK`.
**Коммиты:** `afdedd4` P1.1 миграция; `c8adbc4` P1.2 seed и job; `4e7b175` P1.3 OpenAPI; `988451e` P1.4 контракт Rust и fixtures; `ecae54c` P1.5 решения в ARCHITECTURE; `6d8b8bb` P1: отчёт этапа; тег `p1-done`.
**Остаточные дефекты/риски:** `docker compose run db-migrate` не запускался (B-01); соответствие примеров схемам будет проверено контрактным тестом Go (P3); теги образов `migrate/migrate:v4.18.3`, `postgres:16.15-alpine` проверятся при первом `docker compose build`.
**Дополнение (2026-11-11, после закрытия B-01):** `docker compose run --rm db-migrate` ×2 → 0, `assert_seed: OK`; теги базовых образов проверены сборкой.
**Следующий этап:** P2

### Этап P2 — Rust Calculation Service
**Статус:** PASS (Docker-часть выполнена после закрытия B-01)
**Реализовано:** `services/calculation-rust/`: `src/{error,validation,model,forecast,api,lib,main}.rs`, `tests/{golden,properties,http_api}.rs`, `Dockerfile`, `rust-toolchain.toml`; сервис `calculation-rust` в `compose.yaml` (без `ports`, без `env_file`).
**Архитектурные изменения:** нет.
**Команды проверки:**
- `cargo fmt --check` → 0
- `cargo clippy --all-targets -- -D warnings` → 0
- `cargo test --all` → 0; 35 тестов: 17 unit, 4 golden (11 valid + out_of_range + 22 invalid + матрица 180 граничных комбинаций), 3 property (по 200 случаев), 11 HTTP
- `cargo build --release` → 0; живой запуск на 127.0.0.1:18081: `POST /internal/v1/calculate` (golden 3) → 200, `estimated_final_value` "201.00", 2 точки; `initial_amount: 12.5` → 422; `--healthcheck` → 0 при работающем сервере, 1 после остановки; JSON-логи без тела запроса
- `docker compose build db-migrate calculation-rust` → 0; контейнер `healthy`; `POST /internal/v1/calculate` из сети Compose → 200; порт не опубликован; `User=nonroot`, read-only rootfs, в env нет секретов; `docker compose stop` (SIGTERM) → exit 0, «stopped gracefully»; `docker compose run --rm db-migrate` ×2 → 0 (см. TEST_REPORT)
**Демонстрация:** `cd services/calculation-rust && cargo test --all`.
**Коммиты:** `dc1efe1` P2.1 каркас; `04f4aeb` P2.2 DTO/валидация; `027a98b` P2.3 прогноз + golden; `b4f0746` P2.4 HTTP API; `61ac6b6` P2.5 Docker/compose; `f3df843` P2: отчёт этапа (PARTIAL: Docker-проверки после B-01); `a1c39bf` P2: Docker-проверки после закрытия B-01, этап PASS; тег `p2-done` (аннотированный, указывает на `a1c39bf`).
**Остаточные дефекты/риски:** нет.
**Следующий этап:** P3

### Этап P3 — Go skeleton + аутентификация
**Статус:** PASS
**Реализовано:** `services/api-go/`: `cmd/api/{main,app}.go` (таймауты сервера, graceful shutdown, подкоманда `healthcheck`, ожидание БД до 30 с); `internal/config` (fail fast, секреты не выводятся); `internal/httpx` (strict JSON 64 KiB/413, единый формат ошибок §4.3, RequestID/Recover/Logging/SecurityHeaders, шаблон маршрута и `user_id` в логе); `internal/apperr`; `internal/repository` (пул, `WithTx`, классификация SQLSTATE, `Users.CreateWithPortfolio` в одной транзакции); `internal/health` (`/healthz`, `/readyz`); `internal/auth` (Argon2id PHC + dummy-хэш, JWT HS256 с `WithValidMethods`, `RequireAuth`, in-memory лимитер с TTL-очисткой, сервис и обработчики register/login); `internal/users` (`GET /api/v1/me`); `internal/server` (роутер, сборка зависимостей); `internal/testutil`; `Dockerfile` (distroless static nonroot); сервис `api-go` в `compose.yaml`; `compose.test.yaml` (одноразовая БД на tmpfs, минимальная версия — расширяется в P8); `docs/SECURITY.md`; раздел README про запуск и тесты.
**Архитектурные изменения:** нет. Отступление от структуры инструкции: пакет HTTP-слоя назван `httpx` (не `http`, чтобы не затенять stdlib), роутер — в `internal/server`.
**Команды проверки:** см. `docs/TEST_REPORT.md` → P3: `gofmt -l` пусто; `go vet` → 0; `go test ./...` → 0 (26); `go test -tags=integration ./...` → 0 (35, 0 SKIP); `-race` в контейнере `golang:1.27.3` → 0; `docker compose up --build -d --wait` → 0; curl register/dup/login/me → 201/409/200/200; 6-я неверная попытка входа → 429; логи без пароля и токена; readyz при остановленном postgres → 503; старт без `JWT_SECRET` → exit 1; SIGTERM → exit 0.
**Демонстрация:** `docker compose up --build -d --wait`, затем curl-сценарий из README («Что уже работает»).
**Коммиты:** `5b1beed` P3.1 каркас и конфиг; `49c1fcf` P3.2 HTTP-слой; `3439fcd` P3.3 PostgreSQL и health; `d9753e1` P3.4 Argon2id; `1f18a30` P3.5 JWT и middleware; `822cda5` P3.6 register/login/me и rate limit; `acddb31` fix(P3) раздельные счётчики лимитера; `e7698a0` P3.7 Docker и compose; `4a9a164` P3: отчёт этапа; тег `p3-done`.
**Остаточные дефекты/риски:** `-race` на Windows не работает без gcc (используется контейнер); полный контрактный тест примеров по JSON-схемам — P8; ограничения logout/XFF/in-memory лимитера описаны в `docs/SECURITY.md`; B-02 (путь в OneDrive с кириллицей) по-прежнему открыт — блокирует P7 (закрыт позже, в P4).
**Следующий этап:** P4

### Этап P4 — Цели, портфель, виртуальные взносы
**Статус:** PASS
**Реализовано:** `services/api-go/internal/money` (`Kopecks` int64, `Parse`/`ParseTotal`/`String`/`Add`, лимиты §4.2); `internal/httpx/{pagination,optional}.go` + `IdempotencyKey` (`limit` 1..100, `offset` 0..1 000 000, `{items,limit,offset,has_more}`; PATCH отличает отсутствие поля от `null`); `internal/goals` (`POST/GET /api/v1/goals`, `GET/PATCH /api/v1/goals/{id}`); `internal/portfolios` (`GET /api/v1/portfolios`, `GET /api/v1/portfolios/{id}` с `SUM`/`COUNT` и `disclaimer`); `internal/transactions` (`GET/POST /api/v1/portfolios/{id}/transactions`, `hash.go`, идемпотентная транзакция `INSERT … ON CONFLICT DO NOTHING`); `testutil.DoWithHeaders`/`ErrorCode`; `contracts/openapi.yaml` — `offset.maximum`; README — сценарий P4.
**Архитектурные изменения:** нет (границы прежние, Rust не вызывается). Решения 201/200, «текущий баланс», алгоритм идемпотентности и порядок проверок описаны в `docs/ARCHITECTURE.md` §4; отступления (`httpx`, портфели без сервисного слоя) — §5.
**Команды проверки:** см. `docs/TEST_REPORT.md` → P4: `gofmt -l` пусто; `go vet` (+integration) → 0; `go test ./...` → 0 (39); `go test -tags=integration ./...` → 0 (69, 0 SKIP); конкурентные тесты ×30 → 0; `-race` в `golang:1.27.3` → 0; `grep float64` / `grep calculation` → пусто; redocly lint → 0; Compose + curl: 201 → 200 (тот же `id`) → 409 → 404, в БД 1 строка.
**Демонстрация:** `docker compose up --build -d --wait`, затем curl-сценарий README «Что уже работает (после P4)»: повтор взноса с тем же `Idempotency-Key` → 200 и тот же `id`, другое тело → 409.
**Коммиты:** `dcc2da0` P4.1 Kopecks; `376058c` P4.2 цели; `05f33d9` P4.3 портфели; `cfae918` P4.4 история; `0fe6599` P4.5 идемпотентный взнос; `d5e5491` P4.6 изоляция и конкурентность; `fe941aa` P4: отчёт этапа; тег `p4-done`.
**Остаточные дефекты/риски:** время в ответах — с точностью до секунды (порядок списков задаёт БД, это не влияет на корректность); агрегат `total_contributed` может превысить 12 целых цифр формата `MoneyOut` лишь после ~10⁶ максимальных взносов — допускается `ParseTotal`, контракт не расширялся (низкая); полный контрактный тест ответов по JSON-схемам — P8.
**Следующий этап:** P5

### Этап P5 — Интеграция Go ↔ Rust
**Статус:** PASS
**Реализовано:** `services/api-go/internal/calculation/{client,errors,rate,verify}.go` (собственный `http.Transport`, бюджет 2 s, dial 500 ms, ≤ 512 KiB, без повторов, `X-Request-ID`, `Healthy` 300 ms; `ErrUnavailable`/`ErrBadGateway`/`*ValidationError`; строгая проверка контракта ответа с независимой сверкой сумм); `internal/projections/{service,handler}.go` — `POST /api/v1/projections` (валидация до Rust, владение `goal_id`, disclaimer); `/readyz` — `components.calculation`; `compose.yaml` — `CALCULATION_URL`, `depends_on: calculation-rust: service_started`; `compose.test.yaml` — живой Rust на `127.0.0.1:18081`; `testutil.CalculationURL`; `money.ParseOut`; README — запуск integration с Rust.
**Архитектурные изменения:** нет (граница ADR-001 прежняя). Решения о нормализации, проверке ответа, маппинге 422/502/503 и readiness — в `docs/ARCHITECTURE.md` §4.
**Команды проверки:** см. `docs/TEST_REPORT.md` → P5: `gofmt -l` пусто; `go vet` (+integration) → 0; `go test ./...` → 0 (60); integration + `-race` в `golang:1.27.3` → 0 (97, 0 SKIP; golden end-to-end 11/11 + OUT_OF_RANGE + 22 invalid); Compose: прогноз 200 за 5–32 ms; `stop` → 503 за ~0.52 s; `pause` → 503 за ~2.01 s; goals/transactions/readyz работают; env Rust без секретов, порт не опубликован.
**Демонстрация:** `docker compose up --build -d --wait`; `POST /api/v1/projections` с `{"initial_amount":"1500.00","periodic_contribution":"3000.00","months":36,"annual_rate_percent":"6.0000"}` → 200, 37 точек, `estimated_final_value` "119803.34"; `docker compose pause calculation-rust` → тот же запрос 503 через ~2 s, `POST …/transactions` → 201; `docker compose unpause calculation-rust`.
**Коммиты:** `9de8ef9` P5.1 клиент; `bbffc31` P5.2 проверка контракта; `5cf2606` P5.3 маршрут; `8d916ac` P5.4 compose; `59d686c` P5.5 golden и отказ; `7b69342` P5: отчёт этапа; тег `p5-done`.
**Остаточные дефекты/риски:** на Windows Smart App Control эпизодически блокирует `*.test.exe` (окружение; обход — повтор или контейнер `golang:1.27.3`, описано в README); `goal_id: null` трактуется как отсутствие поля (низкая); замеры времени — единичные curl, нагрузочные p50/p95 — P9.
**Следующий этап:** P6

### Этап P6 — Обучение, тесты и достижения
**Статус:** PASS
**Реализовано:** `services/api-go/internal/learning/{dto,repository,grading,attempts,service,handler}.go` — `GET /learning/modules` (опубликованные, `display_order`, статус `not_started`/`passed`, пагинация), `GET /learning/modules/{id}` (текст, вопросы, варианты только `id`/`label`; неопубликованный → 404), `POST /learning/modules/{id}/attempts` (серверная оценка, `passed = score*100 >= total*PASS_PERCENT`, идемпотентность 201/200/409), `GET /learning/progress`; `internal/achievements/{service,handler}.go` — выдача `FIRST_LESSON_PASSED`/`THREE_LESSONS_PASSED` в транзакции попытки с `source_attempt_id`, `GET /achievements`; `testutil.AssertNoForbiddenKeys`.
**Архитектурные изменения:** нет. Транзакция попытки (`SELECT users … FOR UPDATE` → `INSERT … ON CONFLICT DO NOTHING` → ответы → достижения) и использование `source_attempt_id` описаны в `docs/ARCHITECTURE.md` §4.
**Команды проверки:** см. `docs/TEST_REPORT.md` → P6: `gofmt -l` пусто; `go vet` (+integration) → 0; `go test ./...` → 0; integration + `-race` в `golang:1.27.3` → 0 (111 PASS, 0 FAIL, 0 SKIP); негативная проверка — без `FOR UPDATE` параллельный тест падает; Compose: `grep -ic correct` по ответу модуля → 0, попытка 201 → повтор 200, прогресс 33 %, `FIRST_LESSON_PASSED` открыт.
**Демонстрация:** зарегистрироваться; `GET /api/v1/learning/modules/10000000-0000-4000-8000-000000000001` (нет признаков правильности); `POST …/attempts` с `Idempotency-Key` и ответами из `contracts/fixtures/learning_answer_key.json` → 201 + `new_achievements:[FIRST_LESSON_PASSED]`, повтор → 200 с тем же списком; `GET /learning/progress` → 33; `GET /achievements`.
**Коммиты:** `651c242` P6.1 чтение; `5a31945` P6.2 оценка; `b65e2c9` P6.3 попытки; `6f36290` P6.4 достижения и прогресс; `7676c1f` P6.5 integration; `6695339` P6: отчёт этапа; тег `p6-done`.
**Остаточные дефекты/риски:** ответ с недопустимым вариантом при уже использованном ключе даёт 422, а не 409 (валидация до проверки ключа — сознательно, ключ ответов не раскрывается; низкая); статус `failed` модулю не присваивается (контракт: `not_started`/`passed`); Smart App Control на Windows — как в P5.
**Следующий этап:** P7

### Этап P7 — Flutter-клиент
**Статус:** PASS
**Реализовано:** `mobile/` — Flutter 3.47.9 (Riverpod, Dio, go_router, flutter_secure_storage): `AppConfig` (`API_BASE_URL` через `--dart-define`, release отвергает `http://`), сетевой клиент с разбором ошибок API, токен только в `flutter_secure_storage`, роутер с защитой маршрутов; `Money` на строках/копейках (без `double`); онбординг с дисклеймером, регистрация, вход; главная, цели; портфель и история (страницы по 20, офлайн-плашка); виртуальный взнос — автомат Idle → Confirming → Pending → Succeeded/Uncertain/Failed, повтор с тем же `Idempotency-Key`; прогноз (форма, результат, график, дисклеймер, 503 → понятное сообщение); уроки, тест (ключ попытки сохраняется при обрыве/5xx), результат; достижения, профиль с выходом; RU-локализация и адаптивность (320×568, альбомная, шрифт 200 %); интеграционный тест полного сценария и сборка скриншотов (`scripts/extract-screenshots.sh`).
**Архитектурные изменения:** нет. Клиент обращается только к Go API.
**Команды проверки:** см. `docs/TEST_REPORT.md` → P7: `flutter analyze` → No issues; `dart format --set-exit-if-changed` → 0 (67 файлов); `flutter test` → 109 PASS; интеграционный тест на эмуляторе API 35 против `docker compose` (порт 8080) → All tests passed (01:21), 13 скриншотов; `grep SharedPreferences lib/` — только комментарий; `localhost`/`10.0.2.2`/токенов в `lib/` нет (кроме doc-комментария `app_config.dart`); тест «release отказывается от http» — PASS.
**Демонстрация:** `docker compose up -d` → эмулятор → `cd mobile && flutter test integration_test/app_flow_test.dart -d emulator-5554 --dart-define=API_BASE_URL=http://10.0.2.2:8080 > ../itest.log` → `bash scripts/extract-screenshots.sh itest.log`; либо `flutter run` с тем же `--dart-define` и ручное прохождение: регистрация → цель → взнос 1 500,00 → прогноз → 3 урока → 2 достижения.
**Коммиты:** `c2aa1ee` P7.1; `485a772` P7.2; `3e8b267` P7.3; `d5430c9` P7.4; `8d53169` P7.5; `fd0603f` P7.6; `f880221` P7.7; `53b9d65` P7.8; `8be4a3c` P7.9; `5c01ada` P7.10; `20bd312` P7.11; `d62354f` P7.12; `d389f22`, `12d6937`, `91856ef` P7.13; P7: отчёт этапа; тег `p7-done`.
**Остаточные дефекты/риски:** `flutter drive` на этой машине зависает на ожидании расширения драйвера (эмулятор без GPU, 7,8 ГБ RAM) — используется `flutter test` + скриншоты из лога; найденный дефект (переполнение выпадающего списка целей на узком экране) исправлен в P7.12; release-APK и подпись — P9; Windows desktop-сборка не поддерживается (нет `windows/`, R-02).
**Следующий этап:** P9

### Этап P8 — E2E, безопасность, fault injection
**Статус:** PASS (backend; мобильный E2E — в P7.13, пройден 2026-11-11)
**Реализовано:** `compose.test.yaml` — `api-go` на `127.0.0.1:18080` (APP_ENV=test, тестовый секрет, лимит 5/мин); `Makefile` — `lint`, `test`, `test-stand`, `test-integration`, `test-e2e`, `smoke`, `acceptance`, `verify-no-secrets`, `reset-test-db` (Go-тесты в контейнере из-за R-02); `scripts/{lib,smoke,acceptance,reset-test-db,verify-no-secrets}.sh`; `tests/e2e` — отдельный Go-модуль (stdlib, tag `e2e`), 18 тестов по сценариям №1–18 (№15 — ссылкой на тесты P5), каждый ответ проверяется на `password_hash`/`is_correct`/`$argon2id$`; `docs/SECURITY.md` — модель угроз (STRIDE), чек-лист §12 (16 пунктов) и негативные проверки со ссылками на тесты.
**Архитектурные изменения:** нет. Тестовый стенд использует те же образы, что `compose.yaml`; e2e управляет контейнерами только проекта `microinvest-test`.
**Команды проверки:** см. `docs/TEST_REPORT.md` → P8 (прогон с чистого стенда): `make reset-test-db` → 0; `make test-e2e` → 0 (18 PASS); `make smoke` → 0 (2 s); `make acceptance` → 0 (12 s, шаги 3–14); `make test-integration` → 0 (13 пакетов, `-race`); `make verify-no-secrets` → 0 (негативная проверка → 1); `make lint` → 0; `make test` → 0 после повтора (R-02 и устаревший артефакт `thiserror`; Go 10 пакетов, Rust 35, Flutter 109).
**Демонстрация:** `make test-stand && make acceptance` — сценарий §15 шаги 3–14 с остановкой Rust (503 за ~0.6 s, взносы работают) и перезапуском Go; `make test-e2e` — 18 сценариев атак и отказов.
**Коммиты:** `bc2d0e4` P8.1 стенд и Makefile; `c10f3bd` P8.2 smoke; `888744d` P8.3 auth/JWT/IDOR; `17564ef` P8.4 идемпотентность; `e2d8f3b` P8.5 отказ Rust; `d4d6638` P8.6 лимиты/утечки/логи/секреты; `1576678` P8.7 приёмка; `f21f13e`, `ade2786` P8.8 SECURITY.md; P8: отчёт этапа; тег `p8-done`.
**Остаточные дефекты/риски:** дефектов в Go API и Rust не найдено; найденные дефекты скриптов (кириллица в curl на Windows, ложный PASS черновика verify-no-secrets) исправлены до/в коммитах этапа; окно «ответ потерян после COMMIT» на быстром стенде e2e не достигается — покрыто P4 `TestLostResponseRetry`; e2e запускаются на хосте и могут быть заблокированы Smart App Control (R-02, повтор); release-APK — в P9; мобильный E2E — B-05.
**Следующий этап:** P9

### Этап P9 — CI/CD, измерения производительности, релизная сборка
**Статус:** PASS (CI на сервере не запускался — R-01; все job'ы прогнаны локально по частям, см. ниже)
**Реализовано:** закрепление версий (Go 1.27.4 в `go.mod` всех модулей, `rust-toolchain.toml` 1.99.1 + `Cargo.lock`, Flutter 3.47.9 в `pubspec.yaml`, образы по точным тегам, distroless по digest); `compose.yaml` production-like (наружу только `8080`, Rust и PostgreSQL без `ports`, read-only, `no-new-privileges`) + `compose.dev.yaml`; цели `make up/up-dev/down/ps/logs/destroy-volumes CONFIRM=yes`; `.github/workflows/ci.yml` — 9 job'ов (§4 инструкции); `tests/contract` — проверка `contracts/examples` по схемам; `scripts/ci-local.sh`; `scripts/load_test.sh`, `scripts/load/scenarios.js`, `scripts/load_summary.sh`; `docs/performance/` (README + raw); `docs/RUNBOOK.md`; проверка release-APK.
**Архитектурные изменения:** нет.
**Команды проверки:** см. `docs/TEST_REPORT.md` → P9. Кратко: `make load-test` → 0 (A/B/C × 3 + D, 100 % успешных check, p95 A ≤ 7,2 мс, B ≤ 5,7 мс, C ≤ 11,1 мс; D — 503 у прогнозов, цели 200); release-APK (`https://`) → 0, `usesCleartextTraffic="false"`; debug-APK через `adb install` → вход и загрузка главной против `make up`; `verify-no-secrets` → OK; `make ci-local` (2026-11-12) — contract-lint, go-lint-test, go-integration PASS, затем процесс остановлен из-за нехватки RAM; оставшиеся job'ы прогнаны отдельно: Rust в контейнере `rust:1.99.1` (fmt/clippy/35 тестов) → 0, Flutter format/analyze/109 тестов → 0, `make smoke` → 0, `make acceptance` → 0; security и android-build — PASS при коммите P9.5.
**Демонстрация:** `make up && curl -s localhost:8080/readyz`; `docs/performance/README.md`; `docs/screenshots/p9_debug_apk_dashboard.png`.
**Коммиты:** `3be8d97` P9.1 версии; `52806be` P9.2 compose; `5d0ec36` P9.3 CI линтеры/тесты; `ee98dd9` P9.4 CI образы/интеграция; `ec63e8d` fix(P9) Go 1.27.4 (GO-2026-6859); `2f635aa` P9.5 CI аудит/APK; `ee28ad0` P9.6 скрипт нагрузки; `07c5fb8` P9.7 результаты замеров; `f9a56be` P9.8 release-APK и RUNBOOK; P9: отчёт этапа; тег `p9-done`.
**Остаточные дефекты/риски:** R-01 — CI на GitHub не запускался, badge не добавлен; R-02 — на финальном прогоне Smart App Control стабильно блокировал Go-тулчейн на хосте (`asm.exe`/`link.exe`, «Application Control policy has blocked this file»), поэтому `make test-e2e` 2026-11-12 **НЕ ЗАПУСКАЛСЯ** (последний зелёный прогон — P8, 18 PASS; Go-код API с тех пор не менялся, кроме версии Go); при отказе Rust прогноз отвечает 503 через ~500 мс (DialTimeout) — пропускная способность прогнозов в отказе 20 RPS, предложен circuit breaker (не реализован); первый вход после простоя на 8 ГБ RAM с эмулятором — до 10 с (swap, B-04), описано в RUNBOOK; Docker Desktop однажды завис во время нагрузочного теста — перезапущен, прогон повторён целиком.
**Следующий этап:** E1

### Этап E1 — Курс финансовой грамотности (доработка)
**Статус:** PASS
**Реализовано:** миграция `000002_learning_course` (разделы `learning_units`, карточки `lesson_cards`, у модулей `unit_id`/`summary`/`estimated_minutes`, у вопросов `explanation`). Контент — `db/content/course/*.json`: 5 разделов, 17 уроков, 85 карточек, 85 вопросов с пояснениями, 9 достижений. Генератор `services/api-go/cmd/coursegen` проверяет контент (в том числе запрещённые бренды и призывы купить) и генерирует seed, `contracts/fixtures/learning_answer_key.json` и Dart-fixture; тест следит, чтобы сгенерированные файлы были актуальны. API:
- `GET /api/v1/learning/course`;
- карточки в уроке;
- последовательная блокировка уроков (`locked`; 409 `MODULE_LOCKED` до оценки, идемпотентный повтор при этом проходит);
- `results` — разбор с правильным вариантом и пояснением, только в ответе на попытку;
- прогресс по разделам;
- достижения `HALF_COURSE`, `COURSE_COMPLETED`, `UNIT_COMPLETED_<SLUG>` (выдаются в транзакции попытки).

Flutter: курс по разделам, урок как `PageView` карточек, разбор ответов, сообщение о блокировке. Также добавлены `docs/LEARNING_CONTENT_SOURCES.md` и цель `make test-e2e-docker` (e2e в контейнере — обход R-02).
**Архитектурные изменения:** уточнение к E1 §2.2 — seed остался одним файлом `001_learning.sql` (генерируется), а не `002`: иначе старый seed при каждом `db-migrate` возвращал бы прежний порядок уроков. Модули 1–3 сохранили id и первые три вопроса, на них ссылаются старые попытки. Курс начинается с новых вводных уроков, поэтому старые модули стоят на позициях 11, 12 и 14. Код достижения за раздел выводится из slug (`UNIT_COMPLETED_` + SLUG), отдельной связи в БД нет; правило проверяют `coursegen` и `assert_seed`.
**Команды проверки:** см. `docs/TEST_REPORT.md` → E1. Кратко:
- `make test-integration` → 0;
- `make test-e2e-docker` → 18/18 PASS;
- `make smoke` → 0;
- `make acceptance` → 0;
- `make test-contract` → 0;
- `flutter analyze` → 0, `flutter test` → 112 passed;
- integration_test на `emulator-5554` против `make up` → All tests passed;
- `migrate down 1 → up`, seed ×2, `assert_seed`/`assert_constraints` → OK;
- обновление БД со старым seed и попыткой по модулю 1 → попытка и ответы сохранены;
- Rust fmt/clippy/test в контейнере → 0.

`make lint` целиком на хосте → 2: `cargo clippy` блокирует SAC (R-02). Остальные части lint прогнаны по отдельности и прошли.
**Демонстрация:** `make up` → `curl -H "Authorization: Bearer <token>" localhost:8080/api/v1/learning/course`; во Flutter: «Обучение» → раздел → урок → карточки → тест → разбор.
**Коммиты:** `744e733` инструкции E1–E3; `6342a7e` E1.1; `11bd190` E1.2; `c2972fb` E1.3–E1.4; `4fca710` E1.5–E1.6; `b99f18d` E1.7; `4c63514` E1.8; E1: отчёт этапа; тег `e1-done`. Пункты 3–4 и 5–6 объединены попарно: контент генерируется целиком, а тесты достижений проверяют API вместе с правилами.
**Остаточные дефекты/риски:**
- Часть фактов в `LEARNING_CONTENT_SOURCES.md` сверена только по вторичным источникам или помечена «не сверено». Перед защитой их нужно проверить по первоисточникам.
- Скриншоты `docs/screenshots/` не обновлялись — это сделает E3.
- Найден и исправлен дефект: State экрана урока переиспользовался при переходе между уроками.
- У прогресс-бара урока убраны semantics-параметры из-за assert во фреймворке (номер страницы виден текстом).
**Следующий этап:** E2

### Этап E2 — Стрик обучения (доработка)
**Статус:** PASS
**Реализовано:**
- Миграция `000003_learning_streak`: `users.time_zone` (по умолчанию `Europe/Moscow`) и `time_zone_changed_at`; таблица `learning_activity_days` (PK `user_id`+`activity_date`, `first_attempt_id` с составным FK на попытку того же пользователя).
- `internal/streak`: день записывается в транзакции успешной попытки после блокировки пользователя (`ON CONFLICT DO NOTHING`). Дата берётся из серверных часов и пояса пользователя. Текущая серия — дни подряд до сегодня или вчера; лучшая — gaps and islands.
- `GET /api/v1/learning/streak` (текущая и лучшая серия, `today_completed`, `last_activity_date`, `time_zone`, 7 дней). В ответе попытки — `streak {current_streak, extended_today}`; повтор по ключу возвращает тот же streak.
- `PATCH /api/v1/me {time_zone}`: проверка IANA, не чаще раза в 24 ч (429 `TIME_ZONE_CHANGE_LIMIT` + `Retry-After`). `time_zone` добавлен в `GET /me`.
- Достижения `STREAK_3`, `STREAK_7`, `STREAK_30` в транзакции попытки.
- Часы инъецируются (`config.Now`, `testutil.Clock`), поэтому границы суток проверяются без ожидания полуночи. `time/tzdata` встроена в бинарник.
- Flutter: карточка серии на главной (N дней, 7 дней, подсказки), «Серия: N дней подряд» в результате теста, лучшая серия и пояс в профиле, синхронизация пояса устройства (`flutter_timezone` 5.1.1, Apache-2.0) один раз за сессию.
**Архитектурные изменения:** нет новых сервисов; Rust не участвует. `Awarder.AwardForLessons` получает текущую серию; `learning.NewService` — трекер и часы. `created_at` попытки берётся из тех же часов, что и дата дня.
**Команды проверки:** см. `docs/TEST_REPORT.md` → E2. Кратко:
- `make test-integration` → 0;
- `-race -count=30` тестов конкурентности и повтора серии → 0;
- `make test-e2e-docker` → 19/19 PASS (в т.ч. стрик при остановленном Rust);
- `make test-contract` → 0, redocly lint → valid;
- `flutter analyze` → 0, `flutter test` → 121 passed;
- integration_test на `emulator-5554` против `docker compose up --build -d --wait` → All tests passed (серия 1 после урока; эмулятор с поясом GMT вызвал `PATCH /me` → 200);
- основной стенд (distroless): `PATCH /me` `Asia/Vladivostok` → 200;
- `make smoke` → 0, `make acceptance` → 0, `make verify-no-secrets` → 0.
**Демонстрация:** `docker compose up --build -d --wait` → сдать урок → `curl -H "Authorization: Bearer <token>" localhost:8080/api/v1/learning/streak`; во Flutter — карточка «Серия» на главной.
**Коммиты:** `c4df1a6` E2.1; `de5886b` E2.2; `1923fb7` E2.3–E2.4; `d95c563` E2.5; `3e890f8`, `b44a01e` E2.6; E2: отчёт этапа; тег `e2-done`. E2.3 и E2.4 объединены: запись дня и расчёт серии проверяются одними тестами.
**Остаточные дефекты/риски:**
- E2.7 (локальное напоминание, опционально) не делался: нужны новая зависимость и разрешение `POST_NOTIFICATIONS`. Можно добавить отдельным коммитом.
- Нагрузочный тест (опционально по DoD) прерван по тайм-ауту 580 s: сценарий A — 3 прогона, p95 7,19–7,27 мс, 100 % проверок (в P9 — 6,7–7,2 мс), деградации нет. B и C не завершились; E2 их эндпоинты не меняет. Сырые файлы P9 в `docs/performance/raw` восстановлены из Git.
- Первый прогон integration_test упал на регистрации: Go API 11 s не мог разрешить имя `postgres` во время загрузки эмулятора (B-04, нехватка памяти). Повторный прогон без изменений кода прошёл.
**Следующий этап:** E3

### Этап E3 — Зелёный современный дизайн (доработка)
**Статус:** PASS
**Реализовано:**
- Дизайн-токены `mobile/lib/core/theme/`: палитра светлой и тёмной темы по E3 §2.1, `AppColors` (серия, карточки урока по `kind`), Manrope (OFL 1.1, локально), шкала типографики, радиусы, отступы, движение.
- Компоненты `core/widgets/`: `AppCard`, `SectionHeader`, `EmptyState`, `EduBadge`, `ProgressRing`, `SegmentedProgress`, `StreakBadge`, `WeekStrip`, `LessonNode`, `AmountText`, `Celebration`, skeleton-загрузка.
- Экраны:
  - навигация «Главная · Цели · Обучение · Профиль»;
  - главная с карточкой баланса «Учебный», серией и «Продолжить обучение»;
  - путь курса «змейкой»; урок карточками по `kind`; тест крупными карточками-вариантами; результат с «празднованием»;
  - цели с прогрессом, быстрые суммы взноса, график прогноза в цветах токенов (дисклеймер закреплён внизу);
  - профиль с переключателем темы (хранится на устройстве); сетка достижений;
  - онбординг из 3 слайдов с собственными иллюстрациями.
- Адаптивная иконка (вектор, `#047857`) и PNG для Android < 8, splash в цвете `surface`.
- `docs/DESIGN.md`, скриншоты светлой и тёмной темы.

**Архитектурные изменения:** API, бизнес-правила и идемпотентность не менялись. Портфель перестал быть вкладкой и открывается из карточки баланса: вкладку занял раздел «Цели» по E3 §3. Выбор темы хранится в `flutter_secure_storage`, который уже был в проекте: новую зависимость ради одной настройки не добавлял.

**Команды проверки:** см. `docs/TEST_REPORT.md` → E3. Кратко:
- `grep "Color(0x"` вне `core/theme` → пусто;
- `dart format --set-exit-if-changed` → 0, `flutter analyze` → 0;
- `flutter test` → 188 passed (контраст WCAG, компоненты, accessibility guidelines в обеих темах, 320 px и 200 %);
- integration_test на `emulator-5554` против `docker compose up --build -d --wait` → All tests passed, 18 скриншотов;
- debug-APK 189,9 МБ, release-APK 54,1 МБ (P9: 53,2 МБ);
- `make verify-no-secrets` → OK.

**Демонстрация:** `docker compose up --build -d --wait` → приложение на эмуляторе (README) → «Профиль» → «Тёмная»; скриншоты — `docs/screenshots/`.
**Коммиты:** `026b76e` E3.1; `58aa2cf` E3.2; `99fb2db` E3.3; `fdedc2f` E3.4; `ec251da` E3.5; `94737ba` E3.6; `4d7b058` E3.7; `a184cd8` E3.8; E3: отчёт этапа; тег `e3-done`.

**Остаточные дефекты/риски:**
- Golden-тесты компонентов не делались: рендер шрифтов на Windows нестабилен. Вместо них — тесты структуры, семантики и accessibility guidelines.
- В сообщении коммита E3.7 указано «189 passed», фактически прогон показал 188 (верное число — здесь и в TEST_REPORT).
- Найден и исправлен дефект: integration-тест показал, что дисклеймер прогноза под графиком уходил за экран. Теперь он закреплён внизу экрана.
- Release-APK вырос на 0,9 МБ из-за шрифта Manrope (4 начертания) и `flutter_timezone`.
- Backend в E3 не менялся; `make test-integration` и e2e в этом этапе не перезапускались (последний прогон — E2, PASS).

**Следующий этап:** P10

### Этап P10 — Итоговая приёмка и материалы для ВКР
**Статус:** PASS
**Реализовано:**
- Прогон «с чистого клона» по README (отдельная папка, Compose-проект и `.env`). Первый прогон выявил 5 проблем README и Makefile, они исправлены. Повторный прогон: все команды завершились с кодом 0.
- `make test`, `make lint`, `make lint-contracts` теперь работают в контейнерах. Добавлена цель `make smoke-up`. Переписан «Быстрый старт» README, обновлён RUNBOOK (инструменты, §8 — шпаргалка демонстрации), заменён шаблонный `mobile/README.md`.
- `docs/MVP_ACCEPTANCE.md`: протокол двух прогонов, §0 (а–ж), чек-листы §18 (все `[x]` с доказательствами), сценарий §15 по шагам, остаточные риски.
- Новые тесты `TestRoutesMatchOpenAPI` и `TestOpenAPIOperationsAreServed`: маршруты сверяются с OpenAPI в обе стороны.
- `docs/THESIS_EVIDENCE.md`: трассировка 15 требований §13, фактическая архитектура, файлы по компонентам, решения, результаты, ограничения.
- `docs/diagram-specs/`: 7 текстовых спецификаций (IDEF0 A-0 и A0, use cases, компоненты, 2 последовательности, ER) и README.
- `docs/AI_USAGE_LOG.md`.
- `scripts/collect-evidence.sh` и режим каталога в `scripts/verify-no-secrets.sh`.

**Архитектурные изменения:** нет. Изменились только Makefile, скрипты, документация и один тест.

**Команды проверки:** см. `docs/TEST_REPORT.md` → P10 и `docs/MVP_ACCEPTANCE.md` §1.2. Кратко, чистый клон `8e5f603`:
- `make up`, `ps`, `smoke-up` → 0;
- `make test` → 0: Go 12 ok, Rust 35, Flutter 188;
- `make test-integration` → 0, 16 ok;
- `make test-e2e-docker` → 0, 19 PASS;
- `make acceptance` → 0;
- `make lint`, `lint-contracts`, `test-contract`, `verify-no-secrets` → 0;
- `collect-evidence.sh` → архив 56 МБ, без секретов.

**Демонстрация:** `make up && make ps && make smoke-up`, приложение на эмуляторе (README); шаги 7 и 12–14 — `docs/RUNBOOK.md` §8; без UI — `make test-stand && make acceptance`.
**Коммиты:** `8e5f603` P10.1; `57a34f0` P10.2; `5521048` P10.3; `caddadc` P10.4; `4bf49a6` P10.5; P10: итоговая приёмка; теги `p10-done`, `v1.0-mvp`.

**Остаточные дефекты/риски** (подробно — `MVP_ACCEPTANCE.md` §5):
- **Серия дней (E2) расходится с §21 п.4 мастер-плана** («streaks … запрещены в MVP»). Это нужно согласовать с научным руководителем: привести текст ВКР в соответствие или отключить функцию. Агент функцию не удалял.
- Репетиция демонстрации человеком по таймеру на чистой БД **НЕ ЗАПУСКАЛАСЬ**. Удаление тома демо-стенда требует явного подтверждения владельца. Автоматизированные части прошли: шаги 3–14 (16 s) и UI-сценарий (01:21).
- Чистый клон проверялся на той же машине; общими были только кэши образов и модулей.
- Удалённого CI нет (R-01). `make ci-local` в P10 не перезапускался: на 7,8 ГБ RAM его ранее прервали по памяти. Все его проверки выполнены по отдельности (§1.2).
- Человек ещё не проверил контент курса и решения (`AI_USAGE_LOG.md` §5).

**Следующий этап:** нет — все этапы P0–P10 и E1–E3 закрыты. Дальше: проверка человеком, согласование E2 и построение диаграмм автором ВКР.

### Этап E4 — Отказ от серии дней (доработка)
**Статус:** PASS
**Реализовано:**
- ADR-002 (`docs/adr/002-remove-learning-streak.md`): решение владельца от 2026-11-16 — серию дней не делать (§21 п.4).
- Миграция `000004_remove_learning_streak.{up,down}.sql`: удалены `learning_activity_days`, `users.time_zone`, `users.time_zone_changed_at`, `quiz_attempts_id_user_key`, определения и выданные `STREAK_*`. Миграция 000003 не менялась.
- Контракт: без `GET /learning/streak`, `PATCH /me`, `AttemptResult.streak`, `TIME_ZONE_CHANGE_LIMIT`.
- Go: удалён пакет `internal/streak`, часы и пояс в `users`, `learning`, `achievements`, `config`; тест `TestStreakRoutesRemoved`.
- Flutter: удалены `features/streak`, виджеты серии, пояс в профиле, зависимость `flutter_timezone`; янтарный цвет переименован в `accent`.
- Документация: README, ARCHITECTURE, SECURITY, DESIGN.

**Архитектурные изменения:** ADR-002. Несовместимое изменение API без смены версии: единственный клиент — приложение из этого же репозитория.
**Команды проверки:** см. `docs/TEST_REPORT.md` → E4.
**Демонстрация:** `curl -H "Authorization: Bearer <token>" localhost:8080/api/v1/learning/streak` → 404; ответ на попытку теста — без `streak`; на главной и в профиле серии нет.
**Коммиты:** `2024e7e` E4.1; `d429a32` E4.2; `61ac7fa` E4.3; E4: отчёт этапа; тег `e4-done`.
**Остаточные дефекты/риски:**
- Данные серии на стендах удаляются безвозвратно; `down` восстанавливает только схему.
- Integration test на эмуляторе **НЕ ЗАПУСКАЛСЯ** в E4: выполняется в E7 на итоговой версии.
- Текстовые спецификации диаграмм (`docs/diagram-specs/`) ещё упоминают серию; обновляются в E7 вместе с E5.

**Следующий этап:** E5

### Этап E5 — Курс инвестирования (доработка)
**Статус:** PASS
**Реализовано:**
- Миграция `000005_learning_courses.{up,down}.sql`: таблица `learning_courses` (slug, название, описание, порядок, достижение за прохождение), `learning_units.course_id`.
- Генератор `cmd/coursegen` поддерживает несколько курсов. Он проверяет связность разделов курса и наличие достижения `COURSE_COMPLETED`, а в ключ ответов пишет `course_id`.
- API: `GET /api/v1/learning/courses` (каталог с прогрессом), `GET /learning/course?course_id=` (404 для неизвестного курса, 422 для неверного id), `course_id` в уроках. Цепочка открытия уроков работает внутри своего курса. Достижение за курс выдаётся по `learning_courses.completion_achievement_code`.
- Контент: курс «Инвестирование: уроки великих инвесторов» (`investing-masters`), 4 раздела и 16 уроков (модули 18–33) по взглядам Грэма, Баффета, Мангера, Фишера, Линча, Богла, Маркса и Темплтона. В каждом уроке 6 карточек (последняя — дисклеймер симулятора) и 5 вопросов, ситуационных не меньше двух. Новые достижения: 4 за разделы и `COURSE_COMPLETED_INVESTING_MASTERS`.
- Источники: `docs/LEARNING_CONTENT_SOURCES.md`, раздел E5. 20 утверждений сверены 2026-11-16 с письмами Баффета акционерам (1986–2017, berkshirehathaway.com). Книжные атрибуции (Грэм, Фишер, Линч, Богл, Маркс, Мангер, Темплтон) помечены «не сверено». Названий фондов, брокеров и тикеров в тексте нет.
- Flutter: выбор курса чипами, прогресс и номера уроков внутри курса; «Продолжить» на главной ведёт в первый незавершённый курс.
- Тесты: `TestCoursesListAndSelection`, `TestInvestingCourseIndependentChain`, `TestValidateCourses`, `courses_test.dart` (4 сценария), шаг 10a в acceptance, каталог в smoke.

**Архитектурные изменения:** курс стал отдельной сущностью; `display_order` уроков остаётся сквозным, а блокировка считается внутри курса. Rust не затронут.
**Команды проверки:** см. `docs/TEST_REPORT.md` → E5.
**Демонстрация:** `curl -H "Authorization: Bearer <token>" localhost:8080/api/v1/learning/courses` → 2 курса (17 и 16 уроков). В приложении на экране «Обучение» есть чип «Инвестирование: уроки великих инвесторов», первый урок курса открыт, второй закрыт.
**Коммиты:** `a4b60a3` E5.1; `cd2de49` E5.2 (с E5.5); `8db22ec` E5.3 (с E5.4); `14e1e67` E5.6; `61aea59` E5.7; E5: отчёт этапа; тег `e5-done`.
**Остаточные дефекты/риски:**
- Утверждения со статусом «не сверено» (атрибуции книгам и выступлениям) нужно проверить по первоисточникам до защиты ВКР.
- Integration test на эмуляторе **НЕ ЗАПУСКАЛСЯ** в E5: выполняется в E7.
- `GET /learning/progress` считает уроки по всем курсам (33). Прогресс отдельного курса отдают `/learning/courses` и `/learning/course`.

**Следующий этап:** E6

### Этап E6 — Circuit breaker Go→Rust (доработка)
**Статус:** PASS
**Реализовано:**
- `internal/calculation/breaker.go`: `Breaker` реализует тот же `Calculate`, что и `Client`. Состояния: closed; open после 5 подряд `ErrUnavailable` — 5 s сразу `ErrCircuitOpen`, который оборачивает `ErrUnavailable` и даёт 503; half-open — один пробный вызов, остальные отклоняются сразу. 422/502 и успех сбрасывают счётчик. Отмена контекста клиентом не считается отказом. Часы инъецируются. Переходы пишутся одной строкой `WARN calculation_circuit state=…` без данных пользователя.
- `server/build.go`: прогнозы вызывают Rust через breaker; `/readyz` проверяет Rust напрямую, как раньше.
- Тесты: 5 unit-тестов (`breaker_test.go`, `-race`, без ожидания по времени) и e2e `TestE6_CircuitBreaker`.
- RUNBOOK (симптом и действия), ARCHITECTURE (строка требований).

**Архитектурные изменения:** нет новых сервисов. Состояние breaker хранится в памяти процесса Go и сбрасывается при его перезапуске.
**Команды проверки:** см. `docs/TEST_REPORT.md` → E6.
**Демонстрация:** `docker compose stop calculation-rust` → 5 прогнозов отвечают 503 примерно за 500 мс, следующие — 503 за ~1 мс, в `make logs` есть `calculation_circuit state=open`; `docker compose start calculation-rust` → через ≤ 5 s прогноз снова 200.
**Коммиты:** `ab30d5e` E6.1; `7fa45e7` E6.2; E6: отчёт этапа; тег `e6-done`.
**Остаточные дефекты/риски:**
- Нагрузочный тест в отказе Rust (P9: ~20 RPS) после E6 **НЕ ЗАПУСКАЛСЯ**. Ожидается, что пропускная способность прогнозов в отказе ограничена только Go, но цифрой это не подтверждено.
- Breaker общий для всех пользователей экземпляра Go. При нескольких экземплярах Go у каждого свой breaker; для MVP с одним экземпляром это допустимо.

**Следующий этап:** E7

### Этап E8 — «Куда вложить», подбор бумаг Мосбиржи, практический курс, яркая тема (доработка)
**Статус:** PASS
**Заказ владельца (2026-11-19):** накопления должны работать. Нужны виджет «что и как купить», подбор бумаг через открытый API биржи с диверсификацией «как у опытного инвестора», курс по инвестициям, более яркий зелёный, красивая форма регистрации. По ходу этапа добавились проверка UI и лёгкий режим: эмулятор тормозил ПК, приложение должно идти на старых телефонах.
**Реализовано:**
- `GET /api/v1/investment-ideas` — модельный план по сроку цели (до 1 года, 1–3, 3–7, от 7 лет) и риск-профилю. Доли считаются в сумме 100 %, ежемесячный взнос делится до копейки, на сроке до года нет акций и золота. Справочник `market_reference.json` хранит ключевую ставку, ориентиры доходности, шаги покупки и источники с датой.
- `GET /api/v1/investment-ideas/purchase` — подбор бумаг на сумму накоплений по живым данным MOEX ISS. Пакет `internal/market`: кэш 10 мин, устаревшие данные ≤ 24 ч, затем 503 `MARKET_DATA_UNAVAILABLE`. Правила подбора:
  - покупаются только целые лоты;
  - от 20 000 ₽ на класс — два фонда разных управляющих;
  - акции от 60 000 ₽: индексный фонд 40 % и лидеры индекса из разных секторов 60 % (не больше 5);
  - лесенка до 3 выпусков ОФЗ-ПД с погашением до срока цели;
  - нехватку добирает класс с наибольшим отставанием, остаток уходит в фонд денежного рынка;
  - инвариант: вложено + остаток = сумма.
  
  Деньги внутри считаются в микрорублях без float. Сведения о пользователе бирже не передаются.
- Курс «Практика инвестирования» (`investing-practice`): 3 раздела, 12 уроков (модули 34–45) — ИИС, налоги и комиссии, мошенничество, вклады и денежный рынок, ОФЗ, корпоративные облигации, акции и индексные фонды, золото и валюта, распределение под цель, регулярные взносы, ребалансировка. Добавлены 4 достижения.
- Flutter:
  - виджет «Куда вложить накопления» на главной;
  - экран `/invest`: цель, профиль, план, подбор бумаг, шаги, рынок и источники, курс, дисклеймер;
  - «Рассчитать рост» подставляет ставку плана, цель и накопления в расчёт;
  - яркая палитра (`brand` `#00C853`, текст `onBrand`), градиентные карточки;
  - новая форма входа и регистрации с индикатором надёжности пароля.
- Лёгкий режим:
  - `run.sh phone-lite` и `run.sh apk-light`: profile-сборка AOT только для ARM, без эмулятора;
  - R8 в release;
  - дешёвые переходы и рябь, кэш картинок 16 МБ, убран `cupertino_icons`.

**Архитектурные изменения:** Go впервые обращается к внешнему сервису — MOEX ISS, только чтение открытых данных, без токенов и PII (ADR-003). Отказ биржи затрагивает только подбор бумаг. Rust и БД не менялись: новых миграций нет, изменился только seed.
**Команды проверки:** см. `docs/TEST_REPORT.md` → E8.
**Проверка UI (запрос владельца):**
- Все маршруты, включая `/invest`, проходят проверки адаптивности (320×568, 800×360, шрифт 200 %, обе темы), доступности и контраста.
- Сценарии `/invest` покрыты виджет-тестами, данные API проверены на живом стенде.
- Найдены и исправлены: переполнение чипов и логотипа формы регистрации на 320 px и при шрифте 200 % (E8.4); тесты, жёстко ждавшие 2 курса (E8.5, E8.6); название класса «Акции через фонд на индекс» не соответствовало подбору, где есть и отдельные акции (E8.6).
- На эмуляторе сценарий НЕ ЗАПУСКАЛСЯ — см. риски.

**Демонстрация:** `bash run.sh phone-lite` → на главной карточка «Куда вложить накопления» → «Что купить на мои накопления» → список бумаг с тикерами, лотами и ценами Мосбиржи.
**Коммиты:** `a8adb09` E8.0; `5e7d940` E8.1; `1348ae8` E8.2; `e9e0c74` E8.3; `0617617` E8.4; `82ba3ac` E8.5; `bb25a00` E8.6; `e6b1e51` E8.7; E8: отчёт этапа; тег `e8-done`.
**Остаточные дефекты/риски:**
- Интеграционный сценарий на устройстве **НЕ ЗАПУСКАЛСЯ** после E8. Шаги 9b и 10c написаны, но не прогнаны; нужен прогон на телефоне (команда — в TEST_REPORT).
- Справочник ставок (`market_reference.json`) обновляется вручную. При решении Банка России по ставке нужно обновить `key_rate`, ориентиры и `as_of`.
- Подбор зависит от доступности MOEX ISS (задержка данных до 15 минут). Тикеры фондов могут поменяться: неизвестный тикер просто пропускается, и в классе остаётся меньше бумаг.
- Утверждения курса со статусом «не сверено» (ИИС, ЛДВ) нужно сверить с НК РФ до защиты ВКР.
- Минимальная версия Android — 7.0 (API 24). На стоковых прошивках Android 4.x (например, Galaxy S3) Flutter не запускается; нужна прошивка с Android 7+.
- Docker-цели не запускались: Docker Desktop не был запущен.

**Следующий этап:** E7

### Этап E9 — Go-часть на микросервисах и усиление безопасности (доработка)
**Статус:** PASS
**Заказ владельца (2026-11-20):** разбить Go-часть на микросервисы, сохранить работоспособность, усилить безопасность, записать все изменения в `THESIS_TECHNICAL_REPORT.md`.
**Реализовано:**
- Пять Go-процессов вместо `api-go`: `gateway` (единственный публичный порт) и `auth-service`, `portfolio-service`, `projection-service`, `learning-service`. Публичный контракт не изменился.
- Подпись «шлюз → сервис» HMAC-SHA256 с ключом на сервис и одноразовым nonce (защита от повтора); IP клиента — только в подписанном заголовке.
- JWT на EdDSA (Ed25519): закрытый ключ только у auth-service, остальные проверяют открытым; `cmd/jwtkeygen`.
- Роли PostgreSQL на сервис с минимальными правами и тайм-аутами, проверка прав после миграций.
- Сети Compose `edge`/`services`/`data`/`calc`/`egress` (три internal); секреты поимённо без `env_file`; `cap_drop: ALL`, лимиты процессов и памяти; лимит запросов на IP в шлюзе; CSP и CORP.
- Скрипты, Makefile, e2e (+5 тестов), сканер секретов, документация и технический отчёт (редакция 2, раздел 16) — под новую архитектуру.

**Архитектурные изменения:** ADR-004. Общая БД с раздельными ролями сохраняет атомарность транзакций. Rust, Flutter и контракт не менялись.
**Команды проверки:** см. `docs/TEST_REPORT.md` → E9.
**Демонстрация:** `make up` → `docker compose ps` (наружу только gateway:8080) → `make smoke-up`; `make test-e2e-docker` → `TestE9_*`.
**Коммиты:** `86207fa` E9.1; `446683b` E9.2; `66b3473` E9.3; `1483564` E9.4; `f27a95c` E9.6; `d98aa88` E9.7; E9.5 и E9: отчёт этапа; тег `e9-done`.
**Остаточные дефекты/риски:**
- Пропускная способность ниже монолита на 27–40 % (короткий прогон k6, p95 ≤ 13,4 мс); полный нагрузочный профиль **НЕ ЗАПУСКАЛСЯ**.
- `scripts/local.sh` и `run-lite.cmd` обновлены, но после E9 **НЕ ЗАПУСКАЛИСЬ**; в них нет сетей и ролей БД.
- Токены, выданные до E9.7 (HS256), недействительны — пользователь один раз заново входит.
- Межсервисный трафик без TLS (только один хост); утечка закрытого ключа JWT из auth-service критична.
- В локальном `.env` владельца `JWT_SECRET` заменён новой парой ключей EdDSA.

**Следующий этап:** E7

## Журнал применения ИИ

| Дата | Инструмент / модель | Этап | Что сделано | Проверка человеком |
|---|---|---|---|---|
| 2026-11-11 | Claude Code (Claude Opus 5.5) | подготовка | Детальные инструкции этапов `docs/stages/`, правки мастер-плана (§0.1, §0.2) | требуется |
| 2026-11-11 | Claude Code (Claude Opus 5.5) | P0 | Аудит окружения, установка инструментов, каркас репозитория, ADR-001 | требуется |
| 2026-11-11 | Claude Code (Claude Opus 5.5) | P2 | Docker-проверки после закрытия B-01 (сборка, healthcheck, SIGTERM, миграции в Compose) | требуется |
| 2026-11-11 | Claude Code (Claude Opus 5.5) | P3 | Go API: конфиг, HTTP-слой, PostgreSQL, Argon2id, JWT, register/login/me, rate limit, Docker, тесты | требуется |
| 2026-11-11 | Claude Code (Claude Opus 5.5) | P4 | Перенос репозитория из OneDrive (B-02); деньги в копейках, цели, портфели, история, идемпотентный взнос, тесты изоляции и конкурентности | требуется |
| 2026-11-11 | Claude Code (Claude Opus 5.5) | P5 | Клиент Rust с бюджетом 2 s и проверкой контракта, `POST /projections`, Compose, golden end-to-end, тесты и замеры отказа Rust | требуется |
| 2026-11-11 | Claude Code (Claude Opus 5.5) | P6 | Учебные модули без ключей ответов, серверная оценка, идемпотентные попытки с блокировкой пользователя, достижения с `source_attempt_id`, прогресс, тесты параллельных сдач и изоляции | требуется |
| 2026-11-11 | Claude Code (Claude Opus 5.5) | — | Сверка этого документа с `git log`/`git tag`: хэши коммитов отчётов, статус блокеров, риск R-02 | требуется |
| 2026-11-11 | Claude Code (Claude Opus 5.5) | P7 | Flutter-клиент (P7.1–P7.13): конфиг и сеть, хранение токена, роутинг, деньги строкой, экраны, взнос с Idempotency-Key, прогноз, обучение, достижения, профиль, адаптивность; интеграционный тест на эмуляторе (пройден), сборка скриншотов из лога, подбор памяти Gradle/эмулятора под 7,8 ГБ RAM | требуется |
| 2026-11-11 | Claude Code (Claude Opus 5.5) | P8 | Тестовый стенд и Makefile, smoke и приёмка, 18 e2e-сценариев безопасности/идемпотентности/отказов, проверка секретов, модель угроз и чек-лист §12 | требуется |
| 2026-11-11/12 | Claude Code (Claude Opus 5.5) | P9 | Закрепление версий, compose prod/dev, CI (9 job'ов), нагрузочный тест k6 и отчёт, проверка release-APK, RUNBOOK; восстановление после зависания Docker Desktop | требуется |
| 2026-11-12 | Claude Code (Claude Opus 5.5) | E1–E3 (план) | Инструкции доработок по заказу владельца: курс финграмотности, стрик, зелёный дизайн | требуется |
| 2026-11-12 | Claude Code (Claude Opus 5.5) | E1 | Миграция и контент курса (17 уроков), генератор seed, API курса/блокировки/разбора, достижения за разделы, Flutter-экраны, обновление приёмки и e2e | требуется |
| 2026-11-12 | Claude Code (Claude Opus 5.5) | E2 | Серия дней: таблица дней, расчёт в транзакции попытки, `GET /learning/streak`, `PATCH /me` с лимитом, `STREAK_*`, управляемые часы для тестов, Flutter-виджет и синхронизация пояса | требуется |
| 2026-11-13 | Claude Code (Claude Opus 5.5) | E3 | Зелёная дизайн-система (токены, Manrope, компоненты), редизайн всех экранов, тёмная тема и её переключатель, онбординг и иконка, тесты контраста и доступности, DESIGN.md и скриншоты | требуется |
| 2026-11-13 | Claude Code (Claude Opus 5.5) | P10 | Прогон с чистого клона и исправления README/Makefile, протокол приёмки, тест маршрутов против OpenAPI, трассировка FR/NFR, текстовые спецификации UML/IDEF0/ER, журнал ИИ (`AI_USAGE_LOG.md`), сбор доказательств | требуется |
| 2026-11-19 | Claude Code (Claude Opus 5.5) | E8 | План «Куда вложить» и подбор бумаг по MOEX ISS с диверсификацией, курс «Практика инвестирования» (12 уроков), яркая палитра и форма входа, экран `/invest`, проверка на локальном стенде, лёгкий режим для слабых ПК и телефонов | требуется |
| 2026-11-20 | Claude Code (Claude Opus 5.5) | E9 | Разбиение Go-части на шлюз и 4 микросервиса, подпись межсервисных запросов с nonce, JWT на EdDSA, роли БД, сегментация сетей, e2e и нагрузочный прогон на Docker-стенде, редакция 2 технического отчёта | требуется |

Примечание: P1 (`afdedd4`…`6d8b8bb`) и основную часть P2 (`dc1efe1`…`f3df843`) выполнил владелец репозитория (maxim) самостоятельно — со слов владельца, 2026-11-11. Поэтому записей о применении ИИ для этих коммитов нет, и трейлера `Co-Authored-By` в них тоже нет.
