# MicroInvest Edu

> **Учебный симулятор. Все операции и суммы виртуальные. Расчёты не гарантируют будущую доходность.**
> Никаких реальных денег, брокерских поручений, банковских интеграций и биржевой торговли.

Образовательный мобильный MVP микроинвестирования с геймификацией: пользователь ставит цель в RUB, делает условные (виртуальные) взносы в демонстрационный портфель, смотрит расчётный сценарий накоплений, проходит короткие уроки и получает достижения **за обучение**.

Проект выполняется в рамках ВКР; инженерный контракт — [`AGENT_IMPLEMENTATION_PLAN_MICROINVEST_GO_RUST.md`](AGENT_IMPLEMENTATION_PLAN_MICROINVEST_GO_RUST.md), пошаговые инструкции — [`docs/stages/`](docs/stages/README.md), текущий статус — [`docs/IMPLEMENTATION_STATUS.md`](docs/IMPLEMENTATION_STATUS.md).

## Архитектура

```text
[Flutter mobile app (Android)]
      | HTTPS (REST/JSON, Bearer JWT)
      v
[Go API — единственный публичный backend]
      |                          |
      | SQL (транзакции)          | внутренний HTTP/JSON, таймаут 2 s
      v                          v
[PostgreSQL]            [Rust Calculation Service (stateless, без БД)]
```

Подробнее — [`docs/ARCHITECTURE.md`](docs/ARCHITECTURE.md), обоснование границы Go/Rust — [`docs/adr/001-service-boundary.md`](docs/adr/001-service-boundary.md).

## Структура репозитория

| Каталог | Содержимое | Появляется на этапе |
|---|---|---|
| `docs/` | статус, архитектура, ADR, инструкции этапов, отчёты | P0 |
| `contracts/` | OpenAPI публичного и внутреннего API, примеры, fixtures | P1 |
| `db/` | миграции, seed, SQL-скрипты | P1 |
| `services/calculation-rust/` | Rust-сервис прогнозов | P2 |
| `services/api-go/` | Go API | P3–P6 |
| `mobile/` | Flutter-приложение | P7 |
| `scripts/`, `Makefile`, `compose*.yaml` | запуск, тесты, нагрузка | P1–P9 |

## Требования к окружению

| Инструмент | Версия (зафиксирована при аудите P0) | Назначение |
|---|---|---|
| Git | 2.56 | контроль версий |
| Docker Desktop (WSL2 backend) + Compose v2 | см. `docs/IMPLEMENTATION_STATUS.md` | запуск PostgreSQL, Go, Rust |
| Go | 1.27.x | Go API (локальные тесты) |
| Rust (rustup, stable, MSVC) + VS Build Tools C++ | 1.99.x | Rust-сервис (локальные тесты) |
| Flutter / Dart | 3.47.9 / 3.13.7 | мобильный клиент |
| Android Studio + Android SDK, эмулятор | API 34+ | сборка и запуск APK |
| GNU Make, jq, bash (Git Bash) | любые актуальные | `make`-цели и скрипты |

Фактические версии и известные ограничения стенда — в [`docs/IMPLEMENTATION_STATUS.md`](docs/IMPLEMENTATION_STATUS.md#окружение).

> **Windows:** путь к рабочей копии должен состоять из ASCII-символов и находиться вне OneDrive (например, `C:\dev\microinvest-edu`) — иначе Flutter/Gradle и bind-mount Docker работают нестабильно. Скрипты `.sh` запускаются через Git Bash: `"C:\Program Files\Git\bin\bash.exe" scripts/smoke.sh`.

## Быстрый старт

> Будет доступен после этапа P5 (Compose с PostgreSQL, Go и Rust). Целевая последовательность:

```bash
cp .env.example .env        # заменить JWT_SECRET и пароль БД
make up                     # сборка, миграции, seed, запуск
make ps                     # все сервисы healthy
make smoke                  # проверка ключевого сценария
```

## Правила разработки

- Работа ведётся этапами P0–P10, после каждого пункта — коммит (`P<n>.<k>: ...`), см. §0.2 мастер-плана.
- Деньги в API — только десятичные строки (`"1500.00"`), никаких float.
- Секреты — только в `.env` (не коммитится).
