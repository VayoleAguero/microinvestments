# P0 — Аудит исходного состояния и каркас репозитория

> **Мастер-план:** §0 (инструкция агенту), §2 (ADR-001), §3 (структура), §14 P0, §21.
> **Зависит от:** —  **Следующий этап:** [P1 — контракты и миграции](P1-contracts-migrations.md)
> **Где работать:** корень репозитория, `docs/`, `docs/adr/`.

---

## 1. Цель этапа

Получить контролируемую стартовую точку: Git-репозиторий, зафиксированные версии инструментов, список блокеров окружения, каркас документации и решение о границе Go/Rust (ADR-001). **Никакого кода сервисов на этом этапе.**

## 2. Известные особенности текущего окружения (проверено при создании инструкции)

| Факт | Последствие | Что сделать |
|---|---|---|
| Git-репозиторий **уже создан** (ветка `main`, начальный коммит: мастер-план + `docs/stages/`) | История ведётся с самого начала | Продолжать коммитами по разделу «Коммиты этапа»; при переносе каталога переносить вместе с `.git` |
| Путь `C:\Users\maxim\OneDrive\Рабочий стол\...` содержит **кириллицу и пробел** | Gradle/Flutter/Android SDK на Windows часто падают на не-ASCII путях; Docker bind-mount тоже капризен | Перенести рабочую копию в ASCII-путь, например `C:\dev\microinvest-edu` (минимум — каталог `mobile/`) |
| Каталог лежит в **OneDrive** | Синхронизация `target/`, `build/`, `.dart_tool/`, `node_modules/` тормозит и ломает блокировки файлов | Вынести репозиторий из OneDrive либо исключить эти каталоги из синхронизации |
| ОС — **Windows 11**, shell — PowerShell | `make`, `bash`, `jq` по умолчанию отсутствуют; `.sh`-скрипты из §10 не запустятся | Установить Git for Windows (Git Bash) или работать через WSL2; `make` — через `choco install make`/`scoop install make` либо WSL |

Решение (перенос/WSL) записать в `docs/IMPLEMENTATION_STATUS.md` → раздел «Окружение».

## 3. Пошаговые действия

### 3.1. Инвентаризация инструментов

Выполнить и **сохранить фактический вывод** (версия или «не найдено»):

```powershell
git --version
go version
rustc --version; cargo --version
docker version; docker compose version
flutter --version; flutter doctor -v
java -version
make --version
bash --version
jq --version
psql --version          # не обязателен: можно через docker exec
```

Таблица в `docs/IMPLEMENTATION_STATUS.md`:

| Инструмент | Требуемая версия | Фактически | Статус | Блокер / команда установки |
|---|---|---|---|---|
| Go | ≥ 1.22 (нужен `ServeMux` с методами) | … | OK/MISSING | `winget install GoLang.Go` |
| Rust | stable, фиксируется в `rust-toolchain.toml` | … | | `winget install Rustlang.Rustup` |
| Docker + Compose v2 | Compose ≥ 2.20 | … | | Docker Desktop (WSL2 backend) |
| Flutter | stable 3.x, фиксируется в P7 | … | | |
| Android SDK + эмулятор | API 34+ | … | | Android Studio |
| make / bash / jq | любые | … | | Git Bash / WSL |

Плюс: ОС, CPU, RAM, дата — эти данные понадобятся в §16 и `TEST_REPORT.md`.

### 3.2. Git

Репозиторий уже инициализирован. Проверить: `git log --oneline` (есть начальный коммит), `git config user.name` / `user.email` заданы.

Первым файлом этапа создать `.gitattributes` (критично на Windows — иначе `.sh` получат CRLF и упадут в контейнере):

```gitattributes
* text=auto eol=lf
*.bat text eol=crlf
*.ps1 text eol=crlf
*.png binary
*.jpg binary
*.apk binary
```

### 3.3. Файлы каркаса

| Файл | Содержание |
|---|---|
| `README.md` | Назначение (учебный симулятор, без реальных денег), архитектура одной схемой из §2, prerequisites, раздел «Быстрый старт» (пока помечен «будет доступно после P5»), ссылки на `docs/` |
| `AGENTS.md` | ≤ 40 строк: ссылка на мастер-план и `docs/stages/README.md`; обязательные команды (`make test`, `make lint`, `make smoke`); границы (Flutter→Go only, Rust stateless, деньги — строки); критерий «готово» из §0 |
| `.gitignore` | см. ниже |
| `.env.example` | см. ниже |
| `.editorconfig` | `root=true`; `[*] end_of_line=lf, insert_final_newline=true, charset=utf-8`; `[*.go] indent_style=tab`; `[*.{rs,dart,yaml,yml,sql,md}] indent_style=space, indent_size=2` (Rust — 4) |
| `docs/IMPLEMENTATION_STATUS.md` | таблица этапов P0–P10 (Статус / Дата / Ссылка на отчёт / Блокеры) + раздел «Окружение» + «Журнал применения ИИ» (§18, §21 п.6) |
| `docs/ARCHITECTURE.md` | схема из §2, таблица узлов, правила архитектуры; раздел «Отклонения от плана» (пока пуст) |
| `docs/adr/001-service-boundary.md` | см. 3.5 |

`.gitignore`:

```gitignore
.env
.env.*
!.env.example
# Go
services/api-go/bin/
*.test
coverage.out
# Rust
services/calculation-rust/target/
# Flutter
mobile/.dart_tool/
mobile/build/
mobile/.flutter-plugins*
mobile/android/local.properties
mobile/android/key.properties
*.jks
*.keystore
# IDE / OS
.idea/
.vscode/*
!.vscode/extensions.json
.DS_Store
Thumbs.db
# Артефакты
evidence/
docs/performance/raw/*.tmp
*.log
```

`.env.example` (только примерные значения!):

```dotenv
# PostgreSQL
POSTGRES_DB=microinvest
POSTGRES_USER=microinvest
POSTGRES_PASSWORD=change_me_dev_only
# Go API
API_ADDR=:8080
DATABASE_URL=postgres://microinvest:change_me_dev_only@postgres:5432/microinvest?sslmode=disable
JWT_SECRET=replace_with_at_least_32_random_bytes_base64
JWT_ISSUER=microinvest-edu
JWT_AUDIENCE=microinvest-mobile
JWT_TTL=15m
CALCULATION_URL=http://calculation-rust:8081
PASS_PERCENT=60
LOG_LEVEL=info
APP_ENV=dev
# Rust
CALC_BIND_ADDR=0.0.0.0:8081
RUST_LOG=info
```

### 3.4. Структура каталогов

Создавать **только** каталоги, в которые на этом этапе кладётся реальный файл (§3: «не создавать фиктивные пустые пакеты»). `services/`, `mobile/`, `db/` появятся в P1–P7.

### 3.5. ADR-001 — граница сервисов

`docs/adr/001-service-boundary.md`, разделы:

1. **Статус:** Accepted, дата.
2. **Контекст:** глава 2 ВКР фиксирует Flutter + Go + Rust + PostgreSQL; нужны детерминированные десятичные вычисления; учебный стенд должен подниматься одной командой.
3. **Рассмотренные альтернативы:** (а) Go-монолит с `shopspring/decimal`; (б) Go + Rust как отдельный процесс по HTTP; (в) Rust через FFI/cgo; (г) gRPC вместо HTTP.
4. **Решение:** (б). Rust — stateless, без БД и PII, только `POST /internal/v1/calculate`; Go — единственный публичный backend и владелец транзакций.
5. **Последствия:** + изоляция математики, golden-тесты на одном языке, отказ Rust не ломает запись; − второй процесс, сериализация, таймаут 2 с, дублирование валидации.
6. **Критерии пересмотра:** измеренная латентность Go→Rust > X мс p95; рост числа вычислительных функций; требование офлайн-расчёта на клиенте.

## 4. Проверка

```bash
git status                       # только ожидаемые файлы
git log --oneline                # коммиты P0.1–P0.3 и отчёт
```

Вручную: README открывается, в STATUS заполнена таблица окружения, ADR содержит все 6 разделов.

## Коммиты этапа

Этап небольшой, но делится на 3 смысловых коммита + отчёт (правила — §0.2 мастер-плана):

| # | Сообщение | Содержимое |
|---|---|---|
| 1 | `P0.1: служебные файлы репозитория` | `.gitattributes`, `.gitignore`, `.editorconfig`, `.env.example`; после коммита `git add --renormalize .` не должен ничего менять |
| 2 | `P0.2: README, AGENTS.md и аудит окружения` | `README.md`, `AGENTS.md`, `docs/IMPLEMENTATION_STATUS.md` (таблица инструментов, блокеры), `docs/ARCHITECTURE.md` |
| 3 | `P0.3: ADR-001 граница сервисов Go/Rust` | `docs/adr/001-service-boundary.md` |
| 4 | `P0: отчёт этапа` + тег `p0-done` | отчёт §19 в STATUS |

## 5. Definition of Done

- [ ] Коммиты P0.1–P0.3 и `P0: отчёт этапа` сделаны, тег `p0-done`, `git status` чист.
- [ ] Решён вопрос пути (ASCII, вне OneDrive) — либо записан как риск.
- [ ] `docs/IMPLEMENTATION_STATUS.md` содержит фактические версии и блокеры с командами установки.
- [ ] `README.md`, `AGENTS.md`, `.gitignore`, `.gitattributes`, `.env.example`, `.editorconfig` созданы.
- [ ] `docs/adr/001-service-boundary.md` описывает контекст, альтернативы, решение, последствия, критерии пересмотра.
- [ ] Отчёт по формату §19 добавлен в STATUS.

## 6. Чего не делать

- Не писать UI или сервисный код до контрактов (P1).
- Не коммитить `.env`, не класть реальные пароли даже в примеры.
- Не помечать отсутствующий инструмент как установленный.
