# Безопасность MicroInvest Edu

> Модель угроз MVP, чек-лист мастер-плана §12 со ссылками на автоматические проверки (P8)
> и меры, реализованные по этапам. Как запускать проверки — `docs/TEST_REPORT.md`, раздел P8.

## Модель угроз MVP

**Активы:** учётные данные (email, пароль), access-токен, данные пользователя (цели, виртуальные взносы, прогресс), целостность учёта (сумма взносов, единственность операций и наград), правильные ответы учебных тестов, секреты стенда (`JWT_SECRET`, пароль БД).

**Границы доверия:**

```
[Flutter-клиент] --HTTPS (release) / HTTP (debug)--> [Go API :8080] --SQL--> [PostgreSQL]
                    недоверенная зона                       \--HTTP, внутр. сеть--> [Rust calc]
```

Клиент и всё, что он присылает (тело, заголовки, path, `Idempotency-Key`), — недоверенные. Go — единственная точка авторизации и владелец транзакций. Rust — stateless-вычислитель внутри сети Compose: не видит БД, токенов и PII, наружу не опубликован. PostgreSQL наружу не опубликован.

| Угроза (STRIDE) | Пример | Контрмера | Проверка |
|---|---|---|---|
| S — подмена личности | перебор пароля, поддельный/чужой JWT | Argon2id, rate limit, HS256 с проверкой `alg/iss/aud/exp` | `TestFR01_LoginRateLimit`, `TestNFR01_JWTRejected` |
| T — искажение данных | SQL injection, двойной взнос при повторе, гонка | параметризованные запросы, `UNIQUE (user_id, idempotency_key)` + `request_hash` | `TestNFR04_SQLInjection`, `TestNFR03_*` |
| R — отказ от операции | «взнос не делал» | неизменяемые `virtual_transactions` с `created_at`, `request_id` в логах | `TestNFR01_NoSecretsInLogs` (наличие `request_id`) |
| I — раскрытие | IDOR, `password_hash`/`is_correct` в ответе, токен в логах | владелец из `sub`, 404 для чужого, DTO без секретных полей, лог без тел/заголовков | `TestNFR02_*`, проверка каждого ответа в `client.do`, `TestNFR01_NoSecretsInLogs` |
| D — отказ в обслуживании | огромное тело, зависший Rust | лимит 64 KiB (413), тайм-аут 2 s к Rust, деградация только прогнозов | `TestNFR04_BodyTooLarge413`, `TestNFR05_RustTimeout` |
| E — повышение привилегий | `user_id` в теле, лишние поля | `DisallowUnknownFields`, `user_id` только из контекста | `TestNFR04_MalformedAndWrongTypes` (лишнее поле `user_id` → 422) |

Вне модели MVP: компрометация хоста/Docker, атаки на цепочку поставок зависимостей (частично — закреплённые версии), физический доступ к разблокированному устройству, TLS (терминатор — при реальном развёртывании).

## Чек-лист §12

Ссылки: e2e — `tests/e2e/*_test.go` (`make test-e2e`), Go — `services/api-go/internal/...`, Flutter — `mobile/test/...`.

| # | Требование | Статус | Автоматическая проверка |
|---|---|---|---|
| 1 | Пароли хешируются Argon2id, plaintext не сохраняется | ✅ | `auth/password_test.go` (`TestHashVerify`, `TestHashUsesUniqueSalt`); `server/auth_integration_test.go` `TestRegisterCreatesUserWithArgonHashAndOnePortfolio`; CHECK `users_password_hash_argon2id` в БД |
| 2 | Нет JWT secret, DB password, токенов в Git и APK | ✅ | `scripts/verify-no-secrets.sh` (Git, логи стендов, debug-APK) → exit 0; негативная проверка подложенным секретом → exit 1. Release-APK — P9 |
| 3 | Все защищённые маршруты требуют корректный Bearer | ✅ | `TestNFR01_JWTRejected` (нет токена/мусор → 401); `auth` `TestRequireAuth` |
| 4 | Проверяются `alg`, `iss`, `aud`, `exp`; ошибки токена → 401 | ✅ | `TestNFR01_JWTRejected`: пустая/чужая подпись, `alg=none`, `HS512`, истёкший, чужие `aud`/`iss`, без `exp`, подмена `sub`; `auth/jwt_test.go` `TestParseRejects` |
| 5 | SQL параметризованы, нет SQL injection | ✅ | `TestNFR04_SQLInjection` — инъекции в email/login/title/path, число таблиц и `users` неизменны, title сохранён как текст |
| 6 | Владелец из `sub`; IDOR двух пользователей | ✅ | `TestNFR02_ForeignResources404` (цель, PATCH, портфель, операции, взнос, прогноз по чужой `goal_id` → 404 без данных A); `scripts/acceptance.sh` шаг 14 |
| 7 | Rate limiting регистрации и входа | ✅ | `TestFR01_LoginRateLimit` (6-й → 429 + `Retry-After`); `auth/ratelimit_test.go` |
| 8 | Ввод валидируется и ограничен по размеру | ✅ | `TestNFR04_BodyTooLarge413`, `TestNFR04_MalformedAndWrongTypes` (16 случаев с `details.field`); `httpx` тесты |
| 9 | Rust недоступен с публичного порта (production-like) | ✅ | `TestNFR05_RustNotPublished`: `127.0.0.1:8081` отклоняет соединение; в `compose.yaml` у `calculation-rust` и `postgres` нет `ports` |
| 10 | Персональные данные не передаются Rust | ✅ | `calculation/client_test.go` (ровно 4 поля запроса); `projections_integration_test.go` («PII or token leaked to Rust»); Rust отклоняет неизвестные поля (`model.rs` `rejects_unknown_field_with_its_name`) |
| 11 | Пароли и токены не попадают в логи и ошибки | ✅ | `TestNFR01_NoSecretsInLogs` (пароли всех пользователей прогона, JWT, `$argon2id$`, `Authorization: Bearer`, секреты стенда); `httpx` `TestLoggingMiddlewareFieldsAndNoSecrets`; Flutter — токен только в `flutter_secure_storage` |
| 12 | Невозможна двойная регистрация взноса/награды | ✅ | `TestNFR03_TenConcurrentSameKey`, `TestNFR03_TimeoutThenRetrySameKey`, `TestNFR03_ConnectionDroppedAfterSend`, `TestFR08_RepeatLessonOneAchievement` |
| 13 | Нет наград за частоту взносов и доходность | ✅ | правила достижений — только за пройденные уроки, разделы и курс и серию дней обучения (`LESSONS_PASSED_COUNT`, `UNIT_COMPLETED`, `COURSE_COMPLETED`, `STREAK_DAYS` — день засчитывает только успешный тест; `internal/achievements`); `TestFR08_RepeatLessonOneAchievement` — баланс после 3 уроков 0.00 |
| 14 | В мобильном release HTTPS обязателен | ✅ (unit) | `mobile/test/core/app_config_test.dart` — http в release отклоняется; `usesCleartextTraffic=false`, cleartext только в debug-манифесте. Проверка собранного release-APK — P9 |
| 15 | Нет утечек правильных ответов | ✅ | проверка каждого ответа e2e на `is_correct`; `TestNFR02_NoSensitiveFields`; `smoke.sh`; Flutter — `quiz_test.dart` (FAIL без раскрытия ответов) |
| 16 | `.env`, том БД и debug-файлы исключены из Git | ✅ | `.gitignore`; `verify-no-secrets.sh` (`git ls-files --error-unmatch .env` → ошибка, нет `*.apk/*.jks/*.pem` в Git) |

### Негативные проверки §12 → тесты

| Проверка | Тест | Фактический результат (P8) |
|---|---|---|
| SQL injection в email/title/ID | `TestNFR04_SQLInjection` | 422/401/4xx, схема и `users` неизменны |
| Чужой UUID → 404 | `TestNFR02_ForeignResources404` | 404 без данных владельца |
| JWT: подпись, `exp`, `aud` | `TestNFR01_JWTRejected` | 11 вариантов → 401 `UNAUTHENTICATED` |
| Нет `Idempotency-Key` | `TestNFR03_MissingIdempotencyKey` | 4xx, 0 строк |
| Ключ + другое тело | `TestNFR03_SameKeyDifferentBody409` | 409, баланс 1500.00 |
| 10 конкурентных | `TestNFR03_TenConcurrentSameKey` | один 201, один UUID, 1 строка |
| Timeout после COMMIT | `TestNFR03_TimeoutThenRetrySameKey`, `TestNFR03_ConnectionDroppedAfterSend` | всегда ровно 1 строка; при разрыве до ответа сервер откатывает (повтор 201), при доставке — повтор 200 |
| Повтор урока | `TestFR08_RepeatLessonOneAchievement` | одно достижение |
| Лимит тела | `TestNFR04_BodyTooLarge413` | 413 `PAYLOAD_TOO_LARGE` |
| Неверный JSON / number | `TestNFR04_MalformedAndWrongTypes` | 400 / 422 с полем |
| Утечка `is_correct`/`password_hash` | все e2e (`client.do`) | не найдено |

## Реализовано (P3 — аутентификация)

| Мера | Где | Проверка |
|---|---|---|
| Пароли — Argon2id (PHC, m=65536 KiB, t=2, p=1, соль 16 байт), сравнение за постоянное время | `services/api-go/internal/auth/password.go` | `password_test.go`; CHECK `users_password_hash_argon2id` в БД |
| Одинаковый ответ 401 для неверного пароля и несуществующего email; для несуществующего email считается хэш против dummy-хэша (выравнивание времени) | `auth/service.go` | `TestLoginSameErrorForWrongPasswordAndUnknownEmail` |
| JWT HS256, только `HS256` (отсекает `alg=none`, подмену алгоритма), обязательны `exp`, `iat`, `iss`, `aud`, `jti`, `sub`=UUID; leeway 30 с | `auth/jwt.go` | `TestParseRejects` (15 негативных случаев) |
| `user_id` берётся только из `sub` проверенного токена (контекст), не из тела/query | `auth/middleware.go`, `httpx/context.go` | `TestRequireAuth`, неизвестные поля тела → 422 |
| Секрет JWT ≥ 32 байт, запрет примерного значения при `APP_ENV=prod`; неверный конфиг → exit 1 без вывода значений | `config/config.go` | `config_test.go`; запуск контейнера без `JWT_SECRET` → exit 1 |
| Rate limit login/register: 5/мин на `действие|ip|email`, 50/мин на `действие|ip`; `429 RATE_LIMITED` + `Retry-After` | `auth/ratelimit.go` | `TestRateLimiter*`, `TestLoginRateLimited` |
| Строгий JSON: `Content-Type`, запрет неизвестных полей, лимит тела 64 KiB (413), без хвоста после объекта | `httpx/json.go` | `httpx_test.go`, `TestRegisterValidation` |
| Ошибки без деталей реализации (SQL, стек) — только код, сообщение на русском и `request_id` | `httpx/errors.go`, `RecoverMiddleware` | `TestUnknownErrorHidesDetails`, `TestRecoverMiddleware` |
| Access-лог без тела, заголовков и query; путь — только шаблон маршрута | `httpx/middleware.go` | `TestLoggingMiddlewareFieldsAndNoSecrets`; `docker compose logs api-go` без пароля/токена |
| Контейнер: distroless non-root, read-only rootfs, `no-new-privileges`; наружу опубликован только API | `services/api-go/Dockerfile`, `compose.yaml` | `docker inspect` |

## Известные ограничения MVP

- **Logout.** Серверного эндпоинта нет: клиент удаляет токен. Выданный access-токен действует до `exp` (15 минут); ревокации и refresh-токена нет. Компенсация — короткий TTL.
- **X-Forwarded-For не используется.** IP для лимитера берётся из `r.RemoteAddr`. Доверенного обратного прокси перед API нет, поэтому заголовок `X-Forwarded-For` контролируется клиентом и не учитывается. При появлении прокси нужно доверять заголовку только от его адреса.
- **In-memory rate limiter.** Счётчики живут в памяти одного процесса и сбрасываются при перезапуске; при нескольких инстансах API нужен общий стор (например, Redis). Для учебного MVP с одним инстансом достаточно.
- **Лимит считает все попытки**, включая успешные (≤ 5 входов в минуту на пару ip+email) — для учебного приложения допустимо и проще для доказательства защиты от перебора.
- **HTTPS** в локальном стенде не терминируется (HTTP на `:8080`); для реального развёртывания нужен TLS-терминатор.
- **Окно «ответ потерян после COMMIT»** на быстром локальном стенде (< 5 мс на взнос) клиентским тайм-аутом почти не достигается; e2e подтверждают инвариант «ровно одна операция на ключ» для обоих наблюдаемых исходов (откат при разрыве и повтор после доставленного ответа), а сам случай «COMMIT выполнен, ответ потерян» детерминированно покрыт интеграционным тестом P4 `internal/transactions` `TestLostResponseRetry` (и `TestContributionCreateAndReplay`).
- **Секреты в образе/APK release** проверяются в P9 (сборка release); в P8 проверен debug-APK.
