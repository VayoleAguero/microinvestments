# P4 — Цели, портфель, виртуальные взносы (идемпотентность)

> **Мастер-план:** §4.2 (деньги), §5.2–5.5, §6.1, §6.3–6.4, §8.2–8.3, §8.5, §12, §14 P4.
> **Зависит от:** [P3](P3-go-auth.md) (auth middleware, DecodeStrict, ошибки, testutil)
> **Следующий этап:** [P5 — Go ↔ Rust](P5-go-rust-integration.md)
> **Где работать:** `services/api-go/internal/{money,goals,portfolios,transactions,repository}/`.

---

## 1. Цель этапа

CRUD целей с изоляцией пользователей, просмотр портфеля и истории, запись виртуального взноса с `Idempotency-Key` + `request_hash`, корректная под конкурентной нагрузкой. **Rust здесь не вызывается** (§2, §8.4).

## 2. Новые пакеты и файлы

| Путь | Содержание |
|---|---|
| `internal/money/money.go` | `Parse(s string) (Kopecks, error)`, `Kopecks.String()`, лимиты; без `float64` |
| `internal/money/money_test.go` | таблица валидных/невалидных строк |
| `internal/http/pagination.go` | `ParsePage(r) (limit, offset int, err)` |
| `internal/goals/{service,handler,repository}.go` | POST/GET/GET{id}/PATCH |
| `internal/portfolios/{service,handler,repository}.go` | GET list, GET {id} c агрегатом |
| `internal/transactions/{service,handler,repository,hash}.go` | GET list, POST с идемпотентностью |
| `*_integration_test.go` | изоляция, гонки, идемпотентность |

## 3. Деньги в Go

```go
type Kopecks int64   // 1_000_000_000.00 RUB = 1e11 коп. — в int64 с запасом

var moneyRe = regexp.MustCompile(`^(0|[1-9][0-9]{0,11})(\.[0-9]{1,2})?$`)

func Parse(s string) (Kopecks, error) // "15" -> 1500, "15.0" -> 1500, "15.5" -> 1550
func (k Kopecks) String() string      // всегда "%d.%02d"
```

- В SQL передавать **строку** `k.String()` с явным приведением `$1::numeric`; читать как `amount::text` (у `numeric(14,2)` текст уже с 2 знаками) и прогонять через `Parse` для единообразия.
- Агрегат: `COALESCE(SUM(amount), 0)::numeric(16,2)::text` → `"0.00"` при пустом журнале.
- Сложение в Go — с проверкой переполнения (хотя при лимитах §4.2 его не будет).

## 4. Цели

| Операция | SQL (суть) | Правила |
|---|---|---|
| Create | `INSERT INTO goals (user_id, title, target_amount, contribution_amount, period_months) VALUES ($1..$5) RETURNING ...` | `user_id` из ctx; `title` trim, 1..100 символов; лимиты §4.2 |
| List | `... WHERE user_id=$1 ORDER BY created_at DESC, id DESC LIMIT $2+1 OFFSET $3` | `has_more` = вернулось `limit+1` |
| Get | `... WHERE id=$1 AND user_id=$2` | нет строки → 404 |
| Patch | `UPDATE goals SET title=COALESCE($3,title), ..., updated_at=now() WHERE id=$1 AND user_id=$2 RETURNING ...` | 0 строк → 404 |

PATCH DTO — указатели (`*string`, `*int`). Правила: пустой объект `{}` → 422; явный `null` → 422 (отличать «нет поля» от `null` через `json.RawMessage` или кастомный тип `Optional[T]`); лишние поля → 422.

Невалидный UUID в path → 422 (решение P1 §3). Чужой UUID → 404.

## 5. Портфели

- `GET /portfolios`: `SELECT ... FROM portfolios WHERE user_id=$1 ORDER BY created_at, id` (+ пагинация для единообразия).
- `GET /portfolios/{id}`:

```sql
SELECT p.id, p.title, p.base_currency,
       COALESCE(SUM(t.amount),0)::numeric(16,2)::text AS total_contributed,
       COUNT(t.id) AS transaction_count
FROM portfolios p
LEFT JOIN virtual_transactions t ON t.portfolio_id = p.id
WHERE p.id = $1 AND p.user_id = $2
GROUP BY p.id;
```

`disclaimer` — константа «Все суммы и операции виртуальные».

- `GET /portfolios/{id}/transactions`: сначала проверка владения (`SELECT 1 FROM portfolios WHERE id=$1 AND user_id=$2`), иначе 404; затем `ORDER BY created_at DESC, id DESC LIMIT/OFFSET`.

## 6. Взнос — ядро этапа

### 6.1. Валидация до БД

1. `Idempotency-Key` есть и это UUID → иначе `422 VALIDATION_ERROR`, `details.field="Idempotency-Key"` (единообразно 422; если выбрали 400 — везде 400).
2. Тело: `{"amount": "...", "operation_type": "CONTRIBUTION"}`, strict decode, лимиты `0.01..1_000_000.00`.
3. `portfolio_id` из path — UUID.

### 6.2. Канонический хэш (`hash.go`)

```go
func RequestHash(userID, portfolioID uuid.UUID, op string, amount Kopecks) string {
    canon := strings.Join([]string{
        "v1", userID.String(), portfolioID.String(), op, amount.String(),
    }, "\n")
    sum := sha256.Sum256([]byte(canon))
    return hex.EncodeToString(sum[:])
}
```

`Idempotency-Key` в хэш **не входит**. `"15"`, `"15.0"`, `"15.00"` → один хэш (unit-тест).

### 6.3. Транзакция

```go
tx, _ := db.BeginTx(ctx, nil)           // READ COMMITTED
defer tx.Rollback()

// 1. владение (FOR SHARE — портфель не исчезнет до COMMIT)
SELECT 1 FROM portfolios WHERE id=$1 AND user_id=$2 FOR SHARE   -- нет → 404

// 2. попытка вставки
INSERT INTO virtual_transactions (portfolio_id,user_id,amount,operation_type,idempotency_key,request_hash)
VALUES ($1,$2,$3::numeric,$4,$5,$6)
ON CONFLICT (user_id, idempotency_key) DO NOTHING
RETURNING id, amount::text, operation_type, created_at;

// 3a. вставлено → created=true
// 3b. 0 строк → конкурент уже вставил (ON CONFLICT ждёт его COMMIT):
SELECT id, portfolio_id, amount::text, operation_type, created_at, request_hash
FROM virtual_transactions WHERE user_id=$1 AND idempotency_key=$2;
//     hash != наш → 409 IDEMPOTENCY_CONFLICT (баланс не меняется)
//     hash == наш → created=false

// 4. текущий баланс в той же транзакции
SELECT COALESCE(SUM(amount),0)::numeric(16,2)::text FROM virtual_transactions WHERE portfolio_id=$1;
tx.Commit()
// 201 если created, иначе 200
```

Почему это корректно: в READ COMMITTED `INSERT ... ON CONFLICT DO NOTHING` при конкурентной незакоммиченной вставке с тем же ключом **ждёт** её завершения; следующий `SELECT` — новый оператор с новым снимком, поэтому видит закоммиченную строку. Если же конкурент откатился — наша вставка проходит. Отдельная ветка на `23505` нужна только как страховка (например, при иной формулировке запроса) — её тоже обработать как «конфликт», а не 500.

Особый случай: тот же ключ, но **другой портфель** этого же пользователя → хэш отличается → 409 (портфель входит в хэш).

## 7. Тесты

**Unit:** `money.Parse` (табл. `"0.01"✓, "1000000.00"✓, "1000000.01"✗ для взноса, "01.00"✗, "1.234"✗, "1e3"✗, " 1.00"✗, "-1"✗, ""✗`), хэш-канонизация, пагинация (`limit=0/101/abc`, `offset=-1`).

**Integration** (`-tags=integration -race`):

| Тест | Ожидание |
|---|---|
| CRUD цели | 201 → GET 200 → PATCH title → другие поля не изменились, `updated_at` вырос |
| Изоляция (2 пользователя A, B) | B: GET/PATCH цели A → 404; GET портфеля A → 404; GET transactions A → 404; POST transaction в портфель A → 404 и `count(*)` не изменился |
| Новый пользователь | ровно 1 портфель, `total_contributed="0.00"`, `transaction_count=0` |
| Один взнос | 201, баланс = сумма |
| Повтор тем же ключом | 200, тот же `id` и `created_at`, строк 1 |
| `"15"` затем `"15.00"` тем же ключом | 200 (одинаковая нормализованная сумма) |
| Тот же ключ, другая сумма | 409, баланс прежний |
| Нет ключа / ключ не UUID | 4xx, строк 0 |
| 10 горутин, один ключ, одно тело (`sync.WaitGroup` + общий старт через канал) | 1×201 + 9×200, все `id` равны, строк 1 |
| 10 горутин, один ключ, разные тела | 1×201, остальные 409 (или 200 у совпавших), строк 1 |
| «потерянный ответ»: POST, игнорировать ответ, повторить | одна строка |
| История | порядок `created_at DESC, id DESC`, пагинация без дублей и пропусков |
| SQL-инъекции в `title` (`'; DROP TABLE goals;--`) | сохраняется как текст, схема цела |

## 8. Проверка

```bash
cd services/api-go
go vet ./... && go test ./...
go test -tags=integration -race -count=1 ./internal/transactions/... ./internal/goals/... ./internal/portfolios/...
# ручная демонстрация повтора:
KEY=$(uuidgen)
curl -sS -X POST localhost:8080/api/v1/portfolios/$PID/transactions -H "Authorization: Bearer $T" \
  -H "Idempotency-Key: $KEY" -H 'Content-Type: application/json' -d '{"amount":"1500.00","operation_type":"CONTRIBUTION"}' -w '\n%{http_code}\n'
# повтор → 200, тот же id
```

## Коммиты этапа

Ядро этапа (идемпотентная транзакция) — **отдельным коммитом** с собственными тестами, чтобы его было легко ревьюить и откатывать. В каждом коммите `go vet` + `go test ./...` зелёные; для 5–6 дополнительно `-tags=integration -race`.

| # | Сообщение | Содержимое |
|---|---|---|
| 1 | `P4.1: денежный тип Kopecks без float` | `internal/money` + табличные тесты |
| 2 | `P4.2: цели — CRUD с проверкой владельца` | `internal/http/pagination.go`, `internal/goals/*` + integration (CRUD, PATCH частичный, 404 чужой) |
| 3 | `P4.3: портфели и агрегат взносов` | `internal/portfolios/*` + тесты (`"0.00"` у нового пользователя) |
| 4 | `P4.4: история виртуальных операций` | `GET .../transactions`, пагинация, порядок |
| 5 | `P4.5: идемпотентная запись виртуального взноса` | `transactions/hash.go`, транзакция `INSERT … ON CONFLICT`, 201/200/409 + unit-тесты хэша |
| 6 | `P4.6: тесты изоляции и конкурентности` | 2 пользователя, 10 горутин с одним ключом, «потерянный ответ», SQL-инъекции |
| 7 | `P4: отчёт этапа` + тег `p4-done` | STATUS, TEST_REPORT, решения 201/200 и «текущий баланс» в `ARCHITECTURE.md` |

## 9. Definition of Done

- [ ] Все маршруты §6.3–6.4 реализованы и совпадают с OpenAPI (имена полей, коды).
- [ ] Ни один `float64` не участвует в обработке денег (`grep -rn float64 internal/money internal/transactions` пусто).
- [ ] Все запросы к пользовательским ресурсам содержат `user_id` в `WHERE`.
- [ ] Изоляция двух пользователей подтверждена тестами.
- [ ] 10 конкурентных POST → 1 строка; повтор → тот же id; иной payload → 409; баланс верен.
- [ ] `go test -race` зелёный; результаты в TEST_REPORT.
- [ ] В `ARCHITECTURE.md` описано: 201/200, текущий (не исторический) баланс в ответе на повтор.

## 10. Чего не делать

- `SELECT` существования ключа **до** транзакции как единственная защита.
- Хранить отдельное поле «баланс» в `portfolios`.
- Автоматически «покупать» инструменты на сумму взноса (§5.4).
- Начислять какие-либо награды за взносы (§5.8, §21 п.4).
