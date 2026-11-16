# Детальные инструкции по этапам P0–P10 и доработкам E1–E7

Мастер-план: [`AGENT_IMPLEMENTATION_PLAN_MICROINVEST_GO_RUST.md`](../../AGENT_IMPLEMENTATION_PLAN_MICROINVEST_GO_RUST.md) — источник требований.
Эти файлы описывают, **как** выполнить каждый этап: какие файлы создать, какой код/SQL писать, какие тесты и команды запускать, как понять, что этап закрыт.

## Как пользоваться

1. Открыть `docs/IMPLEMENTATION_STATUS.md`, найти первый этап не в статусе PASS.
2. Открыть его инструкцию ниже, проверить раздел «Зависит от».
3. Работать в каталогах из строки «Где работать».
4. Выполнять работу по разделу «Коммиты этапа»: **после каждого пункта — коммит** (`P<n>.<k>: ...`), тест и код — в одном коммите, сборка в каждом коммите рабочая.
5. Закрыть все пункты «Definition of Done», записать отчёт по формату §19 мастер-плана, сделать коммит `P<n>: отчёт этапа` и тег `p<n>-done`.

Полные правила коммитов — §0.2 мастер-плана. Кратко:

```bash
git status                          # нет лишнего
git add <конкретные пути>
git diff --cached --stat            # нет .env, target/, build/, ключей
git commit -m "P4.5: идемпотентная запись виртуального взноса" \
           -m "Проверки: go test ./internal/transactions/... → exit 0"
# в конце этапа:
git commit -m "P4: отчёт этапа" && git tag p4-done
```

Объём этапов (по числу коммитов): P0 ≈ 3, P1 ≈ 5, P2 ≈ 6, P3 ≈ 8, P4 ≈ 7, P5 ≈ 6, P6 ≈ 6, P7 ≈ 14, P8 ≈ 9+, P9 ≈ 9, E1 ≈ 9, E2 ≈ 8, E3 ≈ 9, P10 ≈ 6, E4 ≈ 6, E5 ≈ 8, E6 ≈ 3, E7 ≈ 4.

**Доработки E1–E3** (заказ владельца 2026-11-12) выполняются после P9 и до P10, в порядке E1 → E2 → E3. Нумерация коммитов — `E<n>.<k>: …`, тег — `e<n>-done`.

**Доработки E4–E7** (заказ владельца 2026-11-16) выполняются после P10: E4 (отказ от серии дней) → E5 (курс инвестирования) → E6 (circuit breaker) → E7 (повторная приёмка v1.1).

## Этапы

| Этап | Инструкция | Где работать | Ключевой результат |
|---|---|---|---|
| P0 | [P0-audit.md](P0-audit.md) | корень, `docs/`, `docs/adr/` | Git, версии инструментов, ADR-001, каркас документации |
| P1 | [P1-contracts-migrations.md](P1-contracts-migrations.md) | `contracts/`, `db/`, `compose.yaml` | OpenAPI ×2, миграция, seed, golden-fixture |
| P2 | [P2-rust-calculation.md](P2-rust-calculation.md) | `services/calculation-rust/` | Rust-сервис прогноза + golden tests + образ |
| P3 | [P3-go-auth.md](P3-go-auth.md) | `services/api-go/` (config, http, auth, repository) | Каркас Go, JWT, Argon2id, register/login/me, health |
| P4 | [P4-goals-portfolio-transactions.md](P4-goals-portfolio-transactions.md) | `services/api-go/internal/{money,goals,portfolios,transactions}` | Цели, портфель, идемпотентные взносы |
| P5 | [P5-go-rust-integration.md](P5-go-rust-integration.md) | `services/api-go/internal/{calculation,projections}`, `compose.yaml` | `POST /projections`, 2 s, 503/502 |
| P6 | [P6-learning-achievements.md](P6-learning-achievements.md) | `services/api-go/internal/{learning,achievements}` | Уроки, оценка, достижения |
| P7 | [P7-flutter.md](P7-flutter.md) | `mobile/` | Android-клиент, все экраны §9.1 |
| P8 | [P8-e2e-security.md](P8-e2e-security.md) | `compose.test.yaml`, `scripts/`, `tests/e2e/`, `Makefile` | Автотесты §12, fault injection, TEST_REPORT |
| P9 | [P9-ci-perf-release.md](P9-ci-perf-release.md) | `.github/workflows/`, `scripts/load_test.sh`, `docs/performance/` | CI, замеры p50/p95, APK, RUNBOOK |
| E1 | [E1-learning-course.md](E1-learning-course.md) | `db/`, `contracts/`, `services/api-go/internal/{learning,achievements}`, `mobile/lib/features/learning/` | Курс: 5 разделов, 17 уроков, карточки, разбор ответов |
| E2 | [E2-learning-streak.md](E2-learning-streak.md) | `db/`, `services/api-go/internal/{learning,streak,users}`, `mobile/` | Стрик обучения, часовой пояс, достижения за серии |
| E3 | [E3-green-modern-design.md](E3-green-modern-design.md) | `mobile/lib/core/theme/`, `mobile/lib/**/presentation/`, `docs/DESIGN.md` | Зелёная дизайн-система, путь курса, тёмная тема |
| P10 | [P10-acceptance-thesis.md](P10-acceptance-thesis.md) | `docs/MVP_ACCEPTANCE.md`, `docs/THESIS_EVIDENCE.md`, `docs/diagram-specs/` | Приёмка, трассировка FR/NFR, материалы ВКР |
| E4 | [E4-remove-streak.md](E4-remove-streak.md) | `db/`, `contracts/`, `services/api-go/`, `mobile/` | Серия дней удалена (ADR-002) |
| E5 | [E5-investing-course.md](E5-investing-course.md) | `db/`, `contracts/`, `services/api-go/internal/{learning,achievements}`, `mobile/lib/features/learning/` | Несколько курсов, курс «Уроки великих инвесторов» |
| E6 | [E6-calculation-circuit-breaker.md](E6-calculation-circuit-breaker.md) | `services/api-go/internal/calculation/`, `tests/e2e/` | Circuit breaker Go→Rust |
| E7 | [E7-reacceptance.md](E7-reacceptance.md) | `docs/` | Повторная приёмка v1.1 |

## Граф зависимостей

```text
P0 → P1 ─┬→ P2 ──────────────┐
         └→ P3 → P4 ─┬→ P5 ←─┘
                     └→ P6
             P5 + P6 → P7 → P8 → P9 → E1 → E2 → E3 → P10 → E4 → E5 → E6 → E7
```

P2 и P3 можно вести параллельно после P1.
