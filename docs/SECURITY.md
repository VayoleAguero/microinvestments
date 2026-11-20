# Безопасность MicroInvest Edu

> Модель угроз MVP, чек-лист мастер-плана §12 со ссылками на автоматические проверки (P8)
> и меры, реализованные по этапам. Как запускать проверки — `docs/TEST_REPORT.md`, раздел P8.

## Модель угроз MVP

**Активы:** учётные данные (email, пароль), access-токен, данные пользователя (цели, виртуальные взносы, прогресс), целостность учёта (сумма взносов, единственность операций и наград), правильные ответы учебных тестов, секреты стенда (`JWT_PRIVATE_KEY` (до E9.7 — `JWT_SECRET`), ключи подписи сервисов, пароли ролей БД, пароль БД).

**Границы доверия:**

```
[Flutter-клиент] --HTTPS/HTTP--> [gateway :8080] --HMAC-подпись--> [auth | portfolio | projection | learning]
 недоверенная зона                 граница доверия     сеть services     |  своя роль БД      | только projection
                                                                         v                    v
                                                                   [PostgreSQL] (data)   [Rust calc] (calc)
```

Клиент и всё, что он присылает (тело, заголовки, path, `Idempotency-Key`, любые `X-Internal-*`, `X-Forwarded-For`), — недоверенные. Шлюз (E9) — единственная публичная точка входа: он отсекает неаутентифицированные запросы и подписывает доверенные. Микросервисы не доверяют сети: принимают только запросы с HMAC-подписью шлюза, повторно проверяют JWT и ходят в БД ролью с минимальными правами. Rust — stateless-вычислитель в изолированной сети `calc`: не видит БД, токенов и PII. PostgreSQL и микросервисы наружу не опубликованы.

| Угроза (STRIDE) | Пример | Контрмера | Проверка |
|---|---|---|---|
| S — подмена личности | перебор пароля, поддельный/чужой JWT | Argon2id, rate limit, EdDSA (Ed25519, E9.7) с проверкой `alg/iss/aud/exp` | `TestFR01_LoginRateLimit`, `TestNFR01_JWTRejected` |
| T — искажение данных | SQL injection, двойной взнос при повторе, гонка | параметризованные запросы, `UNIQUE (user_id, idempotency_key)` + `request_hash` | `TestNFR04_SQLInjection`, `TestNFR03_*` |
| R — отказ от операции | «взнос не делал» | неизменяемые `virtual_transactions` с `created_at`, `request_id` в логах | `TestNFR01_NoSecretsInLogs` (наличие `request_id`) |
| I — раскрытие | IDOR, `password_hash`/`is_correct` в ответе, токен в логах | владелец из `sub`, 404 для чужого, DTO без секретных полей, лог без тел/заголовков | `TestNFR02_*`, проверка каждого ответа в `client.do`, `TestNFR01_NoSecretsInLogs` |
| D — отказ в обслуживании | огромное тело, зависший Rust | лимит 64 KiB (413), тайм-аут 2 s к Rust, деградация только прогнозов | `TestNFR04_BodyTooLarge413`, `TestNFR05_RustTimeout` |
| E — повышение привилегий | `user_id` в теле, лишние поля | `DisallowUnknownFields`, `user_id` только из контекста | `TestNFR04_MalformedAndWrongTypes` (лишнее поле `user_id` → 422) |
| S/E — обход шлюза (E9) | вызов микросервиса из соседнего контейнера в обход JWT-проверки и лимитов | HMAC-SHA256 подпись шлюза с ключом на сервис, окно ±30 s → иначе 403 |
| T/S — повтор перехваченного внутреннего запроса (E9.6) | запись трафика в сети `services` и повторная отправка в окне подписи | одноразовый 128-битный nonce в подписи, сервис помнит nonce 60 s; кэш ≤ 200 000, при переполнении отказ | `svcauth` `TestReplayRejected`, `TestNonceRequiredAndUnique`, `TestNonceCacheBounded` |
| S/E — выпуск токенов скомпрометированным сервисом (E9.7) | взлом шлюза или learning-service и подпись JWT за любого пользователя | EdDSA: закрытый ключ только у auth-service, остальным — открытый | `TestVerifierCannotIssue`, `TestJWTKeysLeastPrivilege`, `TestE9_NetworkSegmentation`, `TestNFR01_JWTRejected` («HS256 открытым ключом») | `TestE9_DirectCallBypassingGatewayRejected`, `TestMicroserviceRejectsCallsBypassingGateway`, `svcauth` `TestRejected` |
| T — подмена запроса в пути (E9) | изменение тела, метода, пути, токена, ключа идемпотентности или IP клиента между шлюзом и сервисом | всё перечисленное входит в подпись | `svcauth` `TestRejected` (11 случаев) |
| S — подделка IP для обхода лимита (E9) | `X-Forwarded-For` / `X-Internal-Client-Ip` от клиента | шлюз удаляет `X-Internal-*`, IP — адрес соединения, передаётся только подписанным | `TestForwardSignsAndPassesClientIP`, `TestE9_ForgedInternalHeadersIgnored` |
| I/E — компрометация одного сервиса (E9) | чтение чужих таблиц, `password_hash`, удаление данных | роль БД на сервис (только свои таблицы, без DELETE/DDL), сети `data`/`calc`, секреты поимённо | `assert_service_roles.sql`, `TestE9_ServiceRolesLeastPrivilege`, `TestE9_NetworkSegmentation` |
| D — флуд и тяжёлые запросы (E9) | много запросов с одного IP, зависшие SQL | token bucket на IP в шлюзе (429), `statement_timeout`/`lock_timeout` 5 s, `CONNECTION LIMIT`, `pids_limit`/`mem_limit` | `TestRateLimitPerIP`, `TestE9_ServiceRolesLeastPrivilege` |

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
| 13 | Нет наград за частоту взносов и доходность | ✅ | правила достижений — только за пройденные уроки, разделы и курс (`LESSONS_PASSED_COUNT`, `UNIT_COMPLETED`, `COURSE_COMPLETED`; серия дней удалена в E4, ADR-002; `internal/achievements`); `TestFR08_RepeatLessonOneAchievement` — баланс после 3 уроков 0.00 |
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
| JWT EdDSA (Ed25519; до E9.7 — HS256), только `EdDSA` (отсекает `alg=none`, HS256 с открытым ключом в роли секрета и прочую подмену алгоритма), обязательны `exp`, `iat`, `iss`, `aud`, `jti`, `sub`=UUID; leeway 30 с | `auth/jwt.go` | `TestParseRejects` (15 негативных случаев) |
| `user_id` берётся только из `sub` проверенного токена (контекст), не из тела/query | `auth/middleware.go`, `httpx/context.go` | `TestRequireAuth`, неизвестные поля тела → 422 |
| Ключи JWT — base64 от 32 байт; закрытый (`JWT_PRIVATE_KEY`) допускается только у auth-service, открытый должен соответствовать закрытому; примерная пара из `.env.example` при `APP_ENV=prod` запрещена; неверный конфиг → exit 1 без вывода значений | `config/config.go`, `cmd/jwtkeygen` | `config_test.go` (`TestJWTKeysLeastPrivilege`, `TestLoadFailsFast`) |
| Rate limit login/register: 5/мин на `действие|ip|email`, 50/мин на `действие|ip`; `429 RATE_LIMITED` + `Retry-After` | `auth/ratelimit.go` | `TestRateLimiter*`, `TestLoginRateLimited` |
| Строгий JSON: `Content-Type`, запрет неизвестных полей, лимит тела 64 KiB (413), без хвоста после объекта | `httpx/json.go` | `httpx_test.go`, `TestRegisterValidation` |
| Ошибки без деталей реализации (SQL, стек) — только код, сообщение на русском и `request_id` | `httpx/errors.go`, `RecoverMiddleware` | `TestUnknownErrorHidesDetails`, `TestRecoverMiddleware` |
| Access-лог без тела, заголовков и query; путь — только шаблон маршрута | `httpx/middleware.go` | `TestLoggingMiddlewareFieldsAndNoSecrets`; `docker compose logs api-go` без пароля/токена |
| Контейнер: distroless non-root, read-only rootfs, `no-new-privileges`; наружу опубликован только API | `services/api-go/Dockerfile`, `compose.yaml` | `docker inspect` |

## Реализовано (E9 — микросервисы)

| Мера | Где | Проверка |
|---|---|---|
| Подпись «шлюз → сервис»: HMAC-SHA256 по `v2`, методу, пути с query, времени, одноразовому nonce (повтор → 403), IP клиента, `X-Request-ID`, SHA-256 `Authorization`, `Idempotency-Key`, SHA-256 тела; окно ±30 s; сравнение за постоянное время; отказ — 403 без деталей, причина в лог | `internal/svcauth` | `svcauth_test.go`, `TestMicroserviceRejectsCallsBypassingGateway`, `TestE9_DirectCallBypassingGatewayRejected` |
| Свой ключ у каждого сервиса (≥ 32 байт, разные, ≠ ключам JWT, не пример в prod); все ключи — только у шлюза; закрытый ключ JWT — только у auth-service | `config/config.go`, `compose.yaml` | `TestLoadServiceRequirements`, `TestE9_NetworkSegmentation` |
| JWT на шлюзе (ранний 401) и повторно в сервисе | `gateway.go`, `server/router.go` | `TestPrivateRouteWithoutTokenStopsAtGateway`, `TestNFR01_JWTRejected` |
| Лимит запросов на IP в шлюзе (token bucket 50/s, burst 100; 429 + `Retry-After`; не более 100 000 отслеживаемых адресов) | `gateway/ratelimit.go` | `TestRateLimitPerIP` |
| Гигиена границы: тело ≤ 64 КиБ до проксирования; отказ путям с `//`, `.`/`..`, `%2F`, `%2e` и нестандартным методам (TRACE); удаление `X-Internal-*` клиента; `X-Forwarded-For` не используется | `gateway.go` (`sanitize`, `forward`) | `TestBodyLimit`, `TestDirtyPathsAndMethodsRejected`, `TestForwardSignsAndPassesClientIP` |
| Заголовки ответа: дополнительно `Content-Security-Policy: default-src 'none'; frame-ancestors 'none'`, `Cross-Origin-Resource-Policy: same-origin`; без дублей при проксировании | `httpx/middleware.go`, `gateway.go` | `TestForwardSignsAndPassesClientIP` |
| Роли БД `svc_auth`, `svc_portfolio`, `svc_projection`, `svc_learning`: только свои таблицы, без DELETE/TRUNCATE/DDL; `svc_learning` видит в `users` лишь `id`; `statement_timeout`/`lock_timeout` 5 s, `idle_in_transaction_session_timeout` 10 s, `CONNECTION LIMIT 25`; права проверяются после каждой миграции | `db/scripts/service_roles.sql`, `assert_service_roles.sql` | db-migrate (падает при нарушении), `TestE9_ServiceRolesLeastPrivilege` |
| Сегментация сетей: `edge` (только шлюз), `services`, `data`, `calc` — internal; интернет (`egress`) — только у portfolio-service | `compose.yaml` | `TestE9_NetworkSegmentation`, `TestE9_DirectCallBypassingGatewayRejected` (Rust не виден из сети `data`) |
| Секреты поимённо, без `env_file`: сервис получает только свой пароль БД и свой ключ; Rust — ни одного секрета | `compose.yaml` | `TestE9_NetworkSegmentation` |
| Контейнеры Go и Rust: `cap_drop: ALL`, `read_only`, `no-new-privileges`, `pids_limit`, `mem_limit` | `compose.yaml` | `TestE9_NetworkSegmentation` |
| Логи: поле `service` в каждой строке; ключи подписи и пароли ролей не логируются | `internal/svcrun` | `TestNFR01_NoSecretsInLogs` (дополнен шаблонами ключей и паролей ролей) |

## Известные ограничения MVP

- **Утечка закрытого ключа JWT из auth-service** по-прежнему позволяет выпускать токены; ротация — новая пара `go run ./cmd/jwtkeygen` и перезапуск (все токены станут недействительны). Отзыва отдельных токенов нет.
- **Внутренний трафик без TLS (E9).** HTTP внутри изолированных сетей одного Docker-хоста; целостность и подлинность обеспечивает HMAC, конфиденциальность — изоляция сети. При разнесении по хостам нужен mTLS.
- **Logout.** Серверного эндпоинта нет: клиент удаляет токен. Выданный access-токен действует до `exp` (15 минут); ревокации и refresh-токена нет. Компенсация — короткий TTL.
- **X-Forwarded-For не используется.** Шлюз берёт IP из адреса TCP-соединения и передаёт его сервису только в подписанном заголовке (E9). Доверенного прокси перед шлюзом нет; при появлении TLS-терминатора нужно доверять его заголовку только от его адреса.
- **In-memory rate limiter.** Счётчики (вход — в auth-service, общий лимит — в шлюзе) живут в памяти процессов и сбрасываются при перезапуске; при нескольких репликах нужен общий стор (например, Redis). Для учебного MVP с одним экземпляром каждого сервиса достаточно.
- **Лимит считает все попытки**, включая успешные (≤ 5 входов в минуту на пару ip+email) — для учебного приложения допустимо и проще для доказательства защиты от перебора.
- **HTTPS** в локальном стенде не терминируется (HTTP на `:8080`); для реального развёртывания нужен TLS-терминатор.
- **Окно «ответ потерян после COMMIT»** на быстром локальном стенде (< 5 мс на взнос) клиентским тайм-аутом почти не достигается; e2e подтверждают инвариант «ровно одна операция на ключ» для обоих наблюдаемых исходов (откат при разрыве и повтор после доставленного ответа), а сам случай «COMMIT выполнен, ответ потерян» детерминированно покрыт интеграционным тестом P4 `internal/transactions` `TestLostResponseRetry` (и `TestContributionCreateAndReplay`).
- **Секреты в образе/APK release** проверяются в P9 (сборка release); в P8 проверен debug-APK.
