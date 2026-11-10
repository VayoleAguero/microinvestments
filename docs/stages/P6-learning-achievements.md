# P6 — Обучение, тесты и достижения

> **Мастер-план:** §5.6–5.8, §6.6, §8.5 (learning), §12 (утечки ответов, повторы наград), §14 P6, §21 п.4.
> **Зависит от:** [P1](P1-contracts-migrations.md) (seed), [P3](P3-go-auth.md) (auth), паттерн идемпотентности из [P4](P4-goals-portfolio-transactions.md)
> **Следующий этап:** [P7 — Flutter](P7-flutter.md)
> **Где работать:** `services/api-go/internal/learning/`, `services/api-go/internal/achievements/`.

---

## 1. Цель этапа

Пользователь читает опубликованные уроки, отправляет ответы на тест, сервер сам оценивает их, идемпотентно сохраняет попытку и **в той же транзакции** выдаёт достижения за обучение. Ключи ответов никогда не покидают сервер.

## 2. Файлы

| Путь | Содержание |
|---|---|
| `internal/learning/dto.go` | **публичные** DTO без `is_correct` |
| `internal/learning/repository.go` | SQL чтения модулей, вопросов, вариантов; запись попытки |
| `internal/learning/service.go` | валидация ответов, оценка, хэш, транзакция |
| `internal/learning/handler.go` | 4 маршрута |
| `internal/achievements/service.go` | `AwardForLessons(ctx, tx, userID, attemptID) ([]Achievement, error)` |
| `internal/achievements/handler.go` | `GET /api/v1/achievements` |
| `internal/learning/*_integration_test.go` | сценарии ниже |

## 3. Чтение

**`GET /learning/modules`:**

```sql
SELECT m.id, m.slug, m.title, m.display_order,
       EXISTS (SELECT 1 FROM quiz_attempts a
               WHERE a.user_id = $1 AND a.module_id = m.id AND a.passed) AS passed
FROM learning_modules m
WHERE m.is_published
ORDER BY m.display_order;
```

`status`: `passed` / `not_started` (если появится промежуточный `failed` — добавить в OpenAPI до реализации).

**`GET /learning/modules/{id}`:** модуль (только `is_published`, иначе 404) + вопросы `ORDER BY display_order` + варианты `ORDER BY display_order`.

Защита от утечки ключей — структурная:
- в SQL для публичного чтения **не выбирать** `is_correct` вообще;
- публичные DTO (`PublicOption{ID, Label}`) не имеют поля для правильности;
- внутренняя структура для оценки (`gradingOption{ID, QuestionID, IsCorrect}`) живёт в другом файле и никогда не сериализуется (нет json-тегов, тип не экспортируется).

## 4. Отправка попытки

### 4.1. Валидация

1. `Idempotency-Key` — UUID.
2. Модуль существует и опубликован → иначе 404.
3. Загрузить ключ оценки: `SELECT o.id, o.question_id, o.is_correct FROM quiz_options o JOIN quiz_questions q ON q.id=o.question_id WHERE q.module_id=$1`.
4. `answers`: длина == числу вопросов модуля; нет дубликатов `question_id`; каждый `question_id` из модуля; каждый `option_id` принадлежит своему `question_id`. Нарушение → `422 VALIDATION_ERROR`, `details.field="answers[i].option_id"` и т.п. Максимум элементов — число вопросов (лимит объектов §6.1).

### 4.2. Оценка и хэш

```go
score := count(correct answers); total := len(questions)
passed := score*100 >= total*cfg.PassPercent      // PASS_PERCENT=60 → 2 из 3
```

Хэш: `sha256("v1\n" + userID + "\n" + moduleID + "\n" + sorted("qid:oid") joined by "\n")` — сортировка по `question_id`, чтобы порядок ответов в JSON не влиял.

### 4.3. Транзакция

```text
BEGIN
  SELECT 1 FROM users WHERE id=$user FOR UPDATE         -- сериализует попытки одного пользователя
  INSERT INTO quiz_attempts (...) ON CONFLICT (user_id, idempotency_key) DO NOTHING RETURNING id, created_at
  если вставлено:
     INSERT INTO quiz_attempt_answers ... (по одной строке на вопрос)
     если passed: new := achievements.AwardForLessons(tx, user, attempt_id)
     COMMIT → 201 {attempt_id, module_id, score, total, passed, new_achievements: new}
  если конфликт:
     SELECT * FROM quiz_attempts WHERE user_id=$1 AND idempotency_key=$2
     hash != → ROLLBACK → 409 IDEMPOTENCY_CONFLICT
     hash == → new := SELECT ... FROM user_achievements WHERE source_attempt_id = existing.id
              COMMIT → 200 с прежним результатом и тем же списком new_achievements
```

Зачем `FOR UPDATE` по строке пользователя: две параллельные успешные сдачи разных модулей в READ COMMITTED обе увидят «2 пройдено» и ни одна не выдаст `THREE_LESSONS_PASSED`. Блокировка строки пользователя делает подсчёт последовательным. Блокировка короткая и только на одного пользователя.

### 4.4. Выдача достижений

```sql
SELECT count(DISTINCT a.module_id)
FROM quiz_attempts a JOIN learning_modules m ON m.id = a.module_id
WHERE a.user_id = $1 AND a.passed AND m.is_published;
```

- `≥1` → `INSERT INTO user_achievements (user_id, achievement_code, source_attempt_id) VALUES ($1,'FIRST_LESSON_PASSED',$2) ON CONFLICT (user_id, achievement_code) DO NOTHING RETURNING ...`
- `≥3` → то же для `THREE_LESSONS_PASSED`.
- `RETURNING` даёт только **новые** записи → это и есть `new_achievements`.

Правила §5.8/§21: награды только за прохождение тестов; ни за просмотр урока, ни за взносы, ни за «серии».

## 5. Прогресс и достижения

**`GET /learning/progress`:**

```json
{"total_modules":3,"passed_modules":1,"progress_percent":33}
```

`progress_percent = passed*100/total` (целочисленное деление; при `total=0` → 0). Тип и правило округления — в OpenAPI.

**`GET /achievements`:**

```sql
SELECT d.code, d.title, d.description, ua.earned_at
FROM achievement_definitions d
LEFT JOIN user_achievements ua ON ua.achievement_code = d.code AND ua.user_id = $1
ORDER BY d.code;
```

Ответ: `items[{code,title,description,unlocked:bool,earned_at|null}]`. `earned_at` стабилен между запросами (берётся из БД).

## 6. Тесты (integration)

| Тест | Ожидание |
|---|---|
| Список модулей | 3 опубликованных, по `display_order`, все `not_started` у нового пользователя |
| Неопубликованный модуль (вставить в тесте) | не в списке, `GET {id}` → 404 |
| **Утечка ключей** | рекурсивный обход JSON ответов `GET /modules`, `GET /modules/{id}`, `POST attempts`, `GET progress`: нет ключей `is_correct`, `correct`, `correct_option_id`, `answer` — тест падает при нахождении |
| 3/3 верно | 201, `passed=true`, `new_achievements=[FIRST_LESSON_PASSED]` |
| 2/3 | `passed=true` (граница 60%) |
| 1/3 | `passed=false`, `new_achievements=[]`, в `user_achievements` 0 строк |
| Повтор тем же ключом | 200, тот же `attempt_id`, тот же `new_achievements`, `count(quiz_attempts)` не вырос |
| Тот же ключ, другие ответы | 409 |
| Повторная успешная сдача модуля 1 новым ключом | 201, `new_achievements=[]`, достижений по-прежнему 1 |
| Пройти 3 модуля | на третьем `new_achievements=[THREE_LESSONS_PASSED]` |
| 3 модуля параллельно (3 горутины) | в итоге оба достижения, без дублей |
| Ответы не на все вопросы / дубликат / чужой option / option другого вопроса | 422, попытка не создана |
| Прогресс | 0 → 33 → 66 → 100 |
| Пользователь B | не видит прогресс/достижения A; `attempt` A недоступен |

## 7. Проверка

```bash
cd services/api-go
go test ./internal/learning/... ./internal/achievements/...
go test -tags=integration -race -count=1 ./internal/learning/... ./internal/achievements/...
# вручную: пройти тест через curl, получить достижения
curl -sS localhost:8080/api/v1/learning/modules/$MID -H "Authorization: Bearer $T" | jq . | grep -i correct  # пусто
```

## Коммиты этапа

| # | Сообщение | Содержимое | Проверка |
|---|---|---|---|
| 1 | `P6.1: чтение учебных модулей без ключей ответов` | `learning/dto.go`, чтение в `repository.go`, `GET /modules`, `GET /modules/{id}` + тест на утечку `is_correct` | `go test`, integration |
| 2 | `P6.2: валидация и серверная оценка ответов` | валидация `answers`, подсчёт `score/passed`, канонический хэш + unit-тесты (граница 2/3) | `go test ./internal/learning/...` |
| 3 | `P6.3: идемпотентная запись попытки теста` | транзакция с `FOR UPDATE` пользователя, `ON CONFLICT`, 201/200/409 | integration |
| 4 | `P6.4: достижения за обучение и прогресс` | `achievements/*`, `source_attempt_id`, `GET /achievements`, `GET /learning/progress` | integration |
| 5 | `P6.5: интеграционные тесты обучения и наград` | FAIL/PASS/повторы/3 модуля/параллельные сдачи/изоляция | `-tags=integration -race` |
| 6 | `P6: отчёт этапа` + тег `p6-done` | STATUS, TEST_REPORT, `source_attempt_id` в `ARCHITECTURE.md` | — |

## 8. Definition of Done

- [ ] 3 модуля доступны; ключи ответов не появляются ни в одном ответе (автотест).
- [ ] FAIL не выдаёт наград; первая успешная сдача → `FIRST_LESSON_PASSED`; 3 уникальных модуля → `THREE_LESSONS_PASSED`.
- [ ] Повторы по ключу и повторные сдачи не дублируют попытки/награды; иной payload → 409.
- [ ] Параллельные сдачи не теряют `THREE_LESSONS_PASSED`.
- [ ] Порог из `PASS_PERCENT`, формула `score*100 >= total*60` покрыта граничным тестом.
- [ ] Использование `source_attempt_id` описано в `ARCHITECTURE.md` (уточнение к §5.8).

## 9. Чего не делать

- Доверять `score`/`passed`, присланным клиентом.
- Возвращать «правильный ответ» после FAIL (это тоже утечка ключа при повторной попытке).
- XP, серии, рейтинги, награды за взносы.
