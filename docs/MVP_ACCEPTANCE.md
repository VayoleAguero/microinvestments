# Протокол приёмки MVP MicroInvest Edu (P10)

> Учебный симулятор: все операции и суммы виртуальные, реальных денег, брокеров и банковских интеграций нет. Стенд — локальный учебный (Docker Compose на ноутбуке разработчика); внедрение в организации не проводилось и не утверждается.

**Дата:** 2026-11-13. **Коммит прогона:** `8e5f603` (P10.1), повторно проверено на HEAD этапа P10.
**Машина:** ноутбук Intel Core i7-8750H (6 ядер / 12 потоков), 7,8 ГБ RAM, Windows 11 Home 10.0.26200; Docker Desktop 29.9.3 (WSL2, лимит 4 ГБ / 6 CPU); Git Bash; Flutter 3.47.9; эмулятор Android API 35 (`microinvest_api35`). Go, Rust и Node на хосте не используются: из-за Windows Smart App Control (R-02) они запускаются в контейнерах `golang:1.27.4`, `rust:1.99.1-slim-bookworm`, `node:22.12.0-alpine`.

## 1. Прогон «с чистого клона»

Отдельной машины или свежей WSL-дистрибуции не было, поэтому чистый клон делался на той же машине:

- новая папка вне рабочей копии (`git clone` в `C:\dev\microinvest-clean*`);
- отдельное имя Compose-проекта (`COMPOSE_PROJECT_NAME=microinvest-clean*`), поэтому тома и контейнеры рабочего стенда не использовались;
- новый `.env` из `.env.example` со случайными `JWT_SECRET` (`openssl rand -base64 48`) и паролем БД;
- команды строго по README.

Кэши образов Docker и модулей Go/Cargo (именованные тома) остались общими с рабочим стендом. Поэтому время сборки ниже меньше, чем на совсем новой машине.

### 1.1. Первый прогон (клон `1bb4e7d`, до исправлений)

| Команда (по README/спецификации P10) | Код | Время | Результат |
|---|---|---|---|
| `make up` | 0 | 34 s | 3 сервиса healthy, `db-migrate` выполнен |
| `make ps` | 0 | <1 s | `api-go`, `calculation-rust`, `postgres` — `Up (healthy)` |
| `make smoke` | **2** | — | `GET /healthz: curl-error` — цель по умолчанию проверяет тестовый стенд 18080, а README велел запускать её после `make up` |
| `API_BASE_URL=http://localhost:8080 bash scripts/smoke.sh` | 0 | 6 s | `SMOKE OK` |
| `make test` | **2** | 1 s | `test-go`: `network microinvest-test_default not found` — unit-тестам требовалась сеть тестового стенда |
| `make test-rust` (cargo на хосте) | **2** | 44 s | `Политика управления приложениями заблокировала этот файл (os error 4551)` — R-02 |
| `make test-flutter` | 0 | 116 s | 188 passed |
| `make test-integration` | 0 | 61 s | 16 пакетов `ok` |
| `make test-e2e` (Go на хосте) | **2** | 56 s | `e2e.test.exe: An Application Control policy has blocked this file` — R-02 |
| `make test-e2e-docker` | 0 | 47 s | 19 `--- PASS` |

Найденные проблемы README и Makefile исправлены коммитом `8e5f603` (P10.1):

1. Раздел «Быстрый старт» README устарел («будет доступен после P5»). Он переписан: `make up` → `make ps` → `make smoke-up`, запуск клиента, таблица проверок.
2. Добавлена цель `make smoke-up` для основного стенда. `make smoke` по-прежнему проверяет тестовый стенд.
3. `make test`, `make lint` и `make lint-contracts` работают в контейнерах и больше не требуют Go, Rust и Node на хосте.
4. Для Windows основной вариант e2e — `make test-e2e-docker`. Это отражено в README и RUNBOOK.
5. Исправлен литеральный `\n` в примере `PATCH /me`. Шаблонный `mobile/README.md` заменён.

### 1.2. Повторный прогон (новый клон `8e5f603`, новый `.env`)

| Команда | Код | Время | Результат |
|---|---|---|---|
| `make up` | 0 | 36 s | healthy |
| `make ps` | 0 | <1 s | 3 сервиса healthy |
| `make smoke-up` | 0 | 5 s | `SMOKE OK`: регистрация → цель → взнос → прогноз → урок → достижение |
| `make test` | 0 | 384 s | Go: 12 пакетов `ok` (`-race`); Rust: 35 тестов (17 unit, 4 golden на 11 эталонных кейсов, 11 HTTP, 3 property); Flutter: 188 passed |
| `make test-integration` | 0 | 47 s | 16 пакетов `ok` (Go integration, `-race`, БД на tmpfs, живой Rust) |
| `make test-e2e-docker` | 0 | 43 s | 19 `--- PASS` |
| `make lint-contracts` | 0 | 190 s | redocly: OpenAPI валиден |
| `make test-contract` | 0 | 4 s | примеры соответствуют схемам |
| `make smoke` (тестовый стенд) | 0 | 7 s | `SMOKE OK` |
| `make acceptance` | 0 | 16 s | `ACCEPTANCE OK (шаги 3–14)` |
| `make verify-no-secrets` | 0 | 7 s | Git, логи, APK — OK |
| `make lint` (на первом клоне после правки Makefile) | 0 | 200 s | gofmt/vet, cargo fmt/clippy `-D warnings`, dart format, `flutter analyze` — без замечаний |

После прогона временные проекты удалены (`docker compose down -v` только для `microinvest-clean*`, `make reset-test-db`). Рабочий стенд `microinvest` не затрагивался.

## 2. Финальное «готово» (§0)

| Пункт | Статус | Доказательство |
|---|---|---|
| (а) `docker compose up --build -d` запускает PostgreSQL, Go API и Rust | ✅ | `make up` = `docker compose up --build -d --wait`, rc 0 в обоих прогонах; `make ps` — три сервиса `healthy`; наружу опубликован только `8080` (`TestNFR05_RustNotPublished`) |
| (б) миграции и seed завершены | ✅ | сервис `db-migrate` (миграции `db/migrations`, seed курса `db/content/course`) завершается с кодом 0 до старта Go; `GET /api/v1/learning/course` — 5 разделов и 17 уроков (smoke, acceptance шаг 10 «3 из 17») |
| (в) backend-тесты проходят | ✅ | `make test` (Go unit `-race`, Rust 35), `make test-integration` (16 пакетов), `make test-contract` — rc 0, §1.2 |
| (г) Flutter-приложение собирается и подключается к API | ✅ | `flutter build apk --debug` (189,9 МБ) и `--release` (54,1 МБ) — rc 0 (TEST_REPORT → E3); integration-тест на эмуляторе против `docker compose up` — All tests passed (TEST_REPORT → E3) |
| (д) сценарий регистрация → цель → взнос → прогноз → обучение → достижение | ✅ | UI: `mobile/integration_test/app_flow_test.dart` на эмуляторе, скриншоты 01–18; API: `make acceptance`, шаги 3–14 |
| (е) тесты безопасности, идемпотентности и отказа Rust | ✅ | `make test-e2e-docker`: 19 PASS (`TestNFR01_*`, `TestNFR02_*`, `TestNFR03_*` в т.ч. 10 параллельных запросов с одним ключом, `TestNFR04_*`, `TestNFR05_*`); integration: `TestConcurrentSameKey*`, `TestParallelPassesAwardOnce`, `TestRustHangingGives503WithinBudget` |
| (ж) документация позволяет воспроизвести всё с чистого клона | ✅ | §1: первый прогон выявил 5 проблем, они исправлены в P10.1, повторный прогон по README прошёл без отклонений |

## 3. Чек-листы §18

### Инфраструктура

- [x] `make up` создаёт доступный Go backend и внутренний Rust. Доказательство: §1.2 и `TestNFR05_RustNotPublished` (у Rust нет опубликованного порта).
- [x] `docker compose ps` — сервисы healthy. Доказательство: `make ps`, §1.
- [x] Миграции и seed выполнены без ручного SQL. Доказательство: сервис `db-migrate` в `compose.yaml`, (б).
- [x] `make down` не стирает пользовательские данные. На рабочем стенде `microinvest` до `make down` было users / virtual_transactions / quiz_attempts = 19 / 12 / 19; после `make down` и `make up` — те же 19 / 12 / 19, том `microinvest_pgdata` сохранился (2026-11-13).
- [x] После перезапуска данные пользователей сохраняются. Доказательство: `TestFR03_PersistenceAfterRestart` (перезапуск Go) и acceptance, шаг 13.
- [x] `.env` не входит в Git, примеры безопасны. Доказательство: `git check-ignore -v .env` → `.gitignore:2`; `git ls-files` не содержит `.env`; `.env.example` содержит заглушки; `make verify-no-secrets` проходит.

### Backend

- [x] Go и Rust компилируются. Доказательство: образы `make up`, `make lint` (clippy `-D warnings`), `go vet`.
- [x] Все маршруты есть в OpenAPI, и реализация соответствует схеме. Доказательства:
  - **Новый в P10** `TestRoutesMatchOpenAPI`: множества «метод + путь» в `router.go` и `contracts/openapi.yaml` совпадают в обе стороны (22 операции). Негативная проверка: после переименования пути в контракте тест падает с обоих сторон.
  - `TestOpenAPIOperationsAreServed`: каждая операция обслуживается и не попадает в 404 или 405.
  - Тела ответов сверяются со схемами в `make test-contract` и в e2e.
- [x] Auth, goals, portfolio, contribution, projection, learning и achievements проходят smoke. Доказательство: `scripts/smoke.sh`.
- [x] Деньги в API — десятичные строки, float не используется. Доказательства:
  - Go хранит копейки `int64` (`internal/money`);
  - Rust использует `rust_decimal`;
  - Flutter передаёт `String` и `Money`;
  - проверено тестами `TestContributionAmountNormalization` и `TestNFR04_MalformedAndWrongTypes` (число вместо строки → 422).
- [x] Ошибки имеют единый формат и `request_id`. Доказательство: `TestUnknownRouteIsJSON404`, `httpx/errors.go`, e2e.
- [x] Права доступа проверены двумя пользователями. Доказательства: `TestNFR02_ForeignResources404`, `TestTwoUsersIsolation`, `TestGoalIsolationAndNotFound`, `TestLearningIsolation`, `TestStreakIsolation`, acceptance шаг 14.
- [x] Идемпотентность записей проверена последовательными и параллельными запросами. Доказательства:
  - `TestNFR03_TenConcurrentSameKey`, `TestNFR03_SameKeyDifferentBody409`, `TestNFR03_TimeoutThenRetrySameKey`, `TestNFR03_ConnectionDroppedAfterSend`;
  - `TestConcurrentSameKeySameBody`, `TestParallelSameKeySingleAttempt`.
- [x] При сбое Rust основные операции Go продолжают работать. Доказательства:
  - `TestNFR05_RustStopped` и `TestNFR05_RustTimeout`;
  - acceptance шаг 12: 503 за 665 мс, при этом портфель отвечает 200, а взнос — 201;
  - нагрузочный сценарий D (`docs/performance/README.md`).

### Мобильный клиент

- [x] Android APK собирается. Доказательство: debug и release, TEST_REPORT → E3.
- [x] Нет fake backend, статического тестового токена и захардкоженного пароля. Доказательства:
  - клиент ходит только в Go API (`lib/core/network/api_client.dart`);
  - моки есть только в `test/`;
  - `make verify-no-secrets` проверяет оба APK.
- [x] Dev-URL API задаётся параметром, release — только HTTPS. Доказательства:
  - `--dart-define=API_BASE_URL`;
  - `AppConfig.parseBaseUrl(release: true)` отклоняет `http://` (`test/core/app_config_test.dart`);
  - в release-манифесте `usesCleartextTraffic="false"` (TEST_REPORT → P9).
- [x] Все экраны и состояния §9.1 доступны. Доказательства:
  - экраны: онбординг, регистрация и вход, главная, цели и форма цели, портфель, взнос, история, прогноз, курс, урок, тест и результат, достижения, профиль;
  - скриншоты `docs/screenshots/01–18`;
  - `test/core/router_test.dart`, `test/core/navigation_test.dart`.
  - Портфель открывается из карточки баланса, а не отдельной вкладкой (E3, сценарии сохранены).
- [x] Нет «залипших» загрузок и падений при 401, 422 и 503. Доказательства:
  - `test/core/api_error_test.dart`, `test/core/api_client_test.dart` (401 → выход на вход);
  - `test/features/goals/goal_form_test.dart` (422 по полю);
  - `test/features/projection/projection_test.dart` (503 → понятное сообщение, остальное работает).
- [x] Сессия хранится безопасно: токен в `flutter_secure_storage` (`lib/core/storage/token_storage.dart`), в логах токена нет (`TestNFR01_NoSecretsInLogs`).
- [x] Образовательный характер и риски видны пользователю. Доказательства:
  - дисклеймеры на онбординге, главной, в портфеле и прогнозе (закреплён внизу экрана), бейдж «Учебный» (`docs/DESIGN.md` §8);
  - `test/adaptive/accessibility_test.dart` (онбординг);
  - скриншоты 01, 03, 08.

### Тестирование и документация

- [x] `go test ./...`, `cargo test` и `flutter test` проходят. Доказательство: `make test`, §1.2; Go и Rust идут в контейнерах (R-02).
- [x] Есть интеграционные проверки с настоящим PostgreSQL. Доказательство: `make test-integration` — PostgreSQL 16.15 на tmpfs, плюс живой Rust.
- [x] Есть реальные результаты отказа Rust, повторных запросов и IDOR. Доказательства: TEST_REPORT → P5, P8; `docs/performance/README.md`, сценарий D.
- [x] Есть README с запуском с нуля. Доказательство: проверено §1.
- [x] Есть TEST_REPORT с командами, exit codes, окружением и датой. Доказательство: `docs/TEST_REPORT.md`.
- [x] Есть реальные скриншоты и логи для практической главы. Доказательства: `docs/screenshots/` (18 PNG с эмулятора), `docs/performance/raw/`, архив `scripts/collect-evidence.sh`.
- [x] Применение ИИ зафиксировано в журнале: `docs/AI_USAGE_LOG.md`, журнал в `docs/IMPLEMENTATION_STATUS.md`.

## 4. Сценарий демонстрации §15

Шаги 3–14 автоматизированы в `make acceptance` (API, тестовый стенд, прогон 2026-11-13: rc 0, 16 s). Те же действия в UI выполняет `integration_test/app_flow_test.dart` на эмуляторе против `docker compose up` (2026-11-13: All tests passed). Значения в UI-тесте отличаются от §15: цель «Ноутбук» 120000 / 1500 / 12 мес. Точные значения §15 проверяет acceptance.

| № | Действие | Ожидаемо | Фактически | Доказательство |
|---|---|---|---|---|
| 1 | `make up`, `docker compose ps` | сервисы healthy | 3 healthy, `db-migrate` exited 0 | §1.2 |
| 2 | открыть приложение, дисклеймер | виден учебный режим | слайд 1 онбординга: «учебный симулятор… нет реальных денег» | `01_onboarding.png` |
| 3 | регистрация | 201, вход в приложение | 201, токен | acceptance шаг 3; `02_register.png` |
| 4 | Dashboard: пустой портфель | `0.00 RUB` | «0,00 ₽», «Операций: 0», бейдж «Учебный» | acceptance шаг 4; `03_dashboard_empty.png` |
| 5 | цель «Обучение» 120000.00 / 3000.00 / 36 | 201 | 201, суммы — десятичные строки | acceptance шаг 5; UI — `04_goal_form.png`, `05_goals.png` |
| 6 | взнос 1500.00, история, сумма | одна операция, итог 1500.00 | одна операция, 1 500,00 ₽ | acceptance шаг 6; `06_contribution_success.png`, `07_history.png` |
| 7 | повтор с тем же Idempotency-Key | второй операции нет | 200, та же операция, в истории одна | acceptance шаг 7; `TestNFR03_*`. В UI ключ переиспользуется только при повторе после сбоя сети — `contribution_controller_test.dart` |
| 8 | прогноз 1500.00 + 3000.00 × 36 под 6.0000 % | допущения, график | 200, 37 точек, внесено 109500.00, расчётная стоимость 119803.34, дисклеймер | acceptance шаг 8; UI — `08_projection_result.png` |
| 9 | 1-й урок, первое достижение | PASS, `FIRST_LESSON_PASSED` | 5/5, достижение и серия «1 день» | acceptance шаг 9; `09_lesson.png`, `10_quiz.png`, `11_quiz_result_first_achievement.png` |
| 10 | ещё 2 урока | 3 урока и второе достижение | 3 из 17, `THREE_LESSONS_PASSED`, «Получено 2 из 12» | acceptance шаг 10; `12_achievements.png`, `14_learning_path.png` |
| 11 | выход и вход | состояние сохранено | цель, сумма 1500.00 и 2 достижения на месте | acceptance шаг 11 |
| 12 | остановить Rust, прогноз | контролируемая ошибка, остальное работает | 503 `CALCULATION_UNAVAILABLE` за 665 мс; портфель 200, взнос 201 | acceptance шаг 12; `TestNFR05_RustStopped` |
| 13 | запустить Rust, перезапустить Go | прогноз работает, данные на месте | 200, данные на месте | acceptance шаг 13; `TestFR03_PersistenceAfterRestart` |
| 14 | второй пользователь, портфель первого | 404 | 404 | acceptance шаг 14; `TestNFR02_ForeignResources404` |
| 15 | тесты и TEST_REPORT | реальные выводы | §1.2 и `docs/TEST_REPORT.md` | — |

Шпаргалка для живой демонстрации (шаги 7, 12–14 через терминал) — `docs/RUNBOOK.md` §8.

## 5. Остаточные риски

| Риск | Серьёзность | Комментарий |
|---|---|---|
| Серия дней (E2) расходится с текстом §21 п.4 мастер-плана («streaks … запрещены в MVP») | **средняя — требует согласования с научным руководителем** | Серию заказал владелец как доработку E2, она внесена в карту этапов §0.1. Ограничения реализации: считаются только дни с успешно пройденным уроком, денег и «выигрышей» нет, достижения `STREAK_3/7/30` даются за регулярность обучения. Текст §21 п.4 и главы 2 ВКР нужно привести в соответствие либо отключить функцию. Без решения человека агент функцию не удалял |
| Прогон «с чистого клона» сделан на той же машине, не на отдельной | низкая | отдельная папка, проект Compose и `.env`; общие только кэши образов и модулей |
| Нет удалённого CI (R-01) | низкая | `make ci-local` повторяет `.github/workflows/ci.yml`; на 7,8 ГБ RAM запускать с закрытым эмулятором |
| Выход без серверной ревокации токена; нет refresh-token | низкая (учебный стенд) | TTL 15 минут, `docs/SECURITY.md` |
| Rate limit входа — in-memory | низкая | сбрасывается при перезапуске и не делится между экземплярами; MVP — один экземпляр |
| Отказ Rust: 503 приходит примерно через 0,5 s (DialTimeout), circuit breaker нет | низкая | бюджет 2 s соблюдён (`docs/performance/README.md`, D) |
| Release-сборка подписана debug-ключом и требует HTTPS-прокси | низкая | для демонстрации используется debug-сборка (`docs/RUNBOOK.md` §4) |
| 8 ГБ RAM: эмулятор вместе со стендом и Gradle работают медленно (B-04) | эксплуатационная | первый вход после старта эмулятора может занять около 10 s; см. RUNBOOK §5 |
| E2.7 (напоминание о серии) не реализовано | информационная | необязательный пункт E2 |
