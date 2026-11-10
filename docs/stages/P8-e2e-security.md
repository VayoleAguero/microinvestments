# P8 — E2E, безопасность, fault injection

> **Мастер-план:** §8.5, §10.2–10.3 (make-цели, smoke), §12 (чек-лист и негативные проверки), §13 (матрица FR/NFR), §14 P8.
> **Зависит от:** backend [P3](P3-go-auth.md)–[P6](P6-learning-achievements.md); клиент [P7](P7-flutter.md) — для мобильного E2E
> **Следующий этап:** [P9 — CI/CD, измерения, релиз](P9-ci-perf-release.md)
> **Где работать:** `compose.test.yaml`, `scripts/`, `tests/e2e/` (или `services/api-go/e2e/`), `Makefile`, `docs/TEST_REPORT.md`, `docs/SECURITY.md`.

---

## 1. Цель этапа

Превратить все обязательные проверки §12 и §13 в **автоматические, повторяемые** тесты против поднятого в Docker стенда с одноразовой БД; найти и исправить дефекты; зафиксировать фактические результаты.

## 2. Артефакты

| Файл | Назначение |
|---|---|
| `compose.test.yaml` | отдельный проект `microinvest-test`: postgres на `tmpfs`, свой порт API (например `18080`), те же образы |
| `scripts/smoke.sh` | быстрый happy-path §10.3 (≤ 30 с) |
| `scripts/acceptance.sh` | полный сценарий §15 шаги 3–14 без UI |
| `tests/e2e/` (Go, build tag `e2e`) | чёрный ящик по HTTP: безопасность, гонки, отказы |
| `scripts/verify-no-secrets.sh` | поиск секретов в репозитории и логах |
| `Makefile` | `smoke`, `test`, `test-integration`, `test-e2e`, `reset-test-db`, `lint` |
| `docs/TEST_REPORT.md` | команды, дата, окружение, exit codes, выдержки вывода |
| `docs/SECURITY.md` | модель угроз MVP, чек-лист §12 со ссылками на тесты, известные ограничения (logout, in-memory limiter, XFF) |

Почему e2e на Go, а не только bash: конкурентные запросы, точный контроль таймингов и разбор JSON надёжнее и работают одинаково на Windows/Linux. Bash остаётся для smoke/acceptance (требование §10).

## 3. `compose.test.yaml`

```yaml
name: microinvest-test
services:
  postgres:
    image: postgres:16-alpine           # та же версия, что в compose.yaml
    environment: { POSTGRES_DB: microinvest_test, POSTGRES_USER: test, POSTGRES_PASSWORD: test_only_pw }
    tmpfs: [/var/lib/postgresql/data]   # БД исчезает при down — это и есть «disposable»
    ports: ["127.0.0.1:15432:5432"]     # для go test -tags=integration
    healthcheck: { test: ["CMD-SHELL","pg_isready -U test -d microinvest_test"], interval: 3s, retries: 30 }
  db-migrate: { ... DATABASE_URL на microinvest_test ... }
  calculation-rust: { build: ./services/calculation-rust }
  api-go:
    build: ./services/api-go
    environment:
      DATABASE_URL: postgres://test:test_only_pw@postgres:5432/microinvest_test?sslmode=disable
      JWT_SECRET: e2e_only_secret_32_bytes_minimum__
      RATE_LIMIT_AUTH_PER_MIN: "5"
      ...
    ports: ["127.0.0.1:18080:8080"]
```

`make reset-test-db` — **только** `docker compose -p microinvest-test -f compose.test.yaml down -v`; в скрипте защита: проверить, что `-p` равен `microinvest-test` и имя БД оканчивается на `_test`, иначе exit 1.

## 4. `scripts/smoke.sh` (каркас)

```bash
#!/usr/bin/env bash
set -euo pipefail
BASE="${API_BASE_URL:-http://localhost:8080}"
EMAIL="smoke+$(date +%s)$RANDOM@example.org"
PASS="Smoke_Test_Pass_$RANDOM"
req() { # method path [body] [extra headers...] -> печатает body, проверяет код через $EXPECT
  ...; code=$(curl -sS -o "$tmp" -w '%{http_code}' ...); [[ "$code" == "$EXPECT" ]] || { echo "FAIL $1 $2: $code"; cat "$tmp"; exit 1; }
}
EXPECT=200 req GET /healthz
EXPECT=200 req GET /readyz
EXPECT=201 req POST /api/v1/auth/register "{\"email\":\"$EMAIL\",\"password\":\"$PASS\"}"
TOKEN=$(jq -r .access_token "$tmp")
# me → portfolios → goal → contribution (+ повтор тем же ключом = 200, тот же id) → projection → modules → attempt → achievements
echo "SMOKE OK"
```

Требования: `jq` обязателен (проверить в начале), UUID ключа — `uuidgen` или `cat /proc/sys/kernel/random/uuid`, или `python -c`. Не печатать токен/пароль. В Git Bash на Windows — проверить запуск.

## 5. E2E-сценарии (`tests/e2e`) — соответствие §12

| # | Проверка §12 | Тест | Ожидание |
|---|---|---|---|
| 1 | SQL injection в email/title/ID | `' OR 1=1--`, `x'); DROP TABLE users;--` в полях и path | 4xx или сохранено как текст; `\dt` неизменен; `count(users)` ожидаемый |
| 2 | Чужие ресурсы | A и B: B → goal/portfolio/transactions/attempt A | 404, тела без данных A |
| 3 | JWT | пустая подпись, чужой секрет, `alg=none`, истёкший (TTL=1s в тестовом env или ручной токен), чужой `aud`/`iss` | 401 |
| 4 | Нет `Idempotency-Key` | POST transaction/attempt | 4xx, строк 0 |
| 5 | Тот же ключ + другое тело | 2 запроса | 409, баланс прежний |
| 6 | 10 конкурентных | `sync.WaitGroup`, один ключ | одна операция, один UUID |
| 7 | «Timeout после COMMIT» | клиент с `Timeout` 1 мс на первом POST (ответ теряется), затем повтор тем же ключом | ровно 1 строка, повтор 200 (или 201, если первый не дошёл — тест принимает оба, но строк всегда 1) |
| 8 | Повтор урока | сдать модуль дважды, разные ключи | одно достижение |
| 9 | Превышение тела | 70 KiB JSON | 413 |
| 10 | Неверный JSON / number вместо строки | `{"amount":1500}`, `{"amount":"1500"` | 422/400 по контракту |
| 11 | Утечки | обход всех ответов теста на ключи `password_hash`, `is_correct` | отсутствуют |
| 12 | Rate limit | 6 логинов подряд | 6-й → 429 + `Retry-After` |
| 13 | Отказ Rust | `docker compose -p microinvest-test stop calculation-rust` (из теста через `os/exec` или отдельный шаг Makefile) | projections 503 ≤ ~2 s; goals/transactions/learning 200/201 |
| 14 | Rust timeout | `docker compose pause calculation-rust` | 503 за ~2 s |
| 15 | Malformed Rust | покрыт unit-тестом P5 (фейковый сервер) — сослаться в отчёте | 502 |
| 16 | Rust недоступен с хоста | `curl localhost:8081` с хоста | connection refused |
| 17 | Логи | `docker compose logs api-go calculation-rust` после всех тестов | нет пароля из теста, нет `eyJ` (JWT), нет `$argon2id$` |
| 18 | Персистентность | `docker compose restart api-go` → данные пользователя на месте | 200 с прежними данными |

Каждый тест в имени содержит ID требования из §13 (`TestNFR03_ConcurrentSameKey`), чтобы в P10 построить трассировку.

## 6. `scripts/verify-no-secrets.sh`

- `gitleaks detect --no-git -v` через docker-образ (версия закреплена), либо grep по паттернам: `JWT_SECRET=`, `POSTGRES_PASSWORD=` с непримерными значениями, `-----BEGIN .* PRIVATE KEY-----`, `eyJ[A-Za-z0-9_-]{10,}\.` в tracked-файлах.
- Проверить, что `.env` не tracked: `git ls-files --error-unmatch .env` должен завершаться ошибкой.
- Проверить APK (после P9): `unzip -p app-debug.apk | strings | grep -E 'JWT_SECRET|POSTGRES_PASSWORD'` → пусто.

## 7. Makefile (фрагмент)

```make
COMPOSE_TEST = docker compose -p microinvest-test -f compose.test.yaml
test-integration:
	$(COMPOSE_TEST) up -d --build --wait postgres db-migrate
	cd services/api-go && TEST_DATABASE_URL=postgres://test:test_only_pw@127.0.0.1:15432/microinvest_test?sslmode=disable \
	  go test -tags=integration -race -count=1 ./...
test-e2e:
	$(COMPOSE_TEST) up -d --build --wait
	cd tests/e2e && E2E_BASE_URL=http://127.0.0.1:18080 COMPOSE_PROJECT=microinvest-test go test -tags=e2e -count=1 -v ./...
smoke:
	bash scripts/smoke.sh
reset-test-db:
	bash scripts/reset-test-db.sh   # с защитой из п.3
```

Для Windows без `make` — продублировать ключевые цели в `scripts/*.ps1` либо явно требовать Git Bash/WSL (записать в README).

## 8. Отчётность (`docs/TEST_REPORT.md`)

Для каждого прогона:

```markdown
## Прогон 2026-11-xx, P8
Окружение: Windows 11 / WSL2 Ubuntu 24.04, Docker 27.x, Go 1.2x, Rust 1.8x, PostgreSQL 16.x
| Команда | Exit | Итог |
|---|---|---|
| make test-integration | 0 | 87 passed |
| make test-e2e | 1 | TestNFR05_RustTimeout: 503 через 2.41 s (> 2.3) → дефект #3 |
```

Найденные дефекты — список с серьёзностью и статусом исправления. **Никаких выдуманных PASS**; не запускалось — «НЕ ЗАПУСКАЛОСЬ» + причина.

## Коммиты этапа

Тесты и исправления найденных дефектов **не смешивать**: каждый дефект — отдельный коммит `fix(P<n>): …` с регрессионным тестом.

| # | Сообщение | Содержимое |
|---|---|---|
| 1 | `P8.1: тестовый стенд compose.test и цели Makefile` | `compose.test.yaml`, `scripts/reset-test-db.sh` (с защитой), цели `test-integration`, `test-e2e`, `reset-test-db` |
| 2 | `P8.2: smoke-сценарий` | `scripts/smoke.sh`, цель `smoke` |
| 3 | `P8.3: e2e — аутентификация, JWT и изоляция пользователей` | `tests/e2e` (сценарии #1–3, #12) |
| 4 | `P8.4: e2e — идемпотентность и конкурентность` | сценарии #4–8 |
| 5 | `P8.5: e2e — отказ и таймаут расчётного сервиса` | сценарии #13–16 |
| 6 | `P8.6: e2e — лимиты, утечки, логи и проверка секретов` | сценарии #9–11, #17–18, `scripts/verify-no-secrets.sh` |
| 7 | `P8.7: сценарий приёмки` | `scripts/acceptance.sh` |
| … | `fix(P4): …`, `fix(P6): …` | по одному на каждый найденный дефект |
| 8 | `P8.8: модель угроз и чек-лист безопасности` | `docs/SECURITY.md` |
| 9 | `P8: отчёт этапа` + тег `p8-done` | STATUS, TEST_REPORT со списком дефектов |

## 9. Definition of Done

- [ ] `make smoke`, `make test-integration`, `make test-e2e` воспроизводимо проходят на чистом тестовом стенде.
- [ ] Все 18 сценариев п.5 автоматизированы (или обоснованно сведены к unit-тесту с ссылкой).
- [ ] `docs/SECURITY.md` — чек-лист §12 с отметкой и ссылкой на тест для каждого пункта.
- [ ] `verify-no-secrets.sh` → exit 0; в логах нет секретов.
- [ ] Найденные дефекты исправлены либо явно перечислены как остаточные риски.
- [ ] `TEST_REPORT.md` заполнен фактическими данными.

## 10. Чего не делать

- Запускать e2e против основной (dev) БД.
- Печатать токены/пароли в выводе скриптов (`set -x` в smoke — запрещён).
- Ослаблять проверку, чтобы тест «позеленел»; вместо этого — дефект в отчёт.
