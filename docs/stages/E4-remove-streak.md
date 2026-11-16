# E4 — Отказ от серии дней (стрика)

> **Тип:** доработка после v1.0-mvp (решение владельца от 2026-11-16: «серию дней не делаем»).
> **Причина:** E2 противоречит §21 п.4 мастер-плана («streaks … запрещены в MVP»). Расхождение было вынесено на согласование в P10; владелец выбрал отключить функцию, а не менять текст ВКР.
> **Зависит от:** [E2](E2-learning-streak.md) (что удаляется), [E3](E3-green-modern-design.md) (виджеты серии в дизайн-системе), [P10](P10-acceptance-thesis.md).
> **Следующий этап:** [E5 — курс инвестирования](E5-investing-course.md)
> **Где работать:** `db/migrations/000004_*`, `db/content/course/_course.json`, `db/scripts/`, `contracts/`, `services/api-go/internal/{learning,achievements,streak,users,repository,server,apperr,httpx,testutil}`, `mobile/lib/`, `mobile/test/`, `mobile/integration_test/`, `tests/e2e/`, `tests/contract/`, документация.

---

## 1. Цель

Убрать серию дней полностью — из БД, API, Go, Flutter, тестов и документации, — так, чтобы система вернулась к правилу §21 п.4: награды только за результат обучения, без механик ежедневного удержания.

## 2. Решения

1. **Миграции не переписываются.** `000003_learning_streak` уже применена на стендах; удаление — новой миграцией `000004_remove_learning_streak.{up,down}.sql`. `up` удаляет `learning_activity_days`, `users.time_zone`, `users.time_zone_changed_at`, ограничение `quiz_attempts_id_user_key`, выданные `STREAK_*` из `user_achievements` и сами определения `STREAK_*`. `down` восстанавливает схему 000003 (данные дней и выданные серии не восстанавливаются — это записать в комментарии).
2. **Часовой пояс пользователя** нужен был только серии → удаляется вместе с `PATCH /api/v1/me`. `GET /me` возвращает прежний профиль P3 (без `time_zone`).
3. **Ответ попытки** теряет поле `streak`. Это несовместимое изменение контракта; мобильный клиент — единственный потребитель и меняется в том же этапе. Версия API в пути (`/api/v1`) не меняется: публичных внешних клиентов нет (ADR-002).
4. Коды ошибок `TIME_ZONE_CHANGE_LIMIT` (429) удаляются из `apperr`, `httpx`, OpenAPI и Flutter.
5. Решение фиксируется в `docs/adr/002-remove-learning-streak.md`; E2 в STATUS остаётся PASS как история, с пометкой «отменён в E4».

## 3. Проверки

- `000001 → 000004` up, затем down 000004 → up 000004 → 0; `assert_seed`, `assert_constraints` → OK (без объектов серии).
- Integration: попытка не создаёт строк, которых больше нет; `AttemptResult` не содержит `streak` (проверка ключей ответа); `PATCH /me` → 405/404 по маршрутизатору; `GET /learning/streak` → 404.
- `grep -ri "streak\|time_zone"` по `services/`, `mobile/lib`, `contracts/`, `tests/` → пусто (кроме миграций 000003/000004 и исторических документов).
- `make lint`, `make test`, `make test-integration`, `make test-e2e-docker`, `make acceptance`, Flutter integration test → 0.

## Коммиты этапа

| # | Сообщение | Содержимое |
|---|---|---|
| 1 | `E4.1: ADR-002, миграция, контракт и Go без серии` | ADR, `000004_*`, `_course.json` без `STREAK_*`, seed, `assert_*`, `openapi.yaml`, examples, удалить `internal/streak`, правки `learning`, `achievements`, `users`, `repository`, `server`, тесты, `tests/e2e`. Одним коммитом: миграция без Go-изменений ломает integration-тесты (§0.2 п.3 — каждый коммит рабочий) |
| 2 | `E4.2: Flutter без серии` | удалить `features/streak`, виджеты, профиль, главную, тесты, integration test, `flutter_timezone` |
| 3 | `E4.3: документация без серии` | README, ARCHITECTURE, SECURITY, DESIGN, diagram-specs |
| 4 | `E4: отчёт этапа` + тег `e4-done` | STATUS, TEST_REPORT |

## Definition of Done

- [ ] Серии нет ни в одном слое; поиск по коду пуст (кроме истории миграций и документов прошлых этапов).
- [ ] Миграция 000004 проходит на БД с данными E2 (integration-тест или ручной прогон на копии стенда): пользователи, попытки и прочие достижения сохраняются.
- [ ] Все обязательные команды → 0.
- [ ] §21 п.4 больше не нарушается; это отражено в `MVP_ACCEPTANCE.md` (в E7).
