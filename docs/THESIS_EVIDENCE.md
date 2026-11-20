# Материалы для ВКР: трассировка требований и фактическая реализация

> Документ связывает требования главы 2 (матрица §13 мастер-плана) с кодом, тестами, командами и результатами. Здесь приведены **только измеренные или проверенные** значения. Источники: [`TEST_REPORT.md`](TEST_REPORT.md), [`MVP_ACCEPTANCE.md`](MVP_ACCEPTANCE.md), [`performance/README.md`](performance/README.md).
>
> MicroInvest Edu — учебный стенд, развёрнутый локально (Docker Compose). Внедрение в организации, в интересах которой выполняется ВКР, не проводилось; подтверждающих документов нет (§21 п.7).

Сверено с кодом на коммите P10.2 `57a34f0` (2026-11-13) и повторно для v1.1 после доработок E4–E6 (E7, 2026-11-16). Результаты v1.1 получены прогоном с чистого демо-стенда 2026-11-18 (`MVP_ACCEPTANCE.md`, раздел v1.1).

## 1. Трассировка требований §13

Сокращения: `api` = `services/api-go/internal`, `m` = `mobile/lib/features`, `e2e` = `tests/e2e`. В колонке «Команда» указаны цели `make`. Коммит — тег этапа, на котором требование закрыто (более поздние этапы его не ломали — это проверяют те же тесты).

| Требование | Реализация (файлы) | Тест(ы) | Команда | Результат | Коммит |
|---|---|---|---|---|---|
| **FR-01** Регистрация и вход | `api/auth/*` (Argon2id, JWT EdDSA с E9.7 — ранее HS256, rate limit), `api/server/router.go`; `m/auth/*` | `TestRegisterCreatesUserWithArgonHashAndOnePortfolio`, `TestRegisterDuplicateEmailCaseInsensitive`, `TestRegisterValidation`, `TestLoginSameErrorForWrongPasswordAndUnknownEmail`, `TestMe`, `TestLoginRateLimited`; `e2e`: `TestFR01_LoginRateLimit`; Flutter `test/features/auth/login_test.dart` | `test-integration`, `test-e2e-docker`, `test` | PASS | `4a9a164` (p3-done) |
| **FR-02** Инвестиционная цель | `api/goals/*`; `m/goals/*` | `TestGoalCRUD`, `TestGoalValidation`, `TestGoalPatchValidation`, `TestGoalIsolationAndNotFound`, `TestGoalListPagination`; `goal_form_test.dart` | `test-integration`, `test` | PASS | `fe941aa` (p4-done) |
| **FR-03** Демо-портфель | `api/portfolios/*`, создание портфеля в транзакции регистрации (`api/repository/users.go`); `m/portfolio/*`, `m/dashboard` | `TestNewUserHasOneEmptyPortfolio`, `TestPortfolioAggregate`, `TestPortfolioIsolation`; `e2e`: `TestFR03_PersistenceAfterRestart`; `portfolio_test.dart` | `test-integration`, `test-e2e-docker` | PASS | `fe941aa` (p4-done) |
| **FR-04** Виртуальный взнос | `api/transactions/{handler,service,repository,hash}.go`; `m/portfolio/contribut*` | `TestContributionCreateAndReplay`, `TestContributionIdempotencyConflict`, `TestContributionValidationWritesNothing`, `TestConcurrentSameKeySameBody`, `TestConcurrentDifferentKeysAllCreated`, `TestLostResponseRetry`; `e2e`: `TestNFR03_TenConcurrentSameKey`; `contribution_controller_test.dart` | `test-integration`, `test-e2e-docker`, `test` | PASS: 10 параллельных запросов с одним ключом → 1 операция | `fe941aa` (p4-done) |
| **FR-05** Показатели и прогноз | Go: `api/projections/*`, `api/calculation/{client,verify}.go`; Rust: `services/calculation-rust/src/{api,forecast,validation,model}.rs`; `m/projection/*` | Rust: `valid_cases_match_golden_values`, `boundary_matrix_never_panics`, `out_of_range_returns_422_out_of_range` и др. (35); Go: `TestGoldenEndToEnd`, `TestGoldenDeterministic`, `TestProjectionSuccess`, `TestProjectionErrorsAndGoalOwnership`; `projection_test.dart` | `test`, `test-integration` | PASS: 11 golden-кейсов совпадают поточечно, end-to-end через живой Rust | `7b69342` (p5-done) |
| **FR-06** Учебные модули | `api/learning/{repository,service,dto,handler}.go`, контент `db/content/course/*.json` → `cmd/coursegen`; `m/learning/*` | `TestCourse`, `TestListModulesSequentialLock`, `TestGetModuleHasNoAnswerKeys`, `TestPublicDTOsHaveNoCorrectnessField`, `TestUnpublishedAndUnknownModules`; `path_test.dart` | `test-integration`, `test` | PASS: ключи ответов в публичных ответах отсутствуют | `6695339` (p6-done), курс — `543d426` (e1-done) |
| **FR-06a** Несколько курсов (v1.1) | миграция `000005_learning_courses`, `GET /learning/courses`, `GET /learning/course?course_id=`; цепочка уроков внутри курса; `m/learning/presentation/learning_list_screen.dart` (чипы курсов) | `TestCoursesListAndSelection`, `TestInvestingCourseIndependentChain`, `TestLegacyPassSurvivesCourseUpgrade`; `cmd/coursegen`: `TestCourseShape`, `TestValidateCourses`; `courses_test.dart` (4); acceptance шаг 10a; UI-шаг 10b на эмуляторе | `test-integration`, `test`, `acceptance` | PASS: 2 курса (17 + 16 уроков); 1-й урок второго курса сдаётся без первого курса, 2-й закрыт (`MODULE_LOCKED`) | `e5-done` |
| **FR-06b** Курс инвестирования (v1.1) | `db/content/course/06–09-*.json` (4 раздела, 16 уроков по 6 карточек и 5 вопросов), `docs/LEARNING_CONTENT_SOURCES.md` (E5) | `TestCourseShape` (форма курса, запрещённые слова, дисклеймер в каждом уроке), `assert_seed.sql`; достижения `UNIT_COMPLETED_*` (4) и `COURSE_COMPLETED_INVESTING_MASTERS` | `test`, `test-integration` | PASS по автоматическим проверкам; фактическая точность текстов — проверка человеком (`AI_USAGE_LOG.md` §5) | `e5-done` |
| **FR-07** Прохождение задания | `api/learning/{attempts,grading}.go` | `TestAttemptScoringResultsAndReplay`, `TestGradeScoresAndPassThreshold`, `TestIsPassedBoundary`, `TestLockedModuleRejected`, `TestAttemptValidationCreatesNothing`, `TestParallelSameKeySingleAttempt`; `quiz_test.dart` | `test`, `test-integration` | PASS: оценивает только сервер, повтор → 200, другое тело → 409 | `6695339` (p6-done) |
| **FR-08** Достижения и прогресс | `api/achievements/service.go`, `api/learning` (progress, достижение курса по `learning_courses.completion_achievement_code`); `m/achievements` | `TestAchievementsAndProgressThroughCourse`, `TestParallelPassesAwardOnce`, `TestInvestingCourseIndependentChain`; `e2e`: `TestFR08_RepeatLessonOneAchievement`; `achievements_profile_test.dart` | `test-integration`, `test-e2e-docker`, `test` | PASS: 14 достижений, каждое выдаётся один раз; награды только за обучение | `6695339` (p6-done), курсы — `e5-done` |
| **§21 п.4** Без серий и игровой механики удержания (v1.1) | ADR-002, миграция `000004_remove_learning_streak`; удалены `internal/streak`, `features/streak`, `GET /learning/streak`, `PATCH /me` | `TestStreakRoutesRemoved` (маршруты → 404, в OpenAPI их нет), `TestRoutesMatchOpenAPI` (21 операция) | `test` | PASS | `e4-done` |
| **NFR-01** Защита маршрутов | `api/auth/middleware.go` (`RequireAuth`), `api/server/router.go` | `TestRequireAuth`, `TestParseRejects`, `TestLeeway`; **`TestOpenAPIOperationsAreServed`** (каждый закрытый маршрут без токена → 401); `e2e`: `TestNFR01_JWTRejected`, `TestNFR01_NoSecretsInLogs` | `test`, `test-e2e-docker` | PASS | `4a9a164` (p3-done), `a9d8852` (p8-done) |
| **NFR-02** Изоляция ресурсов | `user_id` только из JWT; владение — в SQL `WHERE user_id = $n`; составные FK | `TestTwoUsersIsolation`, `TestGoalIsolationAndNotFound`, `TestPortfolioIsolation`, `TestLearningIsolation`; `e2e`: `TestNFR02_ForeignResources404`, `TestNFR02_NoSensitiveFields` | `test-integration`, `test-e2e-docker` | PASS: чужой ресурс → 404 | `fe941aa` (p4-done), `a9d8852` (p8-done) |
| **NFR-03** Идемпотентность | `UNIQUE (user_id, idempotency_key)` + `request_hash` (`000001_init.up.sql`), `api/transactions`, `api/learning/attempts.go` | `TestConcurrentSameKey*`, `TestRequestHash*`, `TestParallelSameKeySingleAttempt`; `e2e`: `TestNFR03_MissingIdempotencyKey`, `…SameKeyDifferentBody409`, `…TenConcurrentSameKey`, `…TimeoutThenRetrySameKey`, `…ConnectionDroppedAfterSend` | `test-integration`, `test-e2e-docker` | PASS | `fe941aa` (p4-done), `a9d8852` (p8-done) |
| **NFR-04** Валидация | Go: строгий JSON (`DisallowUnknownFields`), `api/money`, `api/httpx`; Rust: `validation.rs` | `TestContributionAmountNormalization`, `TestGoalValidation`, `TestInjectionLikeInputs`, `TestGoalTitleSQLInjectionStoredAsText`; Rust: `invalid_cases_report_expected_field`, `body_over_16_kib_is_413`; `e2e`: `TestNFR04_SQLInjection`, `…BodyTooLarge413`, `…MalformedAndWrongTypes` | `test`, `test-integration`, `test-e2e-docker` | PASS | `fe941aa`, `a9d8852` |
| **NFR-05** Отказ Rust | `api/calculation/client.go` (таймаут 2 s, dial 500 ms, без повторов), `api/projections/service.go` (503/502) | `TestRustRefusedGives503`, `TestRustHangingGives503WithinBudget`, `TestCalculateSlowServerTimesOut`, `TestCalculateNoRetries`; `e2e`: `TestNFR05_RustStopped`, `…RustTimeout`, `…RustNotPublished` | `test-integration`, `test-e2e-docker`, `acceptance` | PASS: 503 за 611 мс (acceptance E7, шаг 12; в P10 — 665 мс); взносы при этом → 201 | `7b69342` (p5-done), `a9d8852` (p8-done) |
| **NFR-05a** Circuit breaker Go→Rust (v1.1) | `api/calculation/breaker.go`, `api/server/build.go` (прогнозы через breaker, `/readyz` — напрямую) | `TestBreakerOpensAfterThreshold`, `TestBreakerHalfOpenProbe`, `TestBreakerLiveResponsesResetCount`, `TestBreakerIgnoresClientCancel`, `TestBreakerSingleProbeConcurrent`; `e2e`: `TestE6_CircuitBreaker` | `test`, `test-e2e-docker` | PASS: после 5 отказов по ~502 мс следующие 503 — за ~1 мс; после запуска Rust прогноз 200 через 3,8 s | `e6-done` |
| **NFR-06** Автотесты | `Makefile`, `scripts/ci-local.sh`, `.github/workflows/ci.yml` | v1.1: Go 11 пакетов unit и 14 integration; Rust 35 тестов; Flutter 182; e2e 19; contract | `test`, `test-integration`, `test-e2e-docker`, `test-contract`, `lint` | PASS (`MVP_ACCEPTANCE.md` §6) | `82923c2` (p9-done), повторно — E7 |
| **NFR-07** Время отклика | `scripts/load_test.sh`, `scripts/load/scenarios.js` (k6 1.0.0) | сценарии A/B/C/D, 3 прогона по 60 s × 10 VU | `load-test` | p95: A 6,7–7,2 мс, B 4,9–5,7 мс, C 10,3–11,1 мс; ориентир «≤ 500 мс» выполнен (замер 2026-11-12) | `82923c2` (p9-done) |

Сборка таблицы из имён тестов: `grep -rn "func TestFR\|func TestNFR" services tests`. Префикс ID требования используют e2e-тесты (P8). Остальные тесты сопоставлены по пакету и сценарию.

## 2. Фактическая архитектура и её сопоставление с главой 2

| Глава 2 (план) | Факт | Совпадает |
|---|---|---|
| Flutter-клиент Android | Flutter 3.47.9 (Riverpod, go_router, dio, `flutter_secure_storage`); общается только с Go API | да |
| Go API — единственный публичный backend | Go 1.27.4, stdlib `net/http` (`ServeMux` с шаблонами методов), `pgx`; наружу опубликован только порт 8080 | да |
| Rust — stateless-сервис расчёта | Rust 1.99.1, axum, `rust_decimal`; без БД, токенов и PII; доступен только внутри сети Compose | да ([ADR-001](adr/001-service-boundary.md)) |
| PostgreSQL | 16.15-alpine; миграции golang-migrate v4.18.3 в отдельном job `db-migrate` | да |
| Docker Compose | `compose.yaml` (основной), `compose.test.yaml` (одноразовый, tmpfs) | да |
| Go → Rust, таймаут 2 s | HTTP/JSON `/internal/v1/calculate`, бюджет 2 s, dial 500 ms; при отказе → 503 только у прогнозов; с v1.1 — circuit breaker в Go (E6) | да, с дополнением |

**Уточнения модели данных относительно 10 сущностей главы 2 (§21 п.2).** Основные сущности реализованы таблицами: `users`, `goals`, `portfolios`, `virtual_transactions`, `instruments`, `positions`, `learning_modules`, `quiz_attempts`, `achievement_definitions`, `user_achievements`. Добавлены детализирующие таблицы:

- `quiz_questions`, `quiz_options`, `quiz_attempt_answers` — проверяемые задания; правильность варианта хранится только на сервере;
- `user_achievements.source_attempt_id` — попытка, выдавшая достижение (идемпотентный повтор возвращает тот же список);
- `learning_units`, `lesson_cards` (E1) — разделы курса и карточки урока;
- `learning_courses` (E5) — курсы, у каждого своя цепочка уроков и достижение за прохождение.

Таблица `learning_activity_days` и поля `users.time_zone*` (серия дней, E2) удалены миграцией `000004` (E4).

`instruments` и `positions` есть в схеме, но в MVP не используются: портфель показывает сумму виртуальных взносов (§5.4). Полная ER-спецификация — [`diagram-specs/ER_model.md`](diagram-specs/ER_model.md).

**Отклонения от плана**, все зафиксированы:

- пакет `internal/httpx` вместо `internal/http`;
- у `portfolios` нет сервисного слоя;
- доработки E1–E3 по заказу владельца: курс из 17 уроков, серия дней, новый дизайн. API и границы сервисов они не меняли;
- доработки E4–E6 (v1.1): серия дней удалена (§21 п.4, ADR-002), добавлены второй курс и circuit breaker. Границы сервисов не менялись, Rust не затронут.

Подробности — `ARCHITECTURE.md` §4–5.

**Расхождение с §21 п.4 снято.** Серия дней (E2) противоречила §21 п.4 мастер-плана («streaks … запрещены в MVP»). По решению владельца от 2026-11-16 она удалена в E4; в итоговой версии v1.1 серии нет.

## 3. Файлы кода по компонентам

Строки считались на коммите `57a34f0`, для v1.1 пересчитаны на `62b4871` (E6, 2026-11-18) командой `git ls-files <каталог> | grep -E '\.(go|rs|dart|sql|sh|yaml|js|json)$' | xargs cat | wc -l`.

| Компонент | Каталог | Файлов / строк | Роль |
|---|---|---|---|
| Go: точки входа | `services/api-go/cmd` | 4 / 932 | `api` (сервер), `coursegen` (проверка курса, генерация seed и ключей ответов для тестов) |
| Go: аутентификация | `internal/auth` | 10 / 853 | Argon2id, JWT, middleware, rate limit, регистрация и вход |
| Go: цели | `internal/goals` | 4 / 852 | CRUD целей, валидация, изоляция |
| Go: портфели и взносы | `internal/portfolios`, `internal/transactions` | 3 / 320, 9 / 1133 | агрегат портфеля, идемпотентный взнос, история |
| Go: прогнозы | `internal/projections`, `internal/calculation` | 7 / 894, 8 / 1178 | валидация и нормализация, HTTP-клиент к Rust, circuit breaker (E6), строгая сверка ответа |
| Go: обучение | `internal/learning`, `internal/achievements` | 14 / 2314, 2 / 263 | два курса, уроки, оценка попыток, прогресс, достижения |
| Go: общие | `internal/{httpx,apperr,money,config,repository,users,health,server,testutil}` | 26 / 2664 | HTTP-слой и ошибки, деньги в копейках, конфигурация, пользователи, health, маршрутизация |
| Rust | `services/calculation-rust/src`, `tests` | 7 / 845, 4 / 389 | API, валидация, расчёт на `rust_decimal`; golden, property и HTTP-тесты |
| Flutter: ядро | `mobile/lib/core` | 25 / 2108 | конфигурация, API-клиент, ошибки, деньги, хранилище токена, тема, общие виджеты, маршруты |
| Flutter: экраны | `mobile/lib/features/*` | 29 / 4686 | auth, dashboard, goals, portfolio, projection, learning (выбор курса), achievements, profile |
| Flutter: тесты | `mobile/test`, `mobile/integration_test` | 24 / 2875, 2 / 732 | unit, widget, доступность; сценарий на эмуляторе |
| БД | `db/migrations`, `db/content`, `db/scripts` | 10 / 327, 10 / 881, 3 / 187 | схема (5 миграций, up/down), два курса (JSON), миграции и проверки seed |
| Контракты | `contracts` | 26 / 2125 | OpenAPI публичного и внутреннего API, примеры, golden-fixture |
| Тесты чёрного ящика | `tests/e2e`, `tests/contract` | 6 / 1221, 1 / 157 | e2e по HTTP с остановкой Rust; сверка примеров со схемами |
| Скрипты | `scripts` | 11 / 851 | smoke, acceptance, нагрузка, проверка секретов, ci-local, сбор доказательств |

## 4. Ключевые технические решения

Подробно — в [`ARCHITECTURE.md`](ARCHITECTURE.md) §4 и [`SECURITY.md`](SECURITY.md).

- **Идемпотентность записи.**
  - Новая операция → 201, повтор того же запроса → 200 с тем же `id`, другое тело с тем же ключом → 409.
  - Механизм: одна транзакция, `INSERT … ON CONFLICT (user_id, idempotency_key) DO NOTHING`, затем сравнение SHA-256 `request_hash`.
  - Так работают взносы и попытки тестов.
- **Баланс в ответе на взнос** — текущий снимок `SUM` в той же транзакции. При повторе сумма может быть больше, если между повторами были другие взносы.
- **Политика 404.** Чужой ресурс неотличим от несуществующего. Владение проверяется до сравнения ключа идемпотентности. Невалидный UUID → 422.
- **Деньги.**
  - API: десятичные строки (`"1500.00"`).
  - Go: копейки `int64`.
  - SQL: `numeric(16,2)`.
  - Rust: `rust_decimal`.
  - Flutter: `String` и `Money`.
  - Прогноз, не помещающийся в 12 цифр целой части, → 422 `OUT_OF_RANGE`.
- **Пароли:** Argon2id, 64 МиБ, t = 2, p = 1, соль 16 байт. Параметры хранятся в хэше. Ошибка входа одинакова для неверного пароля и неизвестного e-mail.
- **JWT:** EdDSA (Ed25519) с E9.7, ранее HS256; TTL 15 мин, проверяются `iss` и `aud`, leeway 30 s. Закрытый ключ — только в `.env` и только у auth-service; шлюз и сервисы проверяют токен открытым ключом.
- **Rate limit** входа и регистрации (in-memory): 5 в минуту на «действие + IP + e-mail», 50 в минуту на «действие + IP»; превышение → 429 `RATE_LIMITED` с `Retry-After`.
- **Go → Rust:**
  - бюджет 2 s, dial 500 ms, повторов нет;
  - тайм-аут, отказ или 5xx → 503; неконтрактный ответ → 502;
  - Go сам проверяет ответ Rust (эхо, число точек, сумма взносов);
  - `/readyz` не зависит от Rust.
- **Оценку теста выполняет сервер:** `passed = score·100 ≥ total·PASS_PERCENT` (60 %). Ключи ответов не попадают в публичные ответы, это проверяется структурно и тестом.
- **Circuit breaker (v1.1).** После 5 отказов Rust подряд Go 5 s отвечает на прогнозы 503 сразу, не тратя 0,5 s на соединение; затем пропускает один пробный вызов. Состояние хранится в памяти процесса, переходы пишутся в лог без данных пользователя.
- **Курсы (v1.1).** Курс — отдельная сущность. Уроки открываются последовательно внутри своего курса, `display_order` сквозной. Достижение за курс задаётся полем `completion_achievement_code`.

## 5. Результаты

### 5.1. Тесты (2026-11-13, чистый клон `8e5f603`)

| Набор | Количество | Результат |
|---|---|---|
| Go unit (`-race`) | 12 пакетов | ok |
| Go integration (`-race`, PostgreSQL 16.15, живой Rust) | 16 пакетов | ok |
| Rust | 35 тестов (17 unit, 4 golden на 11 эталонных кейсов, 11 HTTP, 3 property) | ok |
| Flutter (unit, widget, доступность) | 188 | passed |
| e2e (HTTP, остановка и пауза Rust) | 19 | PASS |
| Сценарий приёмки §15, шаги 3–14 | 1 | ACCEPTANCE OK, 16 s |
| Сценарий на эмуляторе (UI ↔ реальный API) | 1 | All tests passed, 18 скриншотов (2026-11-13) |

### 5.2. Производительность

Замер 2026-11-12; методика и стенд — `performance/README.md`. Нагрузка — 10 VU, по 3 прогона × 60 s.

| Сценарий | p50, мс | p95, мс | p99, мс | RPS | Ошибок |
|---|---|---|---|---|---|
| A: `GET /goals` | 2,5–2,6 | 6,7–7,2 | 10,6–10,8 | 2903–3055 | 0 |
| B: `GET /portfolios/{id}` | 2,0–2,2 | 4,9–5,7 | 7,4–8,9 | 3449–3934 | 0 |
| C: `POST /projections` (Go → Rust) | 3,9–4,2 | 10,3–11,1 | 14,6–15,9 | 1930–2069 | 0 |
| D: прогноз при остановленном Rust | 502,6 | 508,2 | 512,6 | 20 | 503 — 100 % (ожидаемо) |
| D: `GET /goals` параллельно с отказом | 2,3 | 5,6 | 8,3 | 3469 | 0 |

Ориентир §13 «p95 ≤ 500 мс при 10 одновременных пользователях» выполнен на указанном стенде: ноутбук i7-8750H, 7,8 ГБ RAM, k6 на той же машине. На другом оборудовании результат нужно измерять заново.

### 5.3. Размеры артефактов

| Артефакт | Размер |
|---|---|
| Образ `calculation-rust` | 40,2 МБ (distroless) |
| Release-APK | 54,1 МБ |
| Debug-APK | 189,9 МБ |

Release-APK на этапе P9 весил 53,2 МБ.

## 6. Ограничения MVP

- Выход из аккаунта только на клиенте (токен удаляется). Выданный JWT действует до `exp` (15 мин). Серверной ревокации и refresh-token нет.
- Rate limit хранится в памяти процесса: сбрасывается при перезапуске и не делится между экземплярами.
- HTTPS в учебном стенде не настроен. Release-сборка принимает только `https://` и требует внешнего прокси. Для демонстрации используется debug-сборка на эмуляторе.
- Release-APK подписан debug-ключом Flutter и не предназначен для публикации.
- Инструменты и позиции портфеля не реализованы. Портфель — это сумма виртуальных взносов.
- Прогноз — детерминированный расчёт по фиксированной ставке, а не рыночная модель. Он сопровождается дисклеймером «не гарантия доходности».
- При остановленном Rust первые 5 прогнозов отвечают 503 примерно через 0,5 s, далее breaker отвечает за ~1 мс. Breaker свой у каждого экземпляра Go; нагрузочный тест в отказе Rust после E6 не повторялся (цифра 20 RPS в §5.2 — до E6).
- Удалённого CI нет: `make ci-local` повторяет `.github/workflows/ci.yml` локально.
- Все замеры сделаны на одной машине. Отдельного стенда и нагрузки по сети не было.
- Реальных пользователей и опытной эксплуатации в организации не было.
