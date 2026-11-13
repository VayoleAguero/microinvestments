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
openssl rand -base64 48                                    # → JWT_SECRET в .env
# в .env заменить также POSTGRES_PASSWORD и тот же пароль в DATABASE_URL
make up                                                    # сборка, миграции, seed, запуск (--wait)
```

`make up` = `docker compose up --build -d --wait`: PostgreSQL → `db-migrate` (миграции + seed учебных модулей, идемпотентно) → Rust → Go API. Наружу опубликован только порт `8080` (Go API).

## 3. Проверка

```bash
make ps                                            # postgres, calculation-rust, api-go — healthy; db-migrate — exited (0)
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
| `Bind for 0.0.0.0:8080 failed: port is already allocated` | порт занят другим процессом | `netstat -ano \| findstr :8080` → остановить процесс, либо поменять левую часть `ports` в `compose.yaml` |
| `127.0.0.1:5432` занят (`make up-dev`) | локальный PostgreSQL | остановить службу PostgreSQL или не использовать `up-dev` |
| Flutter/Gradle падают со странными путями | кириллица/пробел в пути или OneDrive | клонировать в ASCII-путь вне OneDrive (`C:\dev\microinvest-edu`) |
| `bash\r: No such file or directory`, `set: pipefail\r` | CRLF в `.sh` после `git clone` на Windows | `git config core.autocrlf input` и пере-checkout, либо `dos2unix scripts/*.sh` |
| Эмулятор: `Connection refused` к `10.0.2.2:8080` | стенд не запущен / VPN / брандмауэр | `curl localhost:8080/readyz` на хосте; отключить VPN; разрешить Docker в брандмауэре |
| Приложение: «Нет соединения» на реальном телефоне | HTTP к IP, не указанному в debug-конфигурации | см. §4 (IP в `network_security_config_debug.xml` или `adb reverse`) |
| `An Application Control policy has blocked this file` | Windows Smart App Control блокирует свежесобранные `*.exe`/`*.test.exe` | повторить или использовать контейнерные цели (`make test-go`, `make test-integration`) |
| `readyz` → `calculation: down`, прогнозы 503 | Rust остановлен — это штатная деградация | `docker compose start calculation-rust`; взносы и обучение работают без Rust |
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
