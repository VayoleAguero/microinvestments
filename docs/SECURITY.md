# Безопасность MicroInvest Edu

> Документ дополняется по этапам. Полная модель угроз и чек-лист §12 со ссылками на тесты — в P8.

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
