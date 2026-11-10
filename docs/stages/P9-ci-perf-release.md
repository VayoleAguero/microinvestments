# P9 — CI/CD, измерения производительности, релизная сборка

> **Мастер-план:** §10 (Compose, make), §11 (pipeline), §13 NFR-06/07, §16 (нагрузочное тестирование), §14 P9.
> **Зависит от:** [P8](P8-e2e-security.md) (стабильные тесты и скрипты), [P7](P7-flutter.md) (Flutter-проект)
> **Следующий этап:** [P10 — итоговая приёмка](P10-acceptance-thesis.md)
> **Где работать:** `.github/workflows/ci.yml` (или `.gitlab-ci.yml`), `compose.yaml` + `compose.dev.yaml`, `scripts/load_test.sh`, `docs/performance/`, `docs/RUNBOOK.md`, `docs/TEST_REPORT.md`, `mobile/android/`.

---

## 1. Цель этапа

Автоматический pipeline со всеми проверками §11, закреплённые версии инструментов, production-like Compose, реальные замеры p50/p95/p99 по методике §16, собранный APK, подключающийся к backend, и runbook для повторного развёртывания.

## 2. Закрепление версий

| Что | Где |
|---|---|
| Go | `go.mod`: `go 1.2x` + `toolchain go1.2x.y`; в CI `actions/setup-go` с `go-version-file: services/api-go/go.mod` |
| Rust | `services/calculation-rust/rust-toolchain.toml` + `Cargo.lock`; `cargo build --locked` |
| Flutter | версия в README и CI (`subosito/flutter-action` с `flutter-version: 3.x.y`), `pubspec.lock` в Git |
| Docker-образы | точные теги (`postgres:16.4-alpine`, `golang:1.2x.y-alpine`, `rust:1.8x.y-slim`); по возможности digest |
| Инструменты CI | `redocly/cli`, `gitleaks`, `k6` — точные версии |
| GitHub Actions | `uses: actions/checkout@v4` (major; для строгости — SHA) |

Никаких `latest`.

## 3. Compose: production-like vs dev

- `compose.yaml` — **production-like база**: postgres без `ports`, Rust без `ports`, только `api-go` публикует `8080`, все сервисы non-root, `read_only: true` где возможно, `restart: unless-stopped`, нет `privileged`.
- `compose.dev.yaml` — override для разработки: `127.0.0.1:5432:5432` для postgres, при желании `127.0.0.1:8081:8081` для Rust. Подключается явно: `docker compose -f compose.yaml -f compose.dev.yaml up`.
- `make up` = production-like (`docker compose up --build -d --wait`), `make up-dev` = с override.
- `make down` = `docker compose down` (**без** `-v`); удаление тома — отдельная цель с подтверждением переменной `CONFIRM=yes`.

## 4. CI (GitHub Actions — если репозиторий на GitHub; иначе эквивалент в GitLab)

`.github/workflows/ci.yml`, jobs:

| Job | Шаги | Блокирует merge |
|---|---|---|
| `contract-lint` | `redocly lint` обоих контрактов; проверка `contracts/examples` по схемам | да |
| `go-lint-test` | `gofmt -l` (fail если вывод не пуст), `go vet ./...`, `go test ./...`, `go test -race` для `transactions`, `learning` | да |
| `go-integration` | `services: postgres:16.x` в job; миграции; `go test -tags=integration -race` | да |
| `rust-lint-test` | `cargo fmt --check`, `cargo clippy --all-targets -- -D warnings`, `cargo test --all --locked` | да |
| `flutter-check` | `dart format --output=none --set-exit-if-changed .`, `flutter analyze`, `flutter test` | да |
| `docker-build` | `docker compose build` без секретов (`.env` из `.env.example` с CI-значениями) | да |
| `integration` | `compose.test.yaml up --wait`, `make smoke`, `make test-e2e`; при падении — `docker compose logs` как artifact | да |
| `security` | `govulncheck ./...`, `cargo audit`, `flutter pub outdated` (информативно), `gitleaks` | только подтверждённые критичные |
| `android-build` | `setup-java` 17, Flutter, `flutter build apk --debug --dart-define=API_BASE_URL=https://example.invalid`; `upload-artifact` APK | да (если инфраструктура доступна) |

Кэши: `actions/cache` для Go modules, `~/.cargo` + `target`, pub cache. Секреты в CI не требуются (JWT для тестов — тестовое значение в `compose.test.yaml`).

Если репозиторий не опубликован и CI-раннера нет — прогнать те же шаги локально скриптом `scripts/ci-local.sh`, а в STATUS честно указать «CI не запускался на сервере». Badges добавлять только после реального зелёного прогона.

## 5. Нагрузочное тестирование (§16)

**Инструмент:** k6 (образ `grafana/k6:0.5x.y` — версию записать).

`scripts/load_test.sh`:
1. Проверить, что стенд поднят (`/readyz`).
2. Setup: зарегистрировать **выделенного** пользователя `load+<ts>@example.org`, создать 20 целей, 20 взносов (фиксированные данные), получить `token`, `portfolio_id`.
3. Разогрев 60 с (сценарий A, 10 VUs) — результаты не учитываются.
4. Для сценариев A (`GET /goals`), B (`GET /portfolios/{id}`), C (`POST /projections` с ротацией 5–10 наборов параметров): **3 прогона × 60 с × 10 VUs**, пауза 10 с между прогонами.
5. Параллельно — `docker stats --no-stream --format '{{.Name}},{{.CPUPerc}},{{.MemUsage}}'` раз в 2 с в CSV.
6. `k6 run --summary-export docs/performance/raw/<scenario>_<run>.json --out csv=...`.
7. Сценарий D (отказ): `docker compose stop calculation-rust`, 60 с сценария C + A параллельно; зафиксировать коды и латентность; `start`.
8. Cleanup: тестовый пользователь остаётся только в стенде нагрузочного теста (или отдельная БД) — описать.

`docs/performance/README.md` — стенд (CPU, RAM, ОС, версии Go/Rust/Postgres/Docker, где запущен клиент нагрузки — та же машина → указать влияние), дата, таблица:

| Сценарий | Прогон | Requests | Success % | RPS | p50 | p95 | p99 | max | CPU Go/Rust/PG | RAM Go/Rust/PG |
|---|---|---|---|---|---|---|---|---|---|---|

Итог: гипотеза «p95 ≤ 500 ms для A/B при 10 VUs» — **подтверждена/не подтверждена** по фактам. Провалы не скрывать.

## 6. Android release / APK

- Debug APK для демонстрации на эмуляторе/LAN: `flutter build apk --debug --dart-define=API_BASE_URL=http://10.0.2.2:8080`.
- Release-сборка: `flutter build apk --release --dart-define=API_BASE_URL=https://<host>` — проверить, что HTTP запрещён:
  - `AppConfig.validate()` бросает при `http://`;
  - merged manifest (`build/app/intermediates/merged_manifests/release/.../AndroidManifest.xml`) не содержит `usesCleartextTraffic="true"`.
- Подписывать release **не** production-ключом; ключи (`*.jks`, `key.properties`) — вне Git.
- Для подключения release к стенду нужен HTTPS: локальный reverse-proxy (Caddy) с локальным CA, установленным на тестовое устройство, — либо ограничиться демонстрацией debug-сборки и записать это в TEST_REPORT. Публикация стенда в интернет (туннели и т.п.) — **только с согласия владельца** (§0 п.8).
- Проверка APK на секреты — см. P8 §6.

## 7. `docs/RUNBOOK.md`

Разделы: prerequisites (с версиями) → клонирование → `cp .env.example .env` + генерация `JWT_SECRET` (`openssl rand -base64 48`) → `make up` → проверка (`make ps`, `curl /readyz`, `make smoke`) → запуск мобильного клиента (эмулятор/LAN) → типичные проблемы (порт 5432/8080 занят, кириллица в пути, CRLF в `.sh`, эмулятор не видит `10.0.2.2`, брандмауэр Windows) → остановка/бэкап (`pg_dump` через `docker compose exec`) → сброс тестового стенда.

## Коммиты этапа

Сырые результаты замеров — **отдельным коммитом** от скрипта, чтобы было видно, каким кодом они получены (в сообщении указать hash коммита скрипта).

| # | Сообщение | Содержимое |
|---|---|---|
| 1 | `P9.1: закрепление версий toolchain и образов` | `go.mod toolchain`, `rust-toolchain.toml`, теги образов, версия Flutter в README |
| 2 | `P9.2: production-like compose и dev override` | `compose.yaml`, `compose.dev.yaml`, цели `up`, `up-dev`, `down`, удаление тома с `CONFIRM=yes` |
| 3 | `P9.3: CI — линтеры и unit-тесты` | job'ы `contract-lint`, `go-lint-test`, `rust-lint-test`, `flutter-check` |
| 4 | `P9.4: CI — сборка образов и интеграционные тесты` | `docker-build`, `go-integration`, `integration` |
| 5 | `P9.5: CI — аудит зависимостей и сборка APK` | `security`, `android-build` |
| 6 | `P9.6: скрипт нагрузочного тестирования` | `scripts/load_test.sh`, k6-сценарии |
| 7 | `P9.7: результаты нагрузочных замеров` | `docs/performance/raw/*`, `docs/performance/README.md` |
| 8 | `P9.8: проверка release-сборки Android и RUNBOOK` | правки `mobile/android`, `docs/RUNBOOK.md` |
| 9 | `P9: отчёт этапа` + тег `p9-done` | STATUS, TEST_REPORT, ссылка на прогон CI |

## 8. Definition of Done

- [ ] CI зелёный по всем блокирующим job'ам (ссылка на прогон) **или** честно указано, что не запускался/какие job недоступны.
- [ ] Все версии закреплены; `latest` не используется (`grep -rn ':latest' compose*.yaml .github` пусто).
- [ ] `make up` поднимает production-like стенд: только `8080` опубликован.
- [ ] `docs/performance/` содержит raw-файлы и итоговую таблицу по 3 прогонам A/B/C + сценарий отказа.
- [ ] APK собран и подключается к backend (эмулятор/устройство); release отказывается от HTTP.
- [ ] `docs/TEST_REPORT.md` и `docs/RUNBOOK.md` актуальны.

## 9. Чего не делать

- Добавлять в CI шаги, которые «всегда зелёные» (`|| true` у блокирующих проверок).
- Сравнивать измерения, снятые на разных машинах, без пометки.
- Рисовать графики производительности, которых не было в замерах.
