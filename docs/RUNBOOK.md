# RUNBOOK — развёртывание и сопровождение стенда MicroInvest Edu

Учебный проект: реальных денег, платежей и брокеров нет. Стенд локальный (Docker Compose); публикация в интернет не предусмотрена.

## 1. Требования

| Инструмент | Версия (проверено) | Зачем |
|---|---|---|
| Docker Desktop (WSL2) / Docker Engine + Compose v2 | 29.9.3 / 5.7.0 | PostgreSQL, Go API, Rust |
| Git, bash (на Windows — Git Bash), GNU Make, jq, curl | Git 2.56 | клонирование, `make`, скрипты |
| Go | 1.27.4 (`go.mod`), необязательно | только `make test-e2e` на хосте; остальные Go-проверки — в контейнере `golang:1.27.4` |
| Rust | 1.99.1 (`rust-toolchain.toml`), необязательно | для разработки; `make test`/`make lint` запускают cargo в контейнере `rust:1.99.1-slim-bookworm` |
| Flutter / Dart | 3.47.9 / 3.13.7 (`pubspec.yaml`) | мобильный клиент |
| Android SDK + эмулятор, JDK 17 | API 35 (x86_64) | сборка и запуск APK |
| Node.js | не нужен | `make lint-contracts` запускает redocly в контейнере `node:22.12.0-alpine` |

Ресурсы: стенд (PostgreSQL + Go + Rust) занимает ~120 МБ RAM; эмулятор — 1,5–2 ГБ; сборка APK — до 2 ГБ (Gradle `-Xmx2g`). На машине с 8 ГБ RAM не запускайте сборку APK и нагрузочный тест одновременно с эмулятором.

## 2. Первый запуск

```bash
git clone <url> microinvestments && cd microinvestments   # Windows: ASCII-путь вне OneDrive
cp .env.example .env
(cd services/api-go && go run ./cmd/jwtkeygen)              # → JWT_PRIVATE_KEY и JWT_PUBLIC_KEY в .env
# в .env заменить также POSTGRES_PASSWORD, DB_PASSWORD_* (openssl rand -hex 24) и *_SERVICE_KEY (openssl rand -hex 32)
make up                                                    # сборка, миграции, seed, запуск (--wait)
```

`make up` = `docker compose up --build -d --wait`: PostgreSQL → `db-migrate` (миграции + seed учебных модулей, идемпотентно) → Rust → Go API. Наружу опубликован только порт `8080` (Go API).

## 3. Проверка

```bash
make ps                                            # postgres, calculation-rust, gateway и 4 Go-сервиса — healthy; db-migrate — exited (0)
curl -s http://localhost:8080/readyz               # {"components":{"calculation":"up","postgres":"up"},"status":"ready"}
make smoke-up                                     # регистрация → цель → взнос → прогноз → урок (localhost:8080)
```

`make smoke` без переменной проверяет тестовый стенд (`127.0.0.1:18080`, см. §7).

## 4. Мобильный клиент

Эмулятор Android (хост доступен как `10.0.2.2`; HTTP разрешён только debug-сборке и только для `10.0.2.2`/`localhost`/`127.0.0.1`):

```bash
cd mobile
flutter run -d emulator-5554 --dart-define=API_BASE_URL=http://10.0.2.2:8080
# или APK:
flutter build apk --debug --dart-define=API_BASE_URL=http://10.0.2.2:8080
adb install -r build/app/outputs/flutter-apk/app-debug.apk
```

Телефон в той же сети: добавить IP ПК в `mobile/android/app/src/debug/res/xml/network_security_config_debug.xml`, открыть порт 8080 в брандмауэре Windows (только частная сеть) и собрать с `API_BASE_URL=http://<IP ПК>:8080`. Вариант без правки конфигурации: `adb reverse tcp:8080 tcp:8080` и `API_BASE_URL=http://127.0.0.1:8080`.

Release-сборка принимает только `https://` (`AppConfig.parseBaseUrl` бросает исключение на `http://`; в release-манифесте cleartext запрещён) — для неё нужен HTTPS-прокси перед Go API. В учебном стенде демонстрируется debug-сборка.

Проверка release-сборки (без подключения к стенду):

```bash
cd mobile
flutter build apk --release --dart-define=API_BASE_URL=https://api.example.invalid
grep -o 'usesCleartextTraffic="[a-z]*"' build/app/intermediates/merged_manifests/release/processReleaseManifest/AndroidManifest.xml   # → "false"
cd .. && bash scripts/verify-no-secrets.sh      # APK без секретов
```

Release подписывается debug-ключом Flutter (учебная сборка, не для публикации). Production-ключей (`*.jks`, `key.properties`) в репозитории нет и быть не должно.

Полный сценарий на эмуляторе со скриншотами — `docs/TEST_REPORT.md` → P7.

## 5. Типичные проблемы

| Симптом | Причина | Решение |
|---|---|---|
| «Данные биржи временно недоступны», `GET /investment-ideas/purchase` → 503 `MARKET_DATA_UNAVAILABLE` | MOEX ISS недоступна более 24 часов (или с самого запуска), либо `MARKET_DATA_URL=off` | проверить `curl -s "https://iss.moex.com/iss/engines/stock/markets/shares/boards/TQBR/securities.json?iss.meta=off&securities=SBER" \| head -c 200`; проверить `MARKET_DATA_URL` в `.env`. Остальной API, включая модельный план `/investment-ideas`, работает без биржи |
| ПК тормозит при запуске эмулятора | эмулятор и Gradle вместе занимают 4–5 ГБ RAM | `bash run.sh phone-lite`: телефон по USB, без эмулятора, с AOT-сборкой |
| `Bind for 0.0.0.0:8080 failed: port is already allocated` | порт занят другим процессом | `netstat -ano \| findstr :8080` → остановить процесс, либо поменять левую часть `ports` в `compose.yaml` |
| `127.0.0.1:5432` занят (`make up-dev`) | локальный PostgreSQL | остановить службу PostgreSQL или не использовать `up-dev` |
| Flutter/Gradle падают со странными путями | кириллица/пробел в пути или OneDrive | клонировать в ASCII-путь вне OneDrive (`C:\dev\microinvest-edu`) |
| `bash\r: No such file or directory`, `set: pipefail\r` | CRLF в `.sh` после `git clone` на Windows | `git config core.autocrlf input` и пере-checkout, либо `dos2unix scripts/*.sh` |
| Эмулятор: `Connection refused` к `10.0.2.2:8080` | стенд не запущен / VPN / брандмауэр | `curl localhost:8080/readyz` на хосте; отключить VPN; разрешить Docker в брандмауэре |
| Приложение: «Нет соединения» на реальном телефоне | HTTP к IP, не указанному в debug-конфигурации | см. §4 (IP в `network_security_config_debug.xml` или `adb reverse`) |
| `An Application Control policy has blocked this file` | Windows Smart App Control блокирует свежесобранные `*.exe`/`*.test.exe` | повторить или использовать контейнерные цели (`make test-go`, `make test-integration`) |
| `readyz` → `calculation: down`, прогнозы 503 | Rust остановлен — это штатная деградация | `docker compose start calculation-rust`; взносы и обучение работают без Rust |
| прогнозы 503 мгновенно, в логах Go `level=WARN msg=calculation_circuit state=open` | circuit breaker (E6): 5 отказов Rust подряд — 5 s прогнозы отвечают 503 сразу, без ожидания тайм-аута | поднять Rust; не позже чем через 5 s breaker пропустит пробный вызов и при успехе закроется (`state=half_open` → `state=closed`); перезапуск Go не нужен |
| Сборка APK: `TimeoutException`, `Gradle daemon disappeared` | не хватает RAM | закрыть эмулятор/браузер, `./gradlew --stop`, повторить |
| Приложение на эмуляторе: «Нет связи с сервером» при первом входе, в логе Go `auth/login` `status:200`, `duration_ms` ≈ 10 000 | на 8 ГБ RAM с запущенным эмулятором память WSL уходит в swap; Argon2id (64 МиБ на хеш) подкачивается дольше `receiveTimeout` клиента (10 с) | повторить вход (дальше 0,2–0,6 с); закрыть лишние программы; эмулятор — с `-memory 1536` |
| `docker ps`/`docker info` не отвечают, процессы `docker run` висят | завис Docker Desktop (замечено во время долгого нагрузочного теста) | завершить зависшие `docker.exe`, выйти из Docker Desktop, `wsl --shutdown`, запустить Docker Desktop заново; тестовый стенд (`tmpfs`) пересоздать `make test-stand`, том `pgdata` основного стенда сохраняется |

## 6. Остановка, логи, бэкап

```bash
make logs                     # последние 200 строк Go и Rust (без паролей и токенов)
make down                     # остановка; данные в томе pgdata сохраняются
make up                       # повторный запуск с теми же данными

# бэкап и восстановление (имя пользователя/БД — из .env)
docker compose exec -T postgres pg_dump -U microinvest -d microinvest -Fc > backup_$(date +%F).dump
docker compose exec -T postgres pg_restore -U microinvest -d microinvest --clean --if-exists < backup_YYYY-MM-DD.dump

make destroy-volumes CONFIRM=yes   # удалить том со всеми данными (необратимо)
```

Дампы содержат e-mail и хеши паролей — не коммитить (`*.dump` в `.gitignore`), хранить локально.

## 7. Тестовый стенд и проверки

```bash
make test-stand        # отдельный проект microinvest-test: БД на tmpfs, API 127.0.0.1:18080
make smoke             # ≤ 30 с
make acceptance        # сценарий приёмки §15 (останавливает Rust тестового стенда и перезапускает Go)
make test-e2e-docker   # 19 сценариев безопасности, идемпотентности и отказов (в контейнере; make test-e2e — на хосте, нужен Go)
make test-integration  # Go integration + -race в контейнере
make load-test         # нагрузочный тест ≈ 14 мин → docs/performance/
make reset-test-db     # удалить тестовый стенд (только проект microinvest-test, БД *_test)
make ci-local          # все job'ы .github/workflows/ci.yml локально
```

Тестовый стенд никогда не трогает основной (`microinvest`): скрипты проверяют имя проекта и БД.

## 8. Шпаргалка для демонстрации (§15)

Ориентир — 15–20 минут. Чистая БД для показа нужна только на демо-стенде; удаление тома необратимо и требует явного подтверждения: `make destroy-volumes CONFIRM=yes && make up`.

```bash
# шаг 1
make up && make ps

# подготовка для шагов 7, 12–14 (Git Bash; после регистрации в приложении — вход тем же e-mail)
API=http://localhost:8080
TOKEN=$(curl -s -H 'Content-Type: application/json' -d '{"email":"<e-mail>","password":"<пароль>"}' \
  $API/api/v1/auth/login | jq -r .access_token)
PID=$(curl -s -H "Authorization: Bearer $TOKEN" $API/api/v1/portfolios | jq -r '.items[0].id')

# шаг 7 — один и тот же Idempotency-Key дважды: 201, затем 200 с тем же id; в истории +1 операция, не +2
KEY=$(cat /proc/sys/kernel/random/uuid 2>/dev/null || powershell -NoProfile -c "[guid]::NewGuid().ToString()" | tr -d '\r')
for i in 1 2; do curl -s -o /dev/null -w '%{http_code}\n' -H "Authorization: Bearer $TOKEN" \
  -H "Idempotency-Key: $KEY" -H 'Content-Type: application/json' \
  -d '{"amount":"1500.00","operation_type":"CONTRIBUTION"}' $API/api/v1/portfolios/$PID/transactions; done

# шаг 12 — Rust остановлен: прогноз в приложении → «Расчёт временно недоступен», портфель и уроки работают
docker compose stop calculation-rust
curl -s $API/readyz          # calculation: down, status ready

# шаг 13 — Rust запущен, Go перезапущен, данные на месте
docker compose start calculation-rust && docker compose restart projection-service
curl -s -H "Authorization: Bearer $TOKEN" $API/api/v1/portfolios/$PID | jq .total_contributed

# шаг 14 — второй пользователь не видит портфель первого: 404
T2=$(curl -s -H 'Content-Type: application/json' -d "{\"email\":\"demo2+$RANDOM@example.org\",\"password\":\"Second_User_2026\"}" \
  $API/api/v1/auth/register | jq -r .access_token)
curl -s -w '\n%{http_code}\n' -H "Authorization: Bearer $T2" $API/api/v1/portfolios/$PID

# шаг 15
make test-integration && make test-e2e-docker && make acceptance
```

Тот же сценарий без UI целиком — `make test-stand && make acceptance` (шаги 3–14, ~16 s).
