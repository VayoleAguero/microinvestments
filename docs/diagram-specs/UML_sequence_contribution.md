# UML — диаграмма последовательности «Виртуальный взнос»

Сверено: 2026-11-13, коммит `5521048`. Основание:

- `mobile/lib/features/portfolio/` (контроллер взноса);
- `services/api-go/internal/auth/middleware.go:13` (`RequireAuth`);
- `services/api-go/internal/transactions/handler.go:78` (`Create`), `service.go:45` (`Contribute`), `repository.go:90–172` (`Contribute`, `contributeOnce`);
- `repository/db.go:39` (`WithTx`, READ COMMITTED).

## Участники

1. `:Flutter App` — экран взноса и `ContributionController`.
2. `:Auth Middleware` — `auth.RequireAuth`.
3. `:Transactions Handler` — `transactions.Handler.Create`.
4. `:Transactions Service` — `transactions.Service.Contribute`.
5. `:Repository` — `transactions.Repository`.
6. `:PostgreSQL`.

## Основной поток: новая операция → 201

1. Пользователь вводит сумму и подтверждает в диалоге «Добавить виртуальный взнос …?».
2. Flutter App генерирует `Idempotency-Key` (UUID v4) и сохраняет его до получения окончательного ответа.
3. Flutter App → Auth Middleware: `POST /api/v1/portfolios/{id}/transactions` с заголовками `Authorization: Bearer <JWT>` и `Idempotency-Key`, тело `{"amount":"1500.00","operation_type":"CONTRIBUTION"}`.
4. Auth Middleware проверяет подпись, `iss`, `aud`, `exp` и помещает `user_id` в контекст. → Handler.
5. Handler выполняет проверки по порядку: ключ (422) → UUID портфеля в пути (422) → строгий JSON (400, 413, 422) → наличие полей (422).
6. Handler → Service: `Contribute(user_id, portfolio_id, key, input)`.
7. Service:
   - разбирает сумму в копейки `int64` и проверяет диапазон 0.01–1000000.00 (422);
   - проверяет `operation_type` (422);
   - вычисляет `request_hash = SHA-256("v1\n" user_id \n portfolio_id \n CONTRIBUTION \n сумма)`.
8. Service → Repository: `Contribute(row)`.
9. Repository → PostgreSQL: `BEGIN` (READ COMMITTED).
10. Repository → PostgreSQL: `SELECT 1 FROM portfolios WHERE id=$1 AND user_id=$2 FOR SHARE` → строка найдена.
11. Repository → PostgreSQL: `INSERT INTO virtual_transactions … ON CONFLICT (user_id, idempotency_key) DO NOTHING RETURNING …` → строка вставлена, `Created = true`.
12. Repository → PostgreSQL: `SELECT COALESCE(SUM(amount),0) … WHERE portfolio_id=$1 AND user_id=$2` → текущая сумма взносов.
13. Repository → PostgreSQL: `COMMIT`.
14. Repository → Service → Handler: `{transaction, total, created: true}`.
15. Handler → Flutter App: **201 Created** `{transaction:{id, amount, operation_type, created_at}, current_total_contributed}`.
16. Flutter App показывает «Взнос добавлен», «Всего внесено …», забывает ключ и обновляет портфель.

## alt «Повтор с тем же ключом и тем же телом» → 200

Повтор после обрыва связи или параллельный дубль:

- Шаг 11: `INSERT … ON CONFLICT DO NOTHING` не вставляет строку (0 строк).
- Шаг 11a: Repository → PostgreSQL: `SELECT … request_hash FROM virtual_transactions WHERE user_id=$1 AND idempotency_key=$2` → существующая операция.
- Шаг 11b: сохранённый `request_hash` = новому → `Created = false`.
- Шаги 12–14 те же. Сумма — текущий снимок, она может быть больше, если между повторами были другие взносы.
- Шаг 15: **200 OK** с тем же `transaction.id` и `created_at`. Второй операции нет.

Во Flutter: при таймауте или обрыве (состояние Uncertain) кнопка «Повторить» отправляет **тот же** ключ и ту же сумму.

## alt «Тот же ключ, другое тело» → 409

- Шаг 11b: `request_hash` отличается → `ErrIdempotencyConflict`.
- Repository → PostgreSQL: `ROLLBACK`.
- Handler → Flutter App: **409** `IDEMPOTENCY_CONFLICT`. Сумма портфеля не меняется.

## alt «Чужой или несуществующий портфель» → 404

- Шаг 10: `SELECT … FOR SHARE` не находит строку (портфель принадлежит другому `user_id`) → `repository.ErrNotFound`.
- `ROLLBACK`. Handler → Flutter App: **404** `NOT_FOUND`. Ответ не отличается от ответа на несуществующий портфель.
- Владение проверяется **до** сравнения ключа, поэтому по ключу нельзя узнать о чужих операциях.

## alt «Нет или неверный токен» → 401

- Шаг 4: Auth Middleware → Flutter App: **401** `UNAUTHORIZED`, Handler не вызывается. Flutter удаляет токен и переходит на экран входа.

## Примечание: гонка ключей

Если строка с ключом исчезла между `INSERT` и `SELECT` (каскадное удаление) или `UNIQUE` сработал вне `ON CONFLICT`, транзакция повторяется один раз (`errKeyRace`, `repository.go:90–101`). Проверяют это тесты `TestConcurrentSameKeySameBody`, `TestConcurrentSameKeyDifferentBodies` и `TestNFR03_TenConcurrentSameKey`.
