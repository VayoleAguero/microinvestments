# MASTER IMPLEMENTATION PLAN — MicroInvest Edu

> **Статус:** исполняемое техническое задание для AI coding agent (Codex / Claude Code / аналог).
> **Версия:** 1.0, 2026-11-08.
> **Цель:** спроектировать, реализовать, запустить и проверить полноценный **образовательный** мобильный MVP микроинвестирования с геймификацией.
> **Обязательная область применения:** только виртуальные суммы, демонстрационные активы и учебные сценарии. **Никаких реальных денег, брокерских поручений, банковских интеграций, обещаний доходности и торговли на бирже.**
> **Основа:** утверждённый план ВКР и глава 2 «Сравнительный анализ методов разработки. Моделирование и проектирование мобильного приложения» (Go + Rust + Flutter + PostgreSQL).
> **Важно:** конкретные форматы полей, числа и технические ограничения ниже — **реализационные уточнения** для работающего MVP, а не утверждения, что всё это уже реализовано либо дословно присутствует в ВКР. При расхождении с главой 2 приоритет у её архитектурных границ и FR/NFR, а дополнения фиксировать в ADR.
> **Навигация:** этот документ задаёт *что* и *зачем*. *Как* выполнить каждый этап P0–P10 (файлы, код, SQL, тесты, команды, Definition of Done) — в [`docs/stages/`](docs/stages/README.md). Карта «этап → инструкция → где работать» — в §0.1.

---

## 0. Инструкция агенту: как выполнять это ТЗ

Ты — ведущий full-stack разработчик, архитектор и QA-инженер. Создай реально исполняемую систему, а не макеты, заглушки или демонстрацию без backend.

1. Вначале изучи репозиторий и содержимое `docs/` и `contracts/`; не перезаписывай уже работающий код. Заведи `docs/IMPLEMENTATION_STATUS.md`, отмечай этапы, результаты и блокеры.
2. Работай **итерациями P0–P10**. Каждый этап завершается компиляцией, автоматическими тестами и проверяемым артефактом. Не отмечай этап завершённым, если тесты не проходили. Перед началом этапа открой его инструкцию из `docs/stages/` (см. §0.1) и закрывай этап по её разделу «Definition of Done».
3. Если окружение не позволяет выполнить конкретный шаг (например, отсутствует Flutter SDK или Android emulator), не имитируй выполнение: запиши препятствие, точную команду и ожидаемый результат. Все доступные части продолжай реализовывать.
4. Не спрашивай о мелких технических решениях: используй значения по умолчанию в этом документе. Не добавляй «полезные» функции, которые расширяют MVP или противоречат его учебной природе.
5. Сначала разработай контракт/OpenAPI и PostgreSQL-миграции, затем Rust, Go, Flutter, интеграцию и тестирование.
6. **Никогда не подменяй реальные результаты тестов текстом, который выглядит как протокол испытаний.** В отчёте фиксируй команды, дату/окружение, реальные exit codes, версии и измерения.
7. **Коммит после каждого выполненного пункта обязателен** (правила — §0.2). Этап не считается завершённым, пока его изменения не закоммичены и `git status` не чист. Большие этапы с тяжёлой логикой делятся на несколько коммитов по списку из раздела «Коммиты этапа» его инструкции в `docs/stages/`. Не делай `force push`, не переписывай историю (`rebase -i`, `commit --amend` уже опубликованных коммитов), не удаляй пользовательские ветки и данные без прямой команды.
8. Не публикуй в сети репозиторий, секреты, персональные данные или APK без отдельного согласия владельца. Изменения должны быть воспроизводимы локально.
9. На каждом этапе поддерживай документацию в актуальном состоянии: README, OpenAPI, миграции, тестовые фикстуры и архитектурные решения.
10. Не оставляй `TODO`, `panic!`, `unwrap()` на внешнем вводе, жёстко зашитые секреты или `localhost` для API внутри собранного Android-приложения.

### Финальное определение «готово»

Работа считается выполненной **только если** (а) `docker compose up --build -d` запускает PostgreSQL, Go API и Rust Calculation Service; (б) миграции и seed завершены; (в) backend тесты проходят; (г) Flutter-приложение собирается и подключается к API; (д) пользователь может полностью пройти сценарий регистрации → цели → виртуальный взнос → прогноз → обучение → достижение; (е) тесты безопасности, идемпотентности и отказа Rust дают ожидаемые результаты; (ж) документация позволяет воспроизвести всё с чистого клона.

### 0.1. Карта этапов: куда лезть, чтобы закрыть конкретный пункт

Как продолжать работу: открыть `docs/IMPLEMENTATION_STATUS.md` → найти первый этап не в статусе PASS → открыть его инструкцию → проверить «Зависит от» → работать в каталогах из колонки «Где работать» → закрыть чек-лист «Definition of Done» → записать отчёт по §19.

| Этап | Детальная инструкция | Разделы этого плана | Где работать (каталоги/файлы) | Этап закрыт, когда |
|---|---|---|---|---|
| **P0** Аудит | [docs/stages/P0-audit.md](docs/stages/P0-audit.md) | §0, §2 (ADR-001), §3, §21 | корень (`README.md`, `AGENTS.md`, `.gitignore`, `.gitattributes`, `.env.example`), `docs/IMPLEMENTATION_STATUS.md`, `docs/ARCHITECTURE.md`, `docs/adr/` | Git создан, версии инструментов и блокеры записаны, ADR-001 готов |
| **P1** Контракты и миграции | [docs/stages/P1-contracts-migrations.md](docs/stages/P1-contracts-migrations.md) | §4, §5, §6, §7.1 | `contracts/`, `db/migrations/`, `db/seeds/`, `db/scripts/`, `compose.yaml` (postgres + db-migrate) | OpenAPI валиден, миграция и seed повторяемы, constraints видны в `psql` |
| **P2** Rust | [docs/stages/P2-rust-calculation.md](docs/stages/P2-rust-calculation.md) | §4.2, §7 | `services/calculation-rust/` | fmt/clippy/test зелёные, golden §7.3 проходят, образ non-root без публичного порта |
| **P3** Go + auth | [docs/stages/P3-go-auth.md](docs/stages/P3-go-auth.md) | §4.3, §4.4, §6.1–6.2, §6.7, §8.1–8.2 | `services/api-go/cmd/api`, `internal/{config,http,auth,users,repository,testutil}` | register/login/me работают, негативные JWT-тесты проходят, `go test` зелёный |
| **P4** Цели, портфель, взносы | [docs/stages/P4-goals-portfolio-transactions.md](docs/stages/P4-goals-portfolio-transactions.md) | §5.2–5.5, §6.3–6.4, §8.3 | `services/api-go/internal/{money,goals,portfolios,transactions}` | изоляция 2 пользователей, 10 конкурентных POST → 1 операция, 409 на иной payload |
| **P5** Go ↔ Rust | [docs/stages/P5-go-rust-integration.md](docs/stages/P5-go-rust-integration.md) | §6.5, §7.1, §8.4 | `services/api-go/internal/{calculation,projections}`, `compose.yaml` | golden end-to-end, Rust выключен → 503 ≤ 2 s, остальное работает |
| **P6** Обучение и достижения | [docs/stages/P6-learning-achievements.md](docs/stages/P6-learning-achievements.md) | §5.6–5.8, §6.6 | `services/api-go/internal/{learning,achievements}` | ключи ответов не утекают, достижения выдаются один раз |
| **P7** Flutter | [docs/stages/P7-flutter.md](docs/stages/P7-flutter.md) | §9, §4.4, §1 | `mobile/` (`lib/core`, `lib/features/*`, `android/`, `test/`, `integration_test/`) | полный сценарий на эмуляторе, `flutter analyze/test` зелёные |
| **P8** E2E и безопасность | [docs/stages/P8-e2e-security.md](docs/stages/P8-e2e-security.md) | §8.5, §10.2–10.3, §12, §13 | `compose.test.yaml`, `scripts/`, `tests/e2e/`, `Makefile`, `docs/TEST_REPORT.md`, `docs/SECURITY.md` | все проверки §12 автоматизированы и проходят |
| **P9** CI, замеры, релиз | [docs/stages/P9-ci-perf-release.md](docs/stages/P9-ci-perf-release.md) | §10, §11, §16 | `.github/workflows/ci.yml`, `compose.dev.yaml`, `scripts/load_test.sh`, `docs/performance/`, `docs/RUNBOOK.md` | CI зелёный (или честно описан), p50/p95 измерены, APK собран |
| **E1** Курс финансовой грамотности *(доработка 2026-11-12)* | [docs/stages/E1-learning-course.md](docs/stages/E1-learning-course.md) | §5.6–5.8, §6.6, §9.1 | `db/migrations/000002_*`, `db/seeds/`, `contracts/`, `services/api-go/internal/{learning,achievements}`, `mobile/lib/features/learning/` | 5 разделов, 17 уроков с карточками и разбором, последовательное открытие |
| **E2** Стрик обучения *(доработка)* | [docs/stages/E2-learning-streak.md](docs/stages/E2-learning-streak.md) | §5.7–5.8, §6.6, §12 | `db/migrations/000003_*`, `services/api-go/internal/{learning,streak,users}`, `mobile/lib/features/{dashboard,profile}` | серия дней по поясу пользователя, `GET /learning/streak`, достижения 3/7/30 |
| **E3** Зелёный современный дизайн *(доработка)* | [docs/stages/E3-green-modern-design.md](docs/stages/E3-green-modern-design.md) | §9 | `mobile/lib/core/theme/`, `mobile/lib/core/widgets/`, `mobile/lib/features/*/presentation/`, `docs/DESIGN.md` | дизайн-токены, путь курса, тёмная тема, новые скриншоты |
| **P10** Приёмка и ВКР | [docs/stages/P10-acceptance-thesis.md](docs/stages/P10-acceptance-thesis.md) | §13, §15, §17, §18, §21 | `docs/MVP_ACCEPTANCE.md`, `docs/THESIS_EVIDENCE.md`, `docs/diagram-specs/`, `docs/AI_USAGE_LOG.md`, `scripts/collect-evidence.sh` | прогон с чистого клона, FR/NFR связаны с тестами |
| **E4** Отказ от серии дней *(доработка 2026-11-16)* | [docs/stages/E4-remove-streak.md](docs/stages/E4-remove-streak.md) | §21 п.4 | `db/migrations/000004_*`, `contracts/`, `services/api-go/internal/{learning,achievements,users}`, `mobile/` | серии нет ни в одном слое, ADR-002 |
| **E5** Курс инвестирования *(доработка 2026-11-16)* | [docs/stages/E5-investing-course.md](docs/stages/E5-investing-course.md) | §5.6–5.8, §6.6, §9.1 | `db/migrations/000005_*`, `db/content/course/`, `contracts/`, `services/api-go/internal/{learning,achievements}`, `mobile/lib/features/learning/` | 2 курса, 33 урока, независимые цепочки открытия |
| **E6** Circuit breaker Go→Rust *(доработка 2026-11-16)* | [docs/stages/E6-calculation-circuit-breaker.md](docs/stages/E6-calculation-circuit-breaker.md) | §6.5, §8.4 | `services/api-go/internal/calculation/`, `tests/e2e/` | быстрый 503 при отказе Rust, восстановление |
| **E7** Повторная приёмка v1.1 | [docs/stages/E7-reacceptance.md](docs/stages/E7-reacceptance.md) | §13, §15, §17, §18, §21 | `docs/MVP_ACCEPTANCE.md`, `docs/THESIS_EVIDENCE.md`, `docs/diagram-specs/` | чистый демо-стенд, протокол v1.1 |

Порядок: `P0 → P1 → (P2 ∥ P3) → P4 → (P5, P6) → P7 → P8 → P9 → E1 → E2 → E3 → P10 → E4 → E5 → E6 → E7`. E1–E3 — доработки по заказу владельца (2026-11-12), E4–E7 — после v1.0-mvp (2026-11-16; E4 отменяет E2); коммиты `E<n>.<k>: …`, теги `e<n>-done`, правила §0.2 те же.

Если нужно закрыть **конкретное требование**, а не этап:

| Требование / тема | Этап и раздел инструкции |
|---|---|
| Деньги как decimal-строки | P1 §4.1 (схемы), P2 §4–5 (Rust), P4 §3 (Go), P7 §6 (Flutter) |
| Идемпотентность взноса / попытки | P4 §6, P6 §4.3, проверки — P8 §5 (#4–8) |
| Изоляция пользователей (IDOR) | P4 §4–5, P6 §6, P8 §5 (#2) |
| JWT, пароли, rate limit | P3 §5–7, P8 §5 (#3, #12) |
| Отказ Rust (503/502) | P5 §4, §8; P8 §5 (#13–15) |
| Утечки `is_correct` / `password_hash` | P6 §3, P3 §10, P8 §5 (#11) |
| HTTPS в release, cleartext только в debug | P7 §5, P9 §6 |
| Секреты вне Git/APK/логов | P0 §3.3, P8 §6, P9 §6 |
| Нагрузочные замеры (NFR-07) | P9 §5 |
| Текстовые спецификации UML/IDEF0 | P10 §5 |

#### Реализационные решения, зафиксированные в инструкциях

Эти уточнения приняты по умолчанию в `docs/stages/` и должны быть отражены в OpenAPI и `docs/ARCHITECTURE.md` (изменять — только через ADR):

1. Идемпотентный повтор: `201` — новая операция, `200` — повтор с прежними `id/created_at`; баланс в ответе — текущий снимок (§8.3, вариант 1).
2. Чужой ресурс → всегда `404`; невалидный UUID в path → `422 VALIDATION_ERROR`.
3. Пагинация — `limit`/`offset`, ответ `{items, limit, offset, has_more}`.
4. Список кодов ошибок §4.3 дополнен: `OUT_OF_RANGE` (прогноз за пределами формата денег, §7.2), `PAYLOAD_TOO_LARGE` (413), `BAD_GATEWAY` (502).
5. `user_achievements.source_attempt_id` — чтобы повтор попытки возвращал те же `new_achievements` (уточнение §5.8).
6. Составные FK `virtual_transactions(portfolio_id,user_id)` и `quiz_attempt_answers(option_id,question_id)` — защита в глубину (§5).
7. Попытки теста одного пользователя сериализуются `SELECT ... FROM users ... FOR UPDATE`, чтобы не потерять `THREE_LESSONS_PASSED` при параллельных сдачах.
8. Рабочая копия — в ASCII-пути вне OneDrive (Flutter/Gradle на Windows не работают с кириллицей в пути); `.gitattributes` с `eol=lf` для `.sh`.

### 0.2. Правила коммитов

Локальный Git-репозиторий уже создан (ветка `main`, начальный коммит содержит этот план и `docs/stages/`).

1. **Когда коммитить.** После каждого завершённого пункта: этапа целиком — если он небольшой, или каждого подпункта из раздела «Коммиты этапа» в инструкции `docs/stages/Pn-*.md`. Нельзя переходить к следующему пункту с незакоммиченными изменениями предыдущего.
2. **Когда делить этап.** Если этап содержит тяжёлую логику (транзакции, идемпотентность, алгоритм прогноза, конечные автоматы UI, CI) или затрагивает больше одного слоя — один коммит на одну логическую единицу: «модуль + его тесты». Рекомендуемая разбивка дана в каждой инструкции; её можно дробить сильнее, но не укрупнять.
3. **Каждый коммит рабочий.** Код компилируется, тесты, относящиеся к изменённому коду, проходят (`go test`, `cargo test`, `flutter test` — что применимо). Тест и реализация — в одном коммите. Нельзя коммитить заведомо сломанную сборку в `main`.
4. **Формат сообщения:**
   ```text
   P<n>.<k>: <что сделано, в повелительном/назывном виде>

   - ключевые изменения (файлы/модули)
   Проверки: <команда> → exit 0; <команда> → exit 0 | НЕ ЗАПУСКАЛОСЬ (<причина>)
   ```
   Примеры: `P4.5: идемпотентная запись виртуального взноса`, `P2.3: алгоритм прогноза и golden tests`. Исправления дефектов, найденных позже: `fix(P4): 409 при том же ключе в другом портфеле`.
5. **Последний коммит этапа** — `P<n>: отчёт этапа`: обновлённые `docs/IMPLEMENTATION_STATUS.md` (отчёт §19) и `docs/TEST_REPORT.md`. После него — лёгкий тег `p<n>-done` (`git tag p4-done`).
6. **Перед каждым коммитом:** `git status` и `git diff --cached --stat` — в индексе нет `.env`, ключей, `target/`, `build/`, `.dart_tool/`, логов, APK, дампов БД. Добавлять файлы явно (`git add <пути>`), не `git add -A` вслепую.
7. **Запрещено:** `--no-verify`, `push --force`, переписывание опубликованной истории, коммиты с секретами (если случилось — сообщить владельцу, секрет считать скомпрометированным и сменить; историю без команды владельца не переписывать).

---

## 1. Бизнес-границы и функциональное назначение

**Название:** MicroInvest Edu (временное рабочее название).

**Целевая аудитория:** начинающие пользователи, изучающие дисциплину небольших регулярных виртуальных взносов, понятие инвестиционного риска и базовую финансовую грамотность.

**Пользовательский результат:** пользователь заводит учётную запись, создаёт инвестиционную цель в RUB, получает демонстрационный портфель, добавляет условный взнос, видит историю и расчётный прогноз с явными допущениями, проходит короткие учебные модули и получает образовательные достижения. Виртуальные суммы никогда не являются платёжным инструментом.

**В MVP входят:**
- регистрация, вход, получение профиля и выход;
- цели накопления и параметры периодических взносов;
- демонстрационный портфель в RUB и виртуальные операции;
- просмотр суммарно внесённых виртуальных средств и истории;
- моделирование условной динамики накоплений и инвестиционных сценариев;
- справочник демонстрационных инструментов и read-only список позиций (опциональные начальные учебные позиции; никаких заявок на покупку или продажу);
- обучающие материалы, серверная проверка тестов и прогресс;
- награды за **обучение**, а не за доходность/частоту операций;
- обработка ошибок сети, валидация, логи, healthchecks, тестирование.

**В MVP не входят:** реальные ценные бумаги, реальные биржевые котировки, брокерские API, KYC/AML, банковские счета, платёжные системы, комиссии реального брокера, торговые поручения, push-маркетинг, платные подписки, публичные рейтинги пользователей, награды за размер и частоту виртуальных вложений, управление личными инвестиционными рекомендациями.

**Обязательные предупреждения:** на onboarding, экране портфеля и прогнозе показывать «Учебный симулятор. Все операции и суммы виртуальные. Расчёты не гарантируют будущую доходность». Не использовать красно-зелёную соревновательную механику, провоцирующую спекуляции.

---

## 2. Выбранная архитектура и неизменяемые границы

```text
[Flutter mobile app (Android MVP)]
      | HTTPS (REST/JSON, Authorization: Bearer)
      v
[Go API — single public backend, source of business truth]
      |                          |
      | SQL (transactions)       | internal HTTP/JSON, timeout 2 s
      v                          v
[PostgreSQL]            [Rust Calculation Service (stateless)]
                              [NO database, NO user tokens]
```

| Узел | Технологии | Ответственность |
|---|---|---|
| Мобильный клиент | Flutter / Dart | UI, навигация, состояние запросов, безопасное хранение access-token, отображение ошибок |
| Основной сервис | Go, `net/http`, `database/sql` + pgx driver | Аутентификация, авторизация, правила, SQL-транзакции, цели, портфели, операции, уроки, достижения, проксирование прогнозов |
| Расчётный сервис | Rust, axum, tokio, rust_decimal | Проверяемая детерминированная финансовая арифметика и прогноз; без состояния |
| СУБД | PostgreSQL | Единственное постоянное бизнес-хранилище |
| Локальная инфраструктура | Docker Compose | Go + Rust + Postgres, health checks, миграции |
| Контракт | OpenAPI 3.1 + JSON Schema | Описания публичного и внутреннего HTTP API |

Правила архитектуры:
- **Flutter не подключается к PostgreSQL или Rust**. Только публичный Go API.
- **Rust не знает о пользователях, токенах, портфелях и БД**, не записывает данные и не должен получать PII.
- **Go владеет всеми транзакциями и авторизацией**. Нельзя делать распределённую транзакцию между Go/Rust.
- Транзакция виртуального взноса не вызывает Rust: она должна выполняться и без вычислительного сервиса.
- При недоступности Rust прогноз возвращает контролируемую `503`, но история и взносы продолжают работать.
- Нет Kafka/RabbitMQ/gRPC/Kubernetes/Redis/service mesh для MVP; потребность в них должна быть доказана измерениями.
- Внутренний Rust HTTP порт не публикуется на хосте в production-like Compose; доступен только по имени сервиса `calculation-rust` внутри сети.
- Go API имеет health/readiness endpoints и structured JSON logs; ни пароли, ни токены, ни секреты не попадают в логи.

**ADR-001:** выбрать два процесса Go/Rust вместо монолита. Обосновать границу по детерминированным вычислениям, простоте локального стенда и компромиссу эксплуатационной сложности. В `docs/adr/001-service-boundary.md` описать контекст, альтернативы, решение, последствия и критерии пересмотра.

---

## 3. Рекомендуемая структура репозитория

```text
microinvest-edu/
├── README.md
├── AGENTS.md                          # краткий указатель на этот документ
├── .gitignore
├── .env.example
├── .editorconfig
├── Makefile
├── compose.yaml
├── compose.test.yaml
├── docs/
│   ├── IMPLEMENTATION_STATUS.md
│   ├── ARCHITECTURE.md
│   ├── RUNBOOK.md
│   ├── TEST_REPORT.md
│   ├── SECURITY.md
│   ├── MVP_ACCEPTANCE.md
│   ├── TEST_DATA.md
│   ├── adr/001-service-boundary.md
│   ├── stages/                      # детальные инструкции P0–P10 (см. §0.1)
│   ├── diagram-specs/               # только описания, без автосгенерированных UML/IDEF
│   └── screenshots/                 # реальные скриншоты работающего приложения
├── contracts/
│   ├── openapi.yaml                  # публичный Go API
│   ├── calculation-openapi.yaml      # внутренний Rust API
│   ├── examples/
│   └── fixtures/
├── db/
│   ├── migrations/000001_init.up.sql
│   ├── migrations/000001_init.down.sql
│   ├── seeds/001_learning.sql
│   └── scripts/
├── services/
│   ├── api-go/
│   │   ├── cmd/api/main.go
│   │   ├── internal/{config,http,auth,users,goals,portfolios,transactions,learning,achievements,calculation,repository}/
│   │   ├── internal/testutil/
│   │   ├── go.mod
│   │   ├── Dockerfile
│   │   └── ..._test.go
│   └── calculation-rust/
│       ├── src/{main,lib,api,model,validation,forecast,error}.rs
│       ├── tests/
│       ├── Cargo.toml
│       ├── Cargo.lock
│       └── Dockerfile
├── mobile/
│   ├── lib/{main,app,core,features}/
│   ├── test/
│   ├── integration_test/
│   ├── android/
│   └── pubspec.yaml
├── scripts/
│   ├── smoke.sh
│   ├── acceptance.sh
│   ├── load_test.sh
│   ├── collect-evidence.sh
│   └── verify-no-secrets.sh
└── .github/workflows/ci.yml        # либо .gitlab-ci.yml — по месту репозитория
```

Фактическое дерево подстраивать под соглашения языков. Не создавать фиктивные пустые пакеты. Все изменения существенной структуры отражать в ARCHITECTURE.md. `AGENTS.md` — короткий список обязательных команд, границ безопасности, ссылки на данный файл и критериев завершения.

---

## 4. Единые соглашения данных и валидации

### 4.1. Идентификаторы, время, версии

- `id` у записей: UUID v4, в JSON — строка canonical UUID.
- `created_at`, `updated_at`, `earned_at`: UTC, API ISO 8601 (`2026-11-08T12:30:00Z`).
- `base_currency`: строго `RUB` в MVP.
- Все API маршруты под префиксом `/api/v1`; внутренний — `/internal/v1`.
- Публичный API JSON UTF-8, `Content-Type: application/json`.
- Запретить неизвестные поля в **write-запросах**, чтобы опечатки не игнорировались молча (кроме явно версионированных расширений).
- Фильтрация и права вычисляются на сервере по токену, `user_id` нельзя доверять из тела запроса.

### 4.2. Деньги, числа и округление

**Критично: финансовые суммы не сериализовать JSON number / float.**

- Денежная сумма: строка строго по регулярному выражению `^(0|[1-9][0-9]{0,11})(\.[0-9]{1,2})?$` (пример: `"1200.50"`). Для конечного стандартизованного ответа использовать ровно две цифры (`"1200.50"`).
- Хранение PostgreSQL: `numeric(14,2)` со строгими CHECK; в Go использовать decimal или целое число копеек и проверку переполнения; в Rust — `rust_decimal::Decimal`.
- Проценты: десятичные строки с максимум четырьмя знаками после запятой (например, `"7.5000"`), не float.
- Ограничения для MVP: виртуальный взнос `0.01..1_000_000.00 RUB`, периодический взнос в прогнозе `0.00..1_000_000.00 RUB`, цель `1.00..1_000_000_000.00 RUB`, срок `1..600` месяцев, сумма стартового капитала `0.00..1_000_000_000.00`, условная годовая ставка `-50.0000..50.0000` процентов.
- Внутренние расчёты держать с высокой десятичной точностью; **округление только при формировании возвращаемого денежного результата** методом midpoint away from zero (либо явно выбранным общим методом с зафиксированными golden tests; менять метод после согласования нельзя).
- При промежуточных вычислениях запрещено молча обрезать дробные копейки. Для тестового правила считается, что величина взноса одинаковая в каждом месяце и зачисляется **в конце месяца**.
- Отрицательная стоимость в учебном прогнозе невозможна; обработать защиту от выхода за минимальную нулевую стоимость по явно описанной модели.

### 4.3. Стандарт ошибок

Единый JSON:

```json
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Проверьте введённые данные",
    "details": { "field": "contribution_amount" },
    "request_id": "00000000-0000-4000-8000-000000000001"
  }
}
```

Использовать осмысленные коды: `VALIDATION_ERROR`, `UNAUTHENTICATED`, `FORBIDDEN`, `NOT_FOUND`, `CONFLICT`, `IDEMPOTENCY_CONFLICT`, `RATE_LIMITED`, `CALCULATION_UNAVAILABLE`, `INTERNAL_ERROR`, а также `OUT_OF_RANGE` (§7.2), `PAYLOAD_TOO_LARGE` (413), `BAD_GATEWAY` (502 при нарушении контракта Rust) — см. §0.1. Не отдавать SQL-ошибки, stack trace и внутренние пути клиенту. HTTP-коды: 400/401/403/404/409/422/429/500/503; использовать последовательно и описать в OpenAPI. Для скрытия существования чужого ресурса можно унифицированно возвращать 404, это зафиксировать как политику.

### 4.4. Аутентификация

- Пароли: Argon2id (предпочтительно) с параметрами, соответствующими допустимому стенду; salt индивидуален, хранить PHC encoded hash, не plaintext.
- Минимум 10 символов, разумный максимум 128, запрет пустого/пробельного пароля; проверять длину и на клиенте, и на сервере.
- Email нормализовать: trim и lowercase для домена и в рамках MVP для всего email при сравнении; `UNIQUE` по каноническому значению.
- Access JWT (HS256 с 256-bit+ секретом из ENV **либо** EdDSA с защищённым приватным ключом), срок 15 минут; в claims: `sub` (UUID), `iat`, `exp`, `iss`, `aud`, `jti`. Не принимать `alg=none`, проверять алгоритм и аудиторию.
- Refresh-token не обязателен для первой поставки: если не реализован, UX корректно отправляет на повторный вход при 401 и очищает локальные данные. **Не писать фальшивый endpoint refresh**.
- Flutter хранит токен через secure storage Android Keystore; не класть токен в SharedPreferences, логи, analytics.
- Rate limit login/register: базовая защита от перебора; например, 5 попыток за минуту на IP + email с TTL и корректным 429. Для одного инстанса Go in-memory limiter допустим, с оговоркой масштабирования.
- CORS: для native Flutter не нужен; если реализуется web preview, ограничить разрешённые origins. Не использовать wildcard с credentials.

---

## 5. Схема базы данных (обязательная основа миграции)

Все таблицы создаются миграциями, первичные/внешние ключи и CHECK реальны. Добавить `created_at` и `updated_at` там, где это необходимо. UUID генерировать сервером приложения или через `gen_random_uuid()` при доступном расширении.

### 5.1. `users`

`id uuid PK`, `email varchar(254) NOT NULL UNIQUE` (канонический формат), `password_hash text NOT NULL`, `created_at timestamptz NOT NULL DEFAULT now()`, `updated_at timestamptz NOT NULL DEFAULT now()`.

### 5.2. `goals`

`id uuid PK`, `user_id uuid FK users ON DELETE CASCADE`, `title varchar(100) NOT NULL`, `target_amount numeric(14,2) NOT NULL CHECK >0`, `contribution_amount numeric(14,2) NOT NULL CHECK >0`, `period_months int NOT NULL CHECK BETWEEN 1 AND 600`, `created_at`, `updated_at`. Пользователь может иметь несколько целей; цель не является переводом денег.

### 5.3. `portfolios`

`id uuid PK`, `user_id uuid FK users ON DELETE CASCADE`, `title varchar(100) NOT NULL DEFAULT 'Учебный портфель'`, `base_currency char(3) NOT NULL DEFAULT 'RUB' CHECK ('RUB')`, `created_at`, `updated_at`. Для MVP достаточно автоматически создавать **один портфель при регистрации**, но модель должна позволять несколько портфелей в будущем.

### 5.4. `instruments` / `positions`

`instruments`: `id uuid PK`, `symbol varchar(32) UNIQUE NOT NULL`, `name text NOT NULL`, `kind varchar(32) NOT NULL`, `is_demo boolean NOT NULL DEFAULT true`.

`positions`: `id uuid PK`, `portfolio_id uuid FK`, `instrument_id uuid FK`, `units numeric(20,6) NOT NULL CHECK >=0`, `UNIQUE(portfolio_id, instrument_id)`. Только учебные справочные позиции. **Не связывать условный денежный взнос с автоматической покупкой инструмента**, пока не определён воспроизводимый алгоритм ценообразования; по умолчанию positions пусты, а портфель отображает сумму взносов.

### 5.5. `virtual_transactions`

`id uuid PK`, `portfolio_id uuid FK portfolios`, `user_id uuid FK users`, `amount numeric(14,2) NOT NULL CHECK >0`, `operation_type varchar(24) NOT NULL CHECK IN ('CONTRIBUTION')`, `idempotency_key uuid NOT NULL`, `request_hash char(64) NOT NULL`, `created_at timestamptz NOT NULL DEFAULT now()`, `UNIQUE(user_id, idempotency_key)`.

Никаких настоящих платёжных транзакций. Баланс (внесённые виртуальные суммы) рассчитывать из журнала с `SUM(amount)`, не хранить дублирующий баланс без доказанной необходимости. При конкуренции полагаться на UNIQUE + транзакции, не только на проверку до INSERT.

### 5.6. `learning_modules`, `quiz_questions`, `quiz_options`

`learning_modules`: `id uuid PK`, `slug varchar(64) UNIQUE`, `title varchar(200) NOT NULL`, `body text NOT NULL`, `display_order int UNIQUE NOT NULL`, `is_published boolean NOT NULL DEFAULT true`.

`quiz_questions`: `id uuid PK`, `module_id uuid FK`, `prompt text NOT NULL`, `display_order int NOT NULL`, `UNIQUE(module_id,display_order)`.

`quiz_options`: `id uuid PK`, `question_id uuid FK`, `label text NOT NULL`, `is_correct boolean NOT NULL`, `display_order int NOT NULL`, `UNIQUE(question_id,display_order)`.

**Не отдавать `is_correct` в публичном GET.** Сервис Go оценивает ответы по БД. Для MVP один верный вариант на вопрос; добавить seed с минимум 3 модулями и 3 вопросами на модуль. Проверить, что каждый вопрос имеет ровно один правильный вариант (seed / application validation / SQL assertions).

### 5.7. `quiz_attempts` / `quiz_attempt_answers`

`quiz_attempts`: `id uuid PK`, `user_id uuid FK`, `module_id uuid FK`, `score int NOT NULL`, `total int NOT NULL`, `passed boolean NOT NULL`, `created_at timestamptz`, `idempotency_key uuid NOT NULL`, `request_hash char(64) NOT NULL`, `UNIQUE(user_id,idempotency_key)`.

`quiz_attempt_answers`: `attempt_id uuid FK`, `question_id uuid FK`, `option_id uuid FK`, `PRIMARY KEY(attempt_id,question_id)`.

Повтор отправки **того же** завершения теста с тем же ключом возвращает прежний результат; с иным набором ответов — 409. `passed=true` при результате не менее **60%**. В базовой версии: **3 вопроса на модуль, порог 2 правильных ответа из 3**, конфигурация `PASS_PERCENT=60`, правило целочисленного сравнения `score * 100 >= total * 60`. Не менять порог без обновления контрактов и тестов.

### 5.8. `achievement_definitions`, `user_achievements`

`achievement_definitions`: `code varchar(64) PK`, `title varchar(160)`, `description text`, `rule_type varchar(32)`.

`user_achievements`: `id uuid PK`, `user_id uuid FK`, `achievement_code varchar(64) FK`, `earned_at timestamptz NOT NULL`, `UNIQUE(user_id,achievement_code)`.

MVP-achievements: `FIRST_LESSON_PASSED` и `THREE_LESSONS_PASSED`. Никаких XP/бонусов за внесение виртуальных денег. При повторной сдаче урока достижение не дублируется (`INSERT ... ON CONFLICT DO NOTHING` в рамках SQL-транзакции). Время и id полученного достижения стабильны при повторных запросах.

### 5.9. Миграции / seed / безопасность SQL

- `000001_init.up.sql` полностью создаёт схему; `.down.sql` откатывает в обратном порядке (только для disposable dev/test стендов).
- Index на `goals(user_id)`, `portfolios(user_id)`, `virtual_transactions(portfolio_id,created_at DESC)`, `quiz_attempts(user_id,module_id,created_at DESC)`, `user_achievements(user_id)`.
- Все write-запросы — параметризованные SQL или безопасный query builder, без конкатенации пользовательского ввода.
- Для теста повторного запроса одновременно запускать 10 идентичных POST и убедиться в единственной записи.
- При удалении пользователя предусмотреть каскад/политику удаления зависимостей; функцию удаления аккаунта можно не включать в MVP, но миграции не должны содержать сломанных FK.
- Seed учебных модулей должен быть идемпотентным (`INSERT ON CONFLICT DO UPDATE/NOTHING`), а миграции запускаться **однократно** до старта Go (отдельный `migrate` job или шаг entrypoint с защитой от конкуренции).

---

## 6. HTTP-контракты публичного Go API

Первым делом создать `contracts/openapi.yaml` с моделями, статусами и примерами. Ниже — минимальный обязательный контракт. При реализации не допускать скрытых несовместимых изменений.

### 6.1. Общие правила

- Все успешные ответы: JSON с понятными именами полей `snake_case`.
- `GET` не меняет бизнес-состояние.
- Все write API проверяют размер тела (например, 64 KiB максимум), запрещают лишние поля и лимитируют число объектов.
- Для коллекций пагинация `limit` (1..100, default 20) и `cursor` либо `offset` (для MVP offset допустим при детерминированном `ORDER BY`); единообразно во всех коллекциях.
- `X-Request-ID`: генерировать/принимать валидный UUID, возвращать в ответе и логах.
- Время в UTC, деньги — строки, UUID — строки. Точное описание в OpenAPI.

### 6.2. Auth

**POST `/api/v1/auth/register`** — без авторизации:

```json
{"email":"student@example.org","password":"ChangeMe_12345"}
```

`201`: `{"user":{"id":"uuid","email":"student@example.org"},"access_token":"...","token_type":"Bearer","expires_in":900}`. Внутри одной транзакции создать пользователя и 1 пустой демонстрационный портфель. `409` для уже зарегистрированного email; `422` для невалидного запроса. Не возвращать password_hash.

**POST `/api/v1/auth/login`**: тот же вход, `200` с токеном. Для неверного email/пароля одинаковый текст ошибки 401. Установить rate limiting.

**GET `/api/v1/me`** — bearer; `200` профиль без секретов.

**Logout (MVP):** локальное удаление токена. При JWT без server-side blacklist важно документировать, что уже выданный токен формально действует до истечения TTL. При необходимости мгновенной ревокации добавить серверный механизм, но не выдавать локальный logout за серверную ревокацию.

### 6.3. Goals

**POST `/api/v1/goals`**

```json
{"title":"Резерв на обучение","target_amount":"120000.00","contribution_amount":"3000.00","period_months":36}
```

`201`: объект с UUID, `user_id` только из токена, суммами и временем. `422` на некорректный срок/сумму.

**GET `/api/v1/goals`** — только цели текущего пользователя, пагинация.

**GET `/api/v1/goals/{id}`** — только своя цель.

**PATCH `/api/v1/goals/{id}`** — изменить `title`, `target_amount`, `contribution_amount`, `period_months`; сервер обновляет `updated_at`. Частичное изменение не стирает остальные поля. Вернуть 404 для чужого ресурса.

Удаление цели не обязательно для MVP; при добавлении реализовать безопасную стратегию без удаления операций портфеля.

### 6.4. Portfolios and virtual contributions

**GET `/api/v1/portfolios`** — список своих портфелей (по умолчанию один).

**GET `/api/v1/portfolios/{id}`**:

```json
{
  "id":"uuid","title":"Учебный портфель","base_currency":"RUB",
  "total_contributed":"4500.00","transaction_count":2,
  "disclaimer":"Все суммы и операции виртуальные"
}
```

`total_contributed` — агрегат `SUM` из `virtual_transactions`, отсутствие операций возвращает `"0.00"`.

**GET `/api/v1/portfolios/{id}/transactions?limit=20&offset=0`** — только свои операции, `ORDER BY created_at DESC,id DESC`.

**POST `/api/v1/portfolios/{id}/transactions`**: обязательный HTTP-header `Idempotency-Key: <uuid>`, токен и JSON:

```json
{"amount":"1500.00","operation_type":"CONTRIBUTION"}
```

`201` для новой операции; `200` для идентичного повтора (либо 201 с неизменным телом; выбрать и задокументировать единообразно), идентичные `id`, `created_at` и итоговый баланс. `409 IDEMPOTENCY_CONFLICT`, если тот же ключ связан с иной нормализованной полезной нагрузкой. При отсутствующем/некорректном ключе — 400/422. При чужом portfolio_id — 404, без вставки. При обрыве соединения после SQL COMMIT клиент имеет право повторить **тот же** запрос с тем же ключом.

Канонизация: вычислить SHA-256 из `(user_id, portfolio_id, operation_type, normalized_amount)` с однозначным сериализатором и версиями полей; `"15"`, `"15.0"`, `"15.00"` считаются одной нормализованной суммой, если валидатор принимает такие записи. **Не включать `Idempotency-Key` в hash payload**, он отдельная координата уникальности.

**Поведение на конкурентных запросах:** в SQL транзакции сначала попытка INSERT с уникальным ограничением `(user_id,idempotency_key)`; при конфликте получить существующую запись, сравнить hash и вернуть её либо 409. Не делать `SELECT` вне транзакции как единственную защиту.

### 6.5. Projections

**POST `/api/v1/projections`** (bearer) — Go валидирует схему и перенаправляет в Rust через внутренний API. В MVP вызов не обязан ссылаться на портфель, но при передаче `goal_id` Go должен убедиться, что цель принадлежит пользователю; для простого варианта использовать явные параметры:

```json
{
  "initial_amount":"1000.00",
  "periodic_contribution":"500.00",
  "months":12,
  "annual_rate_percent":"6.0000"
}
```

Успех `200`:

```json
{
  "initial_amount":"1000.00",
  "periodic_contribution":"500.00",
  "months":12,
  "annual_rate_percent":"6.0000",
  "total_contributed":"7000.00",
  "estimated_final_value":"<decimal-string>",
  "points":[
    {"month":0,"total_contributed":"1000.00","estimated_value":"1000.00"}
  ],
  "disclaimer":"Учебный сценарий, а не гарантия доходности"
}
```

В реальном ответе points содержит **ровно `months+1` точек**, от `0` до `months`. Если Rust отвечает невалидным JSON или нарушает контракт — `502` или `503`, никакого частичного успеха. Общий тайм-аут Go→Rust **2 s** (включая ожидание соединения и чтение), без неконтролируемых повторов. В API не отображать trace Rust.

### 6.6. Learning

**GET `/api/v1/learning/modules`** — только опубликованные модули (`id`,`slug`,`title`,`display_order`, пользовательский статус `not_started/passed`, без правильных ответов).

**GET `/api/v1/learning/modules/{id}`** — текст урока и вопросы (`id`,`prompt`,`options:[{id,label}]`), **без `is_correct`**, без внутренних правильных ID. Все виды выходных данных очистить от answer-key.

**POST `/api/v1/learning/modules/{id}/attempts`** — bearer + `Idempotency-Key`:

```json
{
  "answers":[
    {"question_id":"uuid","option_id":"uuid"}
  ]
}
```

Сервер проверяет, что ответы даны на **все** вопросы модуля, нет дубликатов, а каждый option_id принадлежит соответствующему question_id. Score вычисляет исключительно Go/SQL. `201` возвращает `{attempt_id,module_id,score,total,passed,new_achievements:[...]}`; повтор по ключу — прежний результат без новой попытки/награды; другой payload — `409`. После PASS в той же транзакции начислить достижения. Не начислять за просмотр урока без теста.

**GET `/api/v1/learning/progress`** — общее число опубликованных модулей, число пройденных уникальных модулей и процент прогресса (разрешена одна успешная сдача на модуль; попыток может быть несколько).

**GET `/api/v1/achievements`** — только достижения текущего пользователя, `earned_at`, описание; для UI можно добавить список locked/unlocked из справочника, но не возвращать чужие данные.

### 6.7. Health

- `GET /healthz` в Go и Rust: жив ли процесс, без персональных данных.
- `GET /readyz` Go: доступ к PostgreSQL; Rust dependency не должен лишать пользователей доступа к независимым модулям. Возвращать JSON, показывающий состояние компонентов, но для readiness решать по критичным зависимостям; расчётный сервис проверять отдельно.
- `GET /metrics` **не делать публичным без авторизации/изоляции**. Для MVP достаточно структурированных логов и скриптов для измерения времени запросов.

---

## 7. Rust Calculation Service — точная математическая спецификация

### 7.1. Контракт

`POST /internal/v1/calculate` JSON со схемой из §6.5; ответ с `points` той же структуры. Rust **не** принимает `user_id`, `portfolio_id`, токены или email. Максимальный request size 16 KiB. Результат вычисления должен быть детерминированным.

### 7.2. Алгоритм условного прогноза

Обозначения:

- `P0`: `initial_amount` в RUB;
- `C`: `periodic_contribution`, взнос в **конце каждого** месяца;
- `n`: `months`;
- `r`: `annual_rate_percent / 100` (десятичное число);
- `q`: `r / 12` — номинальная ставка на месяц, **это допущение модели**, а не рыночный прогноз;
- `V0 = P0`;
- для `m=1..n`: `Vm = max(0, V(m-1) * (1+q) + C)`;
- `Sm = P0 + m*C` — всего внесено виртуально;
- `point[m] = (m, Sm, Vm)` с форматированием до копеек на границе API.

**Важное решение:** внутри recurrence `Vm` не округлять до 2 знаков на каждом месяце; использовать достаточную десятичную точность и округлить **только** отдельные значения в возвращаемом JSON. Для нулевой ставки точный инвариант `Vn = P0 + n*C`. В документации явно объяснить, что при отрицательной условной ставке полученное значение может быть меньше суммы взносов. Пример отрицательного сценария использовать для UI-предупреждения. Не показывать график «гарантированного роста».

Точность/ограничения: `rust_decimal` ограничен ~28 значащими знаками; заранее валидировать масштабы операций и переполнение, при выходе диапазона возвращать 422, а не panic/wraparound. Следить за количеством points (максимум 601). Хранимые в `total_contributed` суммы не могут превышать принятый формат; если суммарный взнос выходит за допустимый максимум суммы контракта, вернуть 422 с кодом `OUT_OF_RANGE` и задокументировать правило.

### 7.3. Golden tests

1. `P0=0.00`, `C=100.00`, `n=3`, `annual=0` → `total_contributed=300.00`, `estimated_final_value=300.00`, точки: месяц 0=0, месяц 1=100, месяц 2=200, месяц 3=300.
2. `P0=1000.00`, `C=0.00`, `n=12`, `annual=0` → `1000.00`, 13 точек.
3. `P0=100.00`, `C=100.00`, `n=1`, `annual=12.0000` → `V1=201.00`, `S1=200.00`.
4. `P0=0.00`, `C=100.00`, `n=1`, `annual=12.0000` → `V1=100.00` (взнос в конце месяца, проценты на него не начисляются в том же месяце).
5. `P0=1000.00`, `C=0.00`, `n=1`, `annual=-12.0000` → `V1=990.00`.
6. Тест высокой границы срока 600 месяцев и худших допустимых комбинаций без panic.
7. Некорректный money string, NaN, JSON number вместо string, отрицательная сумма, срок 0, 601, ставка выше +50 → 422.
8. Property-based: при нулевой ставке, фиксированных P0/C и увеличении n на 1, разница суммы внесённых средств равна C.
9. Воспроизводимость: одинаковый вход даёт побайтно одинаковые числа и порядок точек.
10. Аварийное отсутствие сервиса проверяется **на Go уровне** как 503, без влияния на виртуальные операции.

### 7.4. Исходный код

- `model.rs`: строгие входные/выходные DTO с serde + ручной проверкой decimal строк.
- `validation.rs`: ограничения сумм, ставки, срока, входных размеров.
- `forecast.rs`: чистая функция `calculate(input) -> Result<Forecast, DomainError>`.
- `api.rs`: axum route, timeout/limit, mapping ошибок; без `.unwrap()` на непроверенном вводе.
- `main.rs`: env, bind `0.0.0.0:8081`, graceful shutdown, structured logs, health.
- `tests`: unit, integration golden, invalid JSON, boundary cases, clippy.

---

## 8. Go API — внутреннее устройство и надёжность

### 8.1. Разделение слоёв

`HTTP Handler -> Service -> Repository -> PostgreSQL`. Calculation adapter — из Service в Rust. Domain/service слой не зависит от HTTP request struct и не должен принимать `user_id`, извлечённый из тела клиентского запроса.

- `config`: env parsing, обязательные конфиги и безопасные defaults для dev.
- `http`: router, JSON, errors, middleware, request_id, logging, body size, timeout.
- `auth`: hash, verification, JWT creation, validation middleware, rate limit.
- `goals`: CRUD и принадлежность.
- `portfolios`/`transactions`: транзакции и идемпотентность.
- `learning`: уроки, варианты ответов и серверная оценка.
- `achievements`: idempotent выдача наград.
- `calculation`: HTTP client, context deadline 2 seconds, validation ответа.
- `repository`: SQL, code-generated queries (при желании sqlc) либо небольшие явные SQL-функции.

### 8.2. Безопасность и авторизация

- Запросы с чужими `goal_id`, `portfolio_id` и `module_id` не должны открывать чужие пользовательские результаты.
- При `401` отсутствует операция изменения состояния; при `403/404` на чужой портфель нет новой записи.
- **Не использовать user_id из клиентского JSON для контроля доступа**.
- Конфигурация environment проверяется при старте (не запускаться с пустым JWT secret или production DB password).
- HTTP сервер: ReadHeaderTimeout, ReadTimeout, WriteTimeout, IdleTimeout. Контекст отмены передавать SQL и Rust вызовам.
- На уровне SQL использовать `(id, user_id)` в WHERE, когда ресурс принадлежит пользователю.
- Password hash никогда не возвращать API и не логировать.
- Записывать security-critical события в лог без секретных данных: `request_id`, action, user UUID при необходимости, response status; не писать password и тело login.

### 8.3. Транзакции и идемпотентность

Критичный сценарий: клиент отправил взнос, Go его сохранил, но ответ потерялся; мобильное приложение автоматически повторяет запрос с **тем же** UUID Idempotency-Key. Сервер обязан вернуть единственную прежнюю операцию, а не новую. При разных телах с тем же UUID — `409`.

Псевдоалгоритм:

```text
validate Authorization -> user UUID
validate request, portfolio ownership, Idempotency-Key UUID
normalize amount to 2 decimal places, canonical payload, SHA-256 hash
BEGIN
  try INSERT virtual_transactions (..., user_id, portfolio_id, key, hash)
  on UNIQUE conflict: fetch existing row FOR SHARE / properly synchronized read
    if different hash -> ROLLBACK; 409
    else -> COMMIT; return original operation
  if inserted -> COMMIT; return created operation
SELECT total_contributed aggregate (or inside transaction for strict snapshot)
return documented response
```

Согласованность итогового баланса: для обоих путей (новая/повтор) корректно рассчитать сумму в текущем снимке БД. **Не заявлять, что поле текущего баланса в повторном ответе идентично историческому**, если между запросами другие взносы изменили баланс; `id/amount/created_at` неизменны, а `current_total_contributed` может измениться. Либо сохранять и возвращать исторический response snapshot, если спецификация требует побайтно идентичный ответ — тогда реализовать отдельное хранение response JSON. Для MVP выбрать первый вариант и явно описать.

При `SQLSTATE unique_violation` обрабатывать ожидаемый конфликт, не отдавать 500. Тестировать запуск 10 конкурентных запросов с одним ключом и разными телами.

### 8.4. Go → Rust

- Endpoint берётся из `CALCULATION_URL=http://calculation-rust:8081`.
- Контекст 2 сек; `http.Client` с Transport timeout, ограничение тела ответа (например, 512 KiB).
- Rust 422 → Go 422; сетевой timeout/connection refused → Go 503; Rust 5xx → Go 503; malformed Rust JSON → Go 502, диагностическая запись в лог без приватных данных.
- Никакой безусловной повторной отправки финансовых write-запросов.
- Rust вызывается только маршрутом проекций, **не** `POST /transactions` и не `POST /learning/.../attempts`.

### 8.5. Go тесты

- unit: validators, hash password, token claims, access denied, normalizers, idempotency canonicalization.
- repository integration: миграции/ограничения/суммы/внешние ключи.
- HTTP integration: регистрация, логин, `me`, цели, портфель, взнос, попытки, достижения.
- negative auth: отсутствует токен, просроченный, подпись неверна, `alg=none`, другой `aud`.
- isolation: два пользователя, попытки получить чужую цель, портфель, список операций; все должны быть отклонены.
- concurrency: 10 POST с одним ключом, итог ровно одна операция.
- learning: правильность серверной проверки и отсутствие answer keys из read API.
- resilience: отключение Rust не влияет на auth/goals/transactions/learning; projections=503.

---

## 9. Flutter клиент — экраны, навигация и UX

Разработать Android-first с Material 3. Выбрать и зафиксировать один state management (Riverpod или Bloc; по умолчанию **Riverpod**), HTTP client (**Dio**), typed models (`freezed/json_serializable` при доступности; можно ручные DTO с тестами), маршрутизация (**go_router**). Не разводить лишнюю многослойность при MVP; функциональные модули должны быть тестируемыми.

### 9.1. Карта экранов

| Экран | Что показывает | Ключевое действие | Состояния |
|---|---|---|---|
| Splash / session check | Проверка токена | Автопереход | loading/authenticated/unauthenticated |
| Onboarding | Учебный характер и риски | «Продолжить» | локально без API |
| Register | email/password | POST register | loading/validation/error/success |
| Login | email/password | POST login | 401/429/network/loading |
| Home Dashboard | сумма виртуальных взносов, цель, прогресс | переходы к портфелю/обучению | empty/loading/ready/error |
| Goals List | цели пользователя | GET/POST goals | empty/list/error |
| Goal Form | название, сумма, взнос, срок | POST/PATCH goal | validation/saving/saved |
| Portfolio | виртуальные взносы и предупреждение | GET portfolio | empty/ready/offline |
| Add Contribution | сумма условного взноса | POST с Idempotency-Key | pending/success/uncertain/error |
| Transaction History | дата, размер, тип | GET transactions | empty/pagination |
| Projection Form | старт, взнос, срок, ставка | POST projections | loading/503/422/success |
| Projection Result | таблица/график точек + допущения | посмотреть детали | zero/positive/negative scenario |
| Learning List | учебные модули/прогресс | GET modules | loading/ready/error |
| Lesson | текст и тестовые вопросы | GET module | loading/offline |
| Quiz | варианты ответов | POST attempt | validation/saving/result |
| Quiz Result | баллы, PASS/FAIL, достижения | переход назад | success/failed |
| Achievements | полученные награды | GET achievements | empty/ready |
| Profile | email, выход | local logout | authenticated |

### 9.2. UX правила

- На главном экране явно помечать **«Виртуальные средства»**.
- Не объединять сумму взносов и прогнозную стоимость в один показатель.
- При добавлении суммы показывать confirmation: «Добавить виртуальный взнос 1 500,00 ₽?».
- Создавать `Idempotency-Key` **один раз при нажатии подтверждения**, сохранять для сетевого повтора **той же** операции; новое нажатие «Добавить ещё» генерирует новый UUID. После неопределённого исхода timeout предоставить «Повторить проверку/отправку» с тем же ключом. Не генерировать новый ключ автоматически.
- При потере связи ранее загруженная информация может остаться на экране как cached read-only state, но **не отображать неподтверждённый взнос как завершённый**.
- Не складывать пароль/token в plain text. После `401` очищать сессию и переводить на login, сохранив экран пользователя для дальнейшего перехода при желании.
- Все вычислительные экраны отображают «Расчётный сценарий, не прогноз фактической доходности».
- Размеры интерфейса под Android стандартные; поддержка небольших экранов, длинных строк, клавиатуры и landscape хотя бы без критического overflow.
- Для денег ввод через numeric decimal keyboard, но окончательная проверка только серверная. Не терять точность при преобразовании в double: **для денежных строк использовать String**.
- Экран ошибки должен объяснять действия пользователя: повторить, изменить значение, войти, попробовать позже.
- Не включать реальную инвестиционную рекомендацию, обещание прибыли, игровые «серии сделок» и другие risky incentives.

### 9.3. Конфигурация Android networking

Для эмулятора Android адрес API обычно `http://10.0.2.2:8080`, для физического устройства — IP компьютера в LAN, для production — HTTPS URL. Поддержать `--dart-define=API_BASE_URL=...` и конфигурации `dev`/`prod`. **В production использовать только HTTPS**. В debug возможно явное разрешение cleartext **только для dev**; release build не должен разрешать HTTP к произвольным хостам. Проверить AndroidManifest / network security config и описать в README.

### 9.4. Flutter тесты

- Unit: валидаторы, форматирование денежной строки (без double), обработка 401/422/503, DTO serialization.
- Widget: login, form goal, add contribution (disabled pending), projection error, achievements.
- Integration: register → dashboard → goal → contribution → projection → lesson → quiz → achievements, на запущенном тестовом API и чистой тестовой БД.
- Golden screenshots необязательны, но реальные скриншоты работающего приложения обязательны для документации ВКР.

---

## 10. Развёртывание и эксплуатация

### 10.1. Compose

`compose.yaml` включает:

1. `postgres`: закреплённая major версия PostgreSQL, persistent volume, `pg_isready` healthcheck, без публичного порта в production-like профиле; для локального dev разрешить `127.0.0.1:5432:5432` только если свободен порт.
2. `db-migrate`: одноразовый job, ждёт healthy PostgreSQL, выполняет миграции + seed, завершает кодом 0.
3. `calculation-rust`: multi-stage Dockerfile, release binary, не-root пользователь, порт 8081 **только внутри Compose**, healthcheck.
4. `api-go`: multi-stage Dockerfile, non-root, порт 8080, depends on db migrate completion, health/readiness, внутренний `CALCULATION_URL`.

Ни один контейнер не должен иметь `privileged: true`. Секреты через `.env` (не коммитить), `.env.example` содержит исключительно примерные значения и комментарии. Development secrets не использовать в production. Добавить volumes только там, где нужны.

### 10.2. Основные команды, которые агент обязан обеспечить

```bash
cp .env.example .env
make up                   # build + запуск сервиса, миграции, seed
make ps                   # проверить состояние контейнеров
make logs                 # посмотреть логи
make smoke                # health + ключевой API-flow
make test                 # Go + Rust unit tests (+ Flutter, если установлен SDK)
make test-integration     # тесты с отдельной disposable БД
make lint                 # gofmt/vet, cargo fmt/clippy, dart format/analyze
make down                 # останавливает, НЕ удаляя volume по умолчанию
make reset-test-db        # сброс ТОЛЬКО тестовой БД, с защитой от ошибки
```

Команды должны быть реализованы в Makefile или scripts, не оставлены как желаемые. Раздели инсталляцию toolchains и запуск готовых Docker-компонентов. Нельзя молча удалять реальные данные в `make up` или `make down`.

### 10.3. Примеры smoke-запросов

```bash
curl -fsS http://localhost:8080/healthz
curl -fsS http://localhost:8080/readyz
curl -fsS -X POST http://localhost:8080/api/v1/auth/register \
  -H 'Content-Type: application/json' \
  -d '{"email":"tester@example.org","password":"Strong_Test_Pass_123"}'
```

Создать `scripts/smoke.sh`, который выполняет весь сценарий с токеном, динамическими UUID и уникальным тестовым email. Лучше использовать `jq` либо стандартные утилиты, проверять HTTP status и поля ответа, падать при ошибке (`set -euo pipefail`). Все smoke-данные должны быть учебными.

---

## 11. CI/CD: проверки, которые нельзя пропускать

Вариант CI: GitHub Actions, если репозиторий в GitHub, либо GitLab CI для GitLab. Выбери по факту среды, не создавай оба без причины.

**Pipeline:**

1. `contract-lint`: OpenAPI YAML/schema + примеры API, проверка совместимости схем.
2. `go-lint-test`: `gofmt -l` пусто, `go vet ./...`, `go test ./...`, race test для критичных пакетов.
3. `rust-lint-test`: `cargo fmt --check`, `cargo clippy --all-targets -- -D warnings`, `cargo test --all`.
4. `flutter-check`: `dart format --output=none --set-exit-if-changed .`, `flutter analyze`, `flutter test`.
5. `docker-build`: сборка backend образов без запуска prod secrets.
6. `integration`: Compose на временной БД, выполнение migrations, API contract/integration/smoke.
7. `security`: dependency audit (cargo audit, govulncheck и Flutter deps audit при доступности) и поиск случайных секретов; **отчёт информативный, критичные подтверждённые проблемы блокируют merge**.
8. `android-build`: debug APK на CI с Android SDK, без подписи production-ключом. Сохранить APK как артефакт CI; если инфраструктура недоступна — отдельно задокументировать непроведённый шаг.

Зафиксировать версии toolchains воспроизводимым способом (`go.mod`, `rust-toolchain.toml` или CI toolchain, `Cargo.lock`, `pubspec.lock`, Flutter SDK version). Избегать незафиксированных `latest` в production builds. Не добавлять успешные badges без фактической зелёной сборки.

---

## 12. Требования безопасности и тест-план атак

Программная безопасность — не следствие одного Rust. Go и Flutter обязаны защищать данные независимо от выбора языка вычислителя.

### Чек-лист

- [ ] Пароли хешируются Argon2id, plaintext не сохраняется.
- [ ] Нет JWT secret, DB password, токенов в Git и мобильном APK.
- [ ] Все защищённые маршруты требуют корректный Bearer token.
- [ ] Проверяется `alg`, `iss`, `aud`, `exp`; ошибки токена возвращают 401.
- [ ] SQL-запросы параметризованы; нет SQL injection.
- [ ] Владелец ресурса берётся из `sub` токена; IDOR тесты двух пользователей проходят.
- [ ] Rate limiting для регистрации и входа.
- [ ] Внешний ввод валидируется и лимитируется по длине/размеру.
- [ ] Rust сервис недоступен с публичного порта в production-like Compose.
- [ ] Персональные данные не передаются Rust.
- [ ] Пароли и токены не попадают в логи и ошибки.
- [ ] Невозможна двойная регистрация взноса/награды при повторах.
- [ ] Нет вознаграждений за частоту взносов и условную доходность.
- [ ] В мобильном release HTTPS обязателен.
- [ ] Нет утечек правильных ответов учебных заданий.
- [ ] `.env`, DB volume и debug файлы исключены из Git.

### Негативные проверки

- SQL injection-подобные строки в email/title/IDs → безопасный 4xx, схема не меняется.
- Чужой UUID цели/портфеля → 404, утечки нет.
- JWT с пустой/неверной подписью, истёкшим exp, неверным aud → 401.
- Отсутствует Idempotency-Key → 4xx, запись не возникает.
- Один ключ + другое тело → 409, баланс прежний.
- 10 конкурентных запросов с тем же ключом → одна операция и один UUID.
- Сетевой timeout после COMMIT с повтором → ровно одна операция.
- Повтор успешной попытки урока → не более одной выдачи одного достижения.
- Превышение лимита тела → 413/4xx.
- Неверный JSON и JSON number там, где требуется decimal string → 422/4xx.
- Утечка `is_correct`/`password_hash` в JSON → тест должен падать.

---

## 13. Матрица проверяемых требований (связь с главой 2 ВКР)

| Требование ВКР | Реализация | Минимальная проверка |
|---|---|---|
| FR-01 Регистрация и вход | Go Auth + Flutter Forms | register/login/invalid/401 |
| FR-02 Инвестиционная цель | goals CRUD + экран Goals | создать/изменить/чужая цель |
| FR-03 Демо-портфель | SQL portfolio + UI | новый пользователь получает портфель |
| FR-04 Виртуальный взнос | SQL transaction + idempotency | один взнос, повтор, 10 concurrent |
| FR-05 Показатели и прогноз | Go HTTP→Rust decimal algorithm | golden tests + end-to-end |
| FR-06 Учебные модули | learning data + lesson screens | список/контент, ключи ответов скрыты |
| FR-07 Прохождение задания | attempts + scoring + SQL transaction | PASS/FAIL/replay/idempotency |
| FR-08 Достижения/прогресс | achievements + progress API/UI | once only, no money rewards |
| NFR-01 Auth protected routes | Middleware JWT | invalid/no token cases |
| NFR-02 Resource isolation | `user_id` from JWT + SQL ownership | 2 users IDOR cases |
| NFR-03 Idempotency | SQL UNIQUE + request hash | retries/conflicting payloads |
| NFR-04 Validation | Go/Rust strict DTO | malformed amount/months/UUID |
| NFR-05 Rust outage | 2 s HTTP timeout + 503 | kill Rust; transactions still work |
| NFR-06 Auto tests | go/cargo/flutter/CI | real pass/fail commands |
| NFR-07 Latency | load script, baseline measured | p50/p95 + environment recorded |

**Целевой ориентир**, а не заранее достигнутая характеристика: p95 локальных read API без внешних зависимостей ≤ 500 ms при до 10 одновременных пользователей на указанном испытательном стенде; тайм-аут вызова Rust 2 s. Результаты третьей главы заполнять по фактическим замерам, даже если цель не достигнута. Не выдавать обещания измерений за результаты.

---

## 14. Пошаговая реализация (каждый шаг имеет критерии завершения)

> Ко всем этапам добавляется общий критерий: изменения закоммичены по правилам §0.2 (разбивка — в разделе «Коммиты этапа» инструкции), последний коммит — `P<n>: отчёт этапа`, поставлен тег `p<n>-done`.

### P0 — аудит исходного состояния

> **Детально:** [docs/stages/P0-audit.md](docs/stages/P0-audit.md) · **Где работать:** корень репозитория, `docs/`, `docs/adr/`

**Действия:** проверить Git, toolchains, Docker, Android SDK, содержимое repo. Создать структуру, README, `.env.example`, `AGENTS.md`, статус, ADR. Зафиксировать версии ОС/инструментов и выявленные ограничения. Не начинать с UI без API-контрактов.

**Готово, когда:** `git status` чист/контролируем; `README` описывает запуск; статус содержит инфраструктурные prerequisites; `docs/adr/001-service-boundary.md` описывает Go/Rust границу.

### P1 — контракты и миграции

> **Детально:** [docs/stages/P1-contracts-migrations.md](docs/stages/P1-contracts-migrations.md) · **Где работать:** `contracts/`, `db/`, `compose.yaml`

**Действия:** создать OpenAPI для всех Go маршрутов и внутреннего Rust; написать initial migration и seed (3 урока по 3 вопроса, 2 достижения, учебные инструменты при необходимости). Предусмотреть SQL constraints и индексы. Тесты схемы и примеры requests/responses.

**Готово, когда:** миграции применяются к чистой БД и seed повторяем; `psql` показывает все таблицы и constraints; OpenAPI валидируется; SQL изолирован от production данных.

### P2 — Rust вычислительный сервис

> **Детально:** [docs/stages/P2-rust-calculation.md](docs/stages/P2-rust-calculation.md) · **Где работать:** `services/calculation-rust/`

**Действия:** реализовать DTO/validation/forecast/HTTP/health; golden tests; graceful shutdown; Dockerfile. Точность денег и недельные округления не выдумывать — применять §7.

**Готово, когда:** `cargo fmt --check`, `cargo clippy --all-targets -- -D warnings`, `cargo test` проходят; `curl POST /internal/v1/calculate` выдаёт ожидаемые точки; некорректный ввод обрабатывается без panic.

### P3 — Go skeleton + auth

> **Детально:** [docs/stages/P3-go-auth.md](docs/stages/P3-go-auth.md) · **Где работать:** `services/api-go/` (`cmd/api`, `internal/{config,http,auth,users,repository,testutil}`)

**Действия:** router, JSON API, config, SQL connection, JWT, Argon2id, register/login/me, safe logging, HTTP timeouts, health/readiness. Создавать портфель при регистрации в одной SQL transaction.

**Готово, когда:** register/login/me работают; password_hash в БД; все protected routes 401 без токена; тест неверного JWT проходит; `go test ./...` зелёный.

### P4 — goals, portfolio, virtual transactions

> **Детально:** [docs/stages/P4-goals-portfolio-transactions.md](docs/stages/P4-goals-portfolio-transactions.md) · **Где работать:** `services/api-go/internal/{money,goals,portfolios,transactions}`

**Действия:** goals CRUD, portfolio lookup/summary, transaction list, write transaction с Idempotency-Key и request_hash. Включить ownership filter в SQL, SQL uniqueness, тесты гонок.

**Готово, когда:** две отдельные учётные записи видят только свои данные; 10 одновременных POST дают одну операцию; повтор с тем же payload возвращает тот же id; изменение payload даёт 409; баланс верен.

### P5 — Go ↔ Rust интеграция

> **Детально:** [docs/stages/P5-go-rust-integration.md](docs/stages/P5-go-rust-integration.md) · **Где работать:** `services/api-go/internal/{calculation,projections}`, `compose.yaml`

**Действия:** HTTP client, 2-second timeout, Go validation, error mapping, `POST /api/v1/projections`. Запуск в Compose; тест outage, malformed Rust JSON, latency.

**Готово, когда:** прогноз совпадает с golden tests; Rust выключен → 503 не позже 2 s (+ небольшие накладные расходы), остальные маршруты работают; Rust не имеет DB credentials.

### P6 — Learning + achievements

> **Детально:** [docs/stages/P6-learning-achievements.md](docs/stages/P6-learning-achievements.md) · **Где работать:** `services/api-go/internal/{learning,achievements}`

**Действия:** GET modules, GET lesson без answer keys, POST attempts с идемпотентностью, pass score >= 60%, achievements once, progress aggregated. Всё сохранять сервером.

**Готово, когда:** 3 учебных модуля доступны; FAIL не выдаёт достижения; первая успешная сдача выдаёт `FIRST_LESSON_PASSED`; 3 уникальных пройденных модуля — `THREE_LESSONS_PASSED`; повторная попытка не создаёт дублирующую награду.

### P7 — Flutter UX и взаимодействие

> **Детально:** [docs/stages/P7-flutter.md](docs/stages/P7-flutter.md) · **Где работать:** `mobile/`

**Действия:** реализовать все экраны из §9, networking, session state, secure storage, локализацию RU, money string forms, idempotency-key reuse. Настроить dev API_BASE_URL для emulator и физического телефона. Реальные запросы к backend, не fake JSON.

**Готово, когда:** на Android эмуляторе или устройстве можно создать аккаунт, цель и виртуальный взнос; посмотреть прогноз, пройти 3 урока, увидеть 2 достижения; состояние UI не расходится с API; `flutter analyze` и `flutter test` проходят.

### P8 — E2E, безопасность, fault injection

> **Детально:** [docs/stages/P8-e2e-security.md](docs/stages/P8-e2e-security.md) · **Где работать:** `compose.test.yaml`, `scripts/`, `tests/e2e/`, `Makefile`, `docs/TEST_REPORT.md`, `docs/SECURITY.md`

**Действия:** test Compose, smoke acceptance, 2-user isolation, concurrent idempotency, Rust outage, malformed/oversized data, attempt repeat. Собирать логи, не печатать credentials.

**Готово, когда:** все обязательные сценарии автоматизированы, повторяемы и документированы; обнаруженные баги исправлены; нет необоснованно пропущенных критичных проверок.

### P9 — CI/CD, измерения, релиз

> **Детально:** [docs/stages/P9-ci-perf-release.md](docs/stages/P9-ci-perf-release.md) · **Где работать:** `.github/workflows/`, `compose*.yaml`, `scripts/load_test.sh`, `docs/performance/`, `docs/RUNBOOK.md`, `mobile/android/`

**Действия:** pipeline, фиксированные toolchains, release-like Compose, измерения p50/p95, Android APK, скриншоты, dependency audit, документация тестового стенда. Не обещать performance без фактов.

**Готово, когда:** CI зелёный (либо честно указаны недоступные этапы), APK может подключаться к backend, `docs/TEST_REPORT.md` содержит реальные результаты, `docs/RUNBOOK.md` позволяет заново поднять стенд.

### P10 — итоговая приёмка / материалы для ВКР

> **Детально:** [docs/stages/P10-acceptance-thesis.md](docs/stages/P10-acceptance-thesis.md) · **Где работать:** `docs/MVP_ACCEPTANCE.md`, `docs/THESIS_EVIDENCE.md`, `docs/diagram-specs/`, `docs/AI_USAGE_LOG.md`, `scripts/collect-evidence.sh`

**Действия:** выполнить acceptance checklist, архивировать артефакты (без секретов), собрать текстовые спецификации UML/IDEF и фактическую архитектуру, список файлов кода, технические решения, таблицу результатов и скриншоты. Подготовить `docs/THESIS_EVIDENCE.md` со ссылками на коммиты/файлы/логи.

**Готово, когда:** другой разработчик проходит полный сценарий по README на чистом окружении; каждый FR/NFR в таблице §13 связан с тестом; третья глава диплома может опираться на реальную реализацию, а не проектные предположения.

---

## 15. Полный сценарий демонстрации для научного руководителя

Тестовый стенд содержит **пустую чистую БД** (seed только учебный контент). Проводить сценарий без доступа к настоящему брокеру и реальным деньгам.

1. Запустить `make up`; показать `docker compose ps` с healthy сервисами.
2. Открыть приложение Android; показать disclaimer учебного режима.
3. Зарегистрировать новую учебную учётную запись.
4. Перейти в Dashboard; убедиться, что есть пустой виртуальный портфель с суммой `0.00 RUB`.
5. Создать цель «Обучение», target `120000.00`, monthly `3000.00`, months `36`.
6. Добавить виртуальный взнос `1500.00`, показать историю и сумму взносов.
7. Повторить тот же HTTP запрос с **тем же** Idempotency-Key; показать отсутствие второй операции.
8. Создать прогноз для `initial=1500.00, contribution=3000.00, months=36, annual=6.0000`; показать понятные допущения, таблицу/график.
9. Пройти 1-й учебный модуль с успешным результатом; показать первое достижение.
10. Пройти ещё 2 урока; показать 3/3 и второе достижение.
11. Выйти и зайти: состояние целей, взносов, progress и achievements сохранилось в PostgreSQL.
12. Временно остановить Rust-сервис; выполнить прогноз → контролируемая ошибка; открыть портфель/уроки → продолжают работать.
13. Запустить Rust снова; прогноз работает; перезапустить Go и проверить сохранность данных.
14. Создать второго пользователя; попробовать получить портфель первого → 404; показать тестовую проверку.
15. Выполнить тесты и показать `docs/TEST_REPORT.md` с реальными выводами и версиями.

---

## 16. Нагрузочное тестирование и метрики для главы 3

Сделать `scripts/load_test.sh` с `k6`, `hey`, `vegeta` или локальным Go benchmark client — выбрать **один** инструмент и зафиксировать версию. Нельзя сравнивать разные системы на разных машинах без нормализации.

**Стенд:** записать CPU, RAM, ОС, версии Go/Rust/Postgres, Docker, количество рабочих процессов, на какой машине клиент нагрузки, latency сети, размер БД, дату.

**Методика:**
- Разогрев 30–60 с; затем 3 прогона по 60 с на сценарий (либо обоснованный иной регламент, зафиксированный заранее).
- Сценарий A: `GET /api/v1/goals` для авторизованного пользователя, 10 VUs.
- Сценарий B: `GET /api/v1/portfolios/{id}`, 10 VUs.
- Сценарий C: `POST /api/v1/projections` (разные входные параметры), 10 VUs; оценить отдельно от чистых локальных read.
- В каждом прогоне фиксировать total requests, success rate, error rate, throughput RPS, p50/p95/p99, max latency, CPU/memory Go/Rust/Postgres.
- Не генерировать новые реальные операции в тестовой БД без контроля и cleanup. Для POST transactions отдельно тестировать concurrency/idempotency на выделенном пользователе/БД.
- Цель для read A/B: p95 ≤ 500 ms при 10 VUs — это **проверяемая гипотеза**, результат может оказаться хуже. Не скрывать провалы.
- Отказ Rust: `docker compose stop calculation-rust`; измерить latency/код ошибок projection, проверить независимые маршруты.

Сохранить `docs/performance/` с raw логами/CSV и кратким итогом. В третьей главе использовать только измеренные значения, без приблизительных графиков, выданных за эксперимент.

---

## 17. Рекомендованные артефакты для диплома (без автоматического рисования UML/IDEF)

Пользователь самостоятельно построит UML/IDEF0. Агент **не должен создавать рисунки вместо пользователя**. Он обязан поддерживать текстовые спецификации в `docs/diagram-specs/` на основе **фактически реализованного** кода:

- `IDEF0_A-0.md`: функция «Поддержка учебного микроинвестирования»; inputs: параметры цели, виртуальные взносы, ответы; controls: правила валидации, ограничения учебного режима, безопасность, правила achievements; mechanisms: Flutter, Go, Rust, PostgreSQL; outputs: цель/портфель, история, прогноз, результаты обучения, достижения.
- `IDEF0_A0.md`: декомпозиция на управление пользователем, целями, портфелем, прогнозом, обучением, достижениями; для каждой функции перечислить ICOM связи.
- `UML_use_cases.md`: актор «Пользователь»; register/login, goal, portfolio, contribution, projection, lesson, quiz, achievements; без «Брокера».
- `UML_components.md`: Flutter, Go API (Auth/Goals/Portfolio/Learning/Achievements/Calc Client), Rust Calculation, PostgreSQL; протоколы и границы.
- `UML_sequence_contribution.md`: отправка запроса с Idempotency-Key, auth, ownership, SQL transaction, commit, response, retry и 409 alternate flow.
- `UML_sequence_projection.md`: Flutter → Go auth/validate → Rust HTTP → decimal calculation → response; timeout/503 branch.
- `ER_model.md`: десять основных сущностей главы 2 плюс детализированные таблицы quiz_questions/quiz_options/answers, кардинальности, PK/FK/UNIQUE/CHECK.

Не писать в документации «диаграмма изображена на рисунке», пока пользователь не вставит рисунки в ВКР. Это текстовые спецификации, которые пользователь затем отрисует самостоятельно.

---

## 18. Приёмочные чек-листы

### Инфраструктура

- [ ] `make up` создаёт доступный Go backend и внутренний Rust.
- [ ] `docker compose ps` — сервисы healthy.
- [ ] Миграции/seed выполнены без ручного SQL ввода.
- [ ] `make down` не стирает пользовательские данные.
- [ ] После перезапуска данные пользователей сохраняются.
- [ ] `.env` не входит в Git; примеры безопасны.

### Backend

- [ ] Go компилируется, Rust компилируется.
- [ ] Все маршруты есть в OpenAPI и их реальная реализация соответствует схеме.
- [ ] Auth, goals, portfolio, contribution, projection, learning, achievements проходят smoke.
- [ ] Денежные значения в API — decimal strings, нет floating point денег.
- [ ] Ошибки имеют единый формат и request_id.
- [ ] Права доступа проверены двумя пользователями.
- [ ] Идемпотентность записей проверена последовательными и конкурентными запросами.
- [ ] При сбое Rust основные операции Go продолжают работать.

### Мобильный клиент

- [ ] Android APK собирается.
- [ ] Нет fake backend, статического тестового токена, hard-coded пароля.
- [ ] Dev URL API задаётся параметром, release — HTTPS.
- [ ] Все предусмотренные экраны/пользовательские состояния из §9.1 доступны (разрешается объединить визуально родственные экраны без потери сценариев).
- [ ] Нет незавершённых «залипших» загрузок и падений при 401/422/503.
- [ ] Сессия хранится безопасно.
- [ ] Образовательный характер и риски видны пользователю.

### Тестирование и документация

- [ ] `go test ./...`, `cargo test`, `flutter test` проходят там, где установлен SDK.
- [ ] Есть интеграционные проверки с настоящим PostgreSQL.
- [ ] Есть реальные результаты отказа Rust, тесты повторных запросов, IDOR.
- [ ] Есть README с запуском с нуля.
- [ ] Есть TEST_REPORT с командами, exit codes, окружением и датой.
- [ ] Есть реальные скриншоты/логи работы для практической главы ВКР.
- [ ] ИИ-инструмент и роль его участия фиксируются в рабочем журнале, чтобы затем корректно оформить применение генеративного ИИ согласно актуальному регламенту университета.

---

## 19. Формат отчёта агента после КАЖДОГО этапа

Агент отвечает в таком виде (конкретные данные, не общие слова):

```markdown
### Этап Pn — <название>
**Статус:** PASS / PARTIAL / FAIL
**Реализовано:** <файлы, функции, эндпоинты, миграции>
**Архитектурные изменения:** <если есть, ссылка на ADR>
**Команды проверки:**
- `...` → exit code 0 / 1, краткий результат
- `...` → ...
**Демонстрация:** <точная команда и ожидаемый HTTP/UI результат>
**Коммиты:** <короткий hash — сообщение, по одному на строку; тег p<n>-done>; `git status` чист
**Остаточные дефекты/риски:** <серьёзность, что не сделано>
**Следующий этап:** Pn+1
```

Если тест не выполнялся, писать «НЕ ЗАПУСКАЛОСЬ», а не «PASS». Если SDK отсутствует — фиксировать конкретный blocker, можно продолжать доступные части работы.

---

## 20. Стартовая команда агенту

Скопировать в первый запрос в Codex/Claude Code вместе с этим файлом в корне репозитория:

> Прочитай `AGENT_IMPLEMENTATION_PLAN_MICROINVEST_GO_RUST.md` целиком. Это основной инженерный контракт. Для каждого этапа используй детальную инструкцию из `docs/stages/` (карта в §0.1). Начни с аудита репозитория (P0), затем последовательно реализуй P1–P10, не меняя утверждённые архитектурные границы Flutter → Go → PostgreSQL + Rust stateless. Не ограничивайся описаниями: создавай запускаемый код, миграции, тесты, Docker Compose, README и CI. После каждого этапа запускай проверки, фиксируй фактические результаты в `docs/IMPLEMENTATION_STATUS.md` и `docs/TEST_REPORT.md`. Если инструмента нет — документируй blocker и продолжай остальное, не утверждая, что тесты пройдены. Приоритет: функциональная завершённость, безопасность, идемпотентность, точные десятичные расчёты. Это только учебный симулятор; реальные деньги/брокерские операции запрещены. UML и IDEF0 не рисуй — подготовь только текстовые спецификации для ручного построения. Начинай с P0 и P1, затем следуй плану без ложных отчётов об успехе.

---

## 21. Нюансы согласования с текстом ВКР

1. Во второй главе заявлены Flutter, Go API, Rust stateless, PostgreSQL и Compose — это **фиксированная архитектура**; если агент существенно меняет её, нужно сначала обновить ADR и затем согласовать текст ВКР, а не замалчивать расхождение.
2. В главе 2 указывались сущности `User`, `InvestmentGoal`, `Portfolio`, `VirtualTransaction`, `Instrument`, `PortfolioPosition`, `LearningModule`, `QuizAttempt`, `AchievementDefinition`, `UserAchievement`. В этом плане добавлены `quiz_questions`, `quiz_options` и `quiz_attempt_answers` как **детализация** модели, необходимая для проверяемых заданий. Это потребуется отразить в итоговой ER-модели.
3. Во второй главе установлен уровень 2 секунды для Go→Rust. Настоящее время ответа API следует **измерить**, не объявляя заранее выполненным требованием.
4. Начисления основаны только на результате обучения. Любые продуктовые «выигрыши», streaks, лутбоксы, награды за объём денег или количество операций запрещены в MVP.
5. Вторая глава описывает только плановую архитектуру, третья должна фиксировать фактические исходники, реальную среду исполнения, результаты тестов и внедрения/опытного развёртывания.
6. При использовании генеративного ИИ учитывать замечание научного руководителя о необходимости оформлять его применение по действующему регламенту; не пытаться обходить проверку или скрывать происхождение материалов.
7. Требования к организации, в интересах которой ведётся ВКР, **не оправдывают фиктивные интеграции**. Не выдавать учебный стенд за внедрённый в ФГБНУ ФНАЦ ВИМ без реального подтверждения.

---

**Конец мастер-плана.**
