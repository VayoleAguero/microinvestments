# P3 — Go skeleton + аутентификация

> **Мастер-план:** §4.1, §4.3, §4.4 (auth), §6.1–6.2, §6.7 (health), §8.1–8.2, §8.5, §12, §14 P3.
> **Зависит от:** [P1](P1-contracts-migrations.md) (схема `users`/`portfolios`, OpenAPI auth)
> **Следующий этап:** [P4 — goals, portfolio, transactions](P4-goals-portfolio-transactions.md)
> **Где работать:** `services/api-go/`, сервис `api-go` в `compose.yaml`.

---

## 1. Цель этапа

Рабочий каркас публичного API: конфиг с проверкой при старте, роутер, middleware (request id, логи, recover, лимит тела, auth), единый формат ошибок, подключение к PostgreSQL, health/readiness, регистрация (пользователь + портфель в одной транзакции), вход, `GET /me`, JWT, Argon2id, rate limit.

## 2. Структура пакетов

```text
services/api-go/
├── go.mod                     # module microinvest/api ; go 1.22+ ; toolchain go1.2x.y
├── cmd/api/main.go            # wiring, graceful shutdown, подкоманда `healthcheck`
├── internal/
│   ├── config/config.go       # Load() (Config, error) — fail fast
│   ├── http/
│   │   ├── router.go          # http.NewServeMux + "POST /api/v1/auth/register" и т.д.
│   │   ├── middleware.go      # RequestID, Recover, Logging, Auth, SecurityHeaders
│   │   ├── json.go            # DecodeStrict, WriteJSON
│   │   └── errors.go          # APIError, WriteError, коды §4.3
│   ├── auth/
│   │   ├── password.go        # Argon2id PHC hash/verify
│   │   ├── jwt.go             # Issue / Parse
│   │   ├── ratelimit.go       # in-memory limiter
│   │   ├── service.go         # Register / Login
│   │   └── handler.go
│   ├── users/                 # GET /me
│   ├── repository/            # db.go (Open, Tx helper), users.go, portfolios.go
│   └── testutil/              # TestDB(t), NewTestServer(t), MustRegister(t)
└── Dockerfile
```

Зависимости (минимум):

| Пакет | Зачем |
|---|---|
| `github.com/jackc/pgx/v5` + `pgx/v5/stdlib` | драйвер для `database/sql` (§2) |
| `github.com/golang-jwt/jwt/v5` | JWT HS256 |
| `golang.org/x/crypto/argon2` | Argon2id (PHC-кодирование — своё, ~40 строк) |
| `github.com/google/uuid` | UUID v4 |
| `log/slog` (stdlib) | JSON-логи |
| `golang.org/x/time/rate` (опц.) | лимитер |

Роутер — stdlib `ServeMux` (Go ≥1.22, шаблоны `"GET /api/v1/goals/{id}"`, `r.PathValue("id")`). Сторонний роутер не нужен.

## 3. Конфиг (`internal/config`)

| ENV | Правило |
|---|---|
| `DATABASE_URL` | обязателен |
| `JWT_SECRET` | обязателен, ≥ 32 байт после декодирования; запрет значения из `.env.example` при `APP_ENV=prod` |
| `JWT_ISSUER`, `JWT_AUDIENCE` | обязательны |
| `JWT_TTL` | default `15m` |
| `API_ADDR` | default `:8080` |
| `CALCULATION_URL` | обязателен (используется в P5) |
| `ARGON2_MEMORY_KIB`, `ARGON2_TIME`, `ARGON2_THREADS` | default 65536 / 2 / 1; в тестах можно снизить |
| `RATE_LIMIT_AUTH_PER_MIN` | default 5 |

Ошибка конфига → лог без значений секретов + `os.Exit(1)`.

## 4. HTTP-слой

**Сервер:**

```go
srv := &http.Server{
    Addr: cfg.Addr, Handler: handler,
    ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second,
    WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second,
}
```

Graceful shutdown по SIGTERM: `srv.Shutdown(ctx 10s)`, затем `db.Close()`.

**Порядок middleware:** `RequestID → Recover → Logging → SecurityHeaders → mux`; `Auth` навешивается на защищённые маршруты.

- `RequestID`: принять `X-Request-ID`, если это валидный UUID, иначе сгенерировать; положить в `context`; вернуть в заголовке ответа.
- `Logging`: `slog` JSON — `request_id, method, route pattern (r.Pattern), status, duration_ms, user_id (если есть)`. **Без** тела, заголовка `Authorization`, query с секретами.
- `Recover`: panic → 500 `INTERNAL_ERROR` + лог стека (только в лог).

**`DecodeStrict(w, r, dst)`:**

```go
r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
dec := json.NewDecoder(r.Body)
dec.DisallowUnknownFields()
if err := dec.Decode(dst); err != nil { /* MaxBytesError → 413; иначе 422 */ }
if dec.More() { /* лишние данные после объекта → 422 */ }
```

Проверить `Content-Type: application/json` у write-запросов.

**Ошибки:** одна функция `WriteError(w, r, status, code, msg, details)`; тексты на русском; никакого `err.Error()` от SQL наружу.

## 5. Пароли — Argon2id

```go
salt := make([]byte, 16); rand.Read(salt)
key := argon2.IDKey([]byte(pw), salt, p.Time, p.MemoryKiB, p.Threads, 32)
// $argon2id$v=19$m=65536,t=2,p=1$<b64salt>$<b64key>   (RawStdEncoding)
```

Verify: распарсить PHC, пересчитать, `subtle.ConstantTimeCompare`. Валидация пароля: 10..128 символов (`utf8.RuneCountInString`), не только пробелы.

**Защита от перебора и enumeration:** при входе с несуществующим email всё равно вычислить хэш против заранее подготовленного «dummy hash», чтобы время ответа не выдавало существование аккаунта. Сообщение 401 одинаковое: «Неверный email или пароль».

## 6. JWT

```go
claims := jwt.RegisteredClaims{
    Subject: userID.String(), Issuer: cfg.Issuer, Audience: jwt.ClaimStrings{cfg.Audience},
    IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(now.Add(cfg.TTL)),
    ID: uuid.NewString(),
}
tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

parser := jwt.NewParser(
    jwt.WithValidMethods([]string{"HS256"}),   // отсекает alg=none и RS/HS-подмену
    jwt.WithIssuer(cfg.Issuer), jwt.WithAudience(cfg.Audience),
    jwt.WithExpirationRequired(), jwt.WithIssuedAt(), jwt.WithLeeway(30*time.Second),
)
```

`Auth` middleware: `Authorization: Bearer <tok>` → parse → `uuid.Parse(sub)` → `ctx` с `userID`. Любая ошибка → 401 `UNAUTHENTICATED` + `WWW-Authenticate: Bearer`. Пользовательский ID **только** из `ctx`, никогда из тела/query.

Logout — серверного эндпоинта нет (§6.2): в README и OpenAPI указать, что токен живёт до `exp`.

## 7. Регистрация / вход

**Register** (одна SQL-транзакция):

```sql
INSERT INTO users (email, password_hash) VALUES ($1, $2) RETURNING id, email;
INSERT INTO portfolios (user_id) VALUES ($1);
```

- email: `strings.TrimSpace` + `strings.ToLower`; `net/mail.ParseAddress` + проверка, что адрес без display name; длина ≤ 254.
- `23505` (`pgconn.PgError.Code == "23505"`) на `users_email_key` → `409 CONFLICT`.
- Хэш пароля считать **до** `BEGIN` (не держать транзакцию открытой 100 мс).
- Ответ `201` по §6.2.

**Login:** `SELECT id, password_hash FROM users WHERE email=$1` → verify → `200`.

**Rate limit:** ключ `ip + "|" + email` (и отдельно только `ip` с более высоким порогом), 5/мин, TTL-очистка горутиной. IP — из `r.RemoteAddr` (не доверять `X-Forwarded-For`, пока нет доверенного прокси — записать оговорку в SECURITY.md). Ответ `429 RATE_LIMITED` + `Retry-After`.

## 8. Health

- `GET /healthz` → `200 {"status":"ok"}` всегда, пока процесс жив.
- `GET /readyz` → `db.PingContext(1s)`; `200 {"status":"ready","components":{"postgres":"up"}}` или `503`. Состояние Rust **не** влияет на readiness (добавится в P5 как информационное поле).
- Подкоманда `api healthcheck` → HTTP GET на `127.0.0.1:8080/healthz`, exit 0/1 (для distroless).

## 9. Dockerfile и Compose

```dockerfile
FROM golang:1.2x-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/api /app/api
USER nonroot
EXPOSE 8080
ENTRYPOINT ["/app/api"]
```

```yaml
  api-go:
    build: ./services/api-go
    env_file: .env
    ports: ["8080:8080"]
    depends_on:
      db-migrate: { condition: service_completed_successfully }
    healthcheck:
      test: ["CMD", "/app/api", "healthcheck"]
      interval: 10s
      timeout: 3s
      retries: 5
```

## 10. Тесты

**Unit** (`go test ./internal/auth/...`):
- hash → verify OK; неверный пароль → false; два хэша одного пароля различаются (соль).
- пароль 9 / 129 символов / только пробелы → ошибка.
- JWT: валидный; истёкший; подпись другим секретом; `alg=none` (собрать токен вручную `base64(header{"alg":"none"}).base64(payload).`); `aud` другой; `iss` другой; `sub` не UUID → всё 401.
- email-нормализация: `"  Student@Example.ORG "` → `student@example.org`.
- лимитер: 6-й запрос за минуту → отказ.

**Integration** (build tag `integration`, `TEST_DATABASE_URL` на одноразовую БД из `compose.test.yaml`, см. P8; если переменная не задана — `t.Skip` **с явным сообщением**, а в отчёте писать «НЕ ЗАПУСКАЛОСЬ»):
- register → 201, в `users` хэш начинается с `$argon2id$`, у пользователя ровно 1 портфель.
- register того же email в другом регистре → 409.
- login неверный пароль и несуществующий email → одинаковые 401 и тело.
- `GET /me` без токена/с мусором → 401; с токеном → 200, нет `password_hash` в JSON.
- тело 65 KiB → 413; лишнее поле → 422.
- ответ на любую ошибку содержит `request_id`, совпадающий с заголовком.

```bash
cd services/api-go
gofmt -l .            # пусто
go vet ./...
go test ./...
go test -tags=integration -race ./...
```

## Коммиты этапа

Этап большой и security-критичный — по коммиту на подсистему; в каждом `gofmt -l .` пусто, `go vet ./...` и `go test ./...` → exit 0.

| # | Сообщение | Содержимое |
|---|---|---|
| 1 | `P3.1: каркас Go API и конфигурация` | `go.mod/go.sum`, `cmd/api/main.go` (таймауты, graceful shutdown), `internal/config` + тесты fail-fast |
| 2 | `P3.2: HTTP-слой: JSON, ошибки, middleware` | `internal/http/*` (request id, recover, logging, strict decode, 413) + тесты |
| 3 | `P3.3: подключение PostgreSQL и health/readiness` | `internal/repository/db.go`, `/healthz`, `/readyz`, подкоманда `healthcheck` |
| 4 | `P3.4: хэширование паролей Argon2id` | `internal/auth/password.go` + тесты |
| 5 | `P3.5: JWT и auth middleware` | `internal/auth/jwt.go`, middleware + негативные тесты (`alg=none`, aud, iss, exp, подпись) |
| 6 | `P3.6: register/login/me и rate limit` | `auth/service.go`, `handler.go`, `ratelimit.go`, `users/`, `testutil/` + integration-тесты (атомарность портфеля, 409, 401, 429) |
| 7 | `P3.7: Docker-образ Go API и compose` | `Dockerfile`, блок `api-go` |
| 8 | `P3: отчёт этапа` + тег `p3-done` | STATUS, TEST_REPORT, оговорки в `SECURITY.md` (logout, XFF) |

## 11. Definition of Done

- [ ] register/login/me работают через curl против Compose.
- [ ] В БД только Argon2id PHC-хэши; пароль и токен не встречаются в `docker compose logs api-go`.
- [ ] Все защищённые маршруты (пока `/me`) → 401 без токена; негативные JWT-тесты проходят.
- [ ] Регистрация атомарно создаёт портфель (проверено тестом с принудительной ошибкой второго INSERT — откат пользователя).
- [ ] 429 после 5 неудачных попыток входа.
- [ ] Старт без `JWT_SECRET` → процесс завершается с понятной ошибкой.
- [ ] `/healthz`, `/readyz` отвечают; `readyz` → 503 при остановленном postgres.
- [ ] `gofmt -l` пусто, `go vet` и `go test ./...` зелёные.

## 12. Типичные ошибки

- `jwt.Parse` без `WithValidMethods` → уязвимость к подмене алгоритма.
- Логирование `r.Body` или всего `r.Header`.
- Возврат `pgErr.Message` клиенту.
- Создание портфеля отдельным запросом после регистрации (неатомарно).
