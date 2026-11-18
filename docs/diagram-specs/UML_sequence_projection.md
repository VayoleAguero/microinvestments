# UML — диаграмма последовательности «Расчётный сценарий (прогноз)»

Сверено: 2026-11-16 (E7, после E6). Основание:

- `services/api-go/internal/projections/handler.go:47` (`Create`), `:71` (`validate`);
- `projections/service.go:65` (`Project`), `:85` (`validate`), `:105` (`mapCalcError`);
- `calculation/breaker.go` (`Breaker.Calculate`, `FailureThreshold = 5`, `OpenDuration = 5 s`), `server/build.go:56` (сервис прогнозов получает breaker);
- `calculation/client.go:21–28` (тайм-ауты), `:121–178` (`Calculate`), `calculation/verify.go:19` (`verify`);
- Rust `services/calculation-rust/src/api.rs:33–80` (маршруты, `calculate_handler`), `forecast.rs:38` (`calculate`).

## Участники

1. `:Flutter App` — экраны `/projection` и `/projection/result`.
2. `:Auth Middleware`.
3. `:Projections Handler`.
4. `:Projections Service`.
5. `:Goals Repository` — только если передан `goal_id`.
6. `:Circuit Breaker` — `calculation.Breaker` (E6), тот же интерфейс `Calculate`, что у клиента.
7. `:Calc Client` — `calculation.Client`.
8. `:Rust API` — axum `calculate_handler`.
9. `:Forecast` — `forecast::calculate`.

PostgreSQL в основном потоке не участвует: расчёт ничего не записывает.

## Основной поток → 200

1. Flutter App → Auth Middleware: `POST /api/v1/projections` с телом `{"initial_amount":"1500.00","periodic_contribution":"3000.00","months":36,"annual_rate_percent":"6.0000"}` и Bearer JWT.
2. Auth Middleware проверяет JWT. → Handler.
3. Handler: строгий JSON (400, 413, 422), затем проверка типов и наличия полей (422).
4. Handler → Service: `Project(user_id, input)`.
5. Service: `validate` разбирает и нормализует данные: деньги в копейки, ставка 4 знака, `"6"` → `"6.0000"`. Диапазоны:
   - стартовая сумма 0–1000000000.00;
   - взнос 0–1000000.00;
   - срок 1–600 мес.;
   - ставка от −50 до 50 %.

   Выход за диапазон → **422**, и Rust **не вызывается**.
6. *opt* `goal_id` передан: Service → Goals Repository: `Get(user_id, goal_id)`. Не найден → **404**, Rust не вызывается. Значения цели в расчёт не подставляются.
7. Service → Circuit Breaker: `Calculate(input)`. В состоянии closed Breaker передаёт вызов дальше: Breaker → Calc Client: `Calculate(input)`. Общий бюджет `Timeout = 2 s`, `DialTimeout = 500 ms`, повторов нет.
8. Calc Client → Rust API: `POST http://calculation-rust:8081/internal/v1/calculate` с 4 каноническими полями и `X-Request-ID`. Токен и данные пользователя не передаются.
9. Rust API:
   - проверяет `Content-Type` и размер тела ≤ 16 КиБ (413);
   - разбирает JSON (400 или 422);
   - валидирует поля (422 `VALIDATION_ERROR` с `field`).
10. Rust API → Forecast: `calculate(valid_input)`:
    - месячная ставка = годовая / 1200;
    - для m = 1..months: `value = value × (1 + r) + взнос`, отрицательная стоимость обнуляется;
    - `contributed = P0 + m·C`;
    - всё на `rust_decimal`, переполнение → `OutOfRange`.
11. Forecast → Rust API: `months + 1` точек, `total_contributed`, `estimated_final_value`.
12. Rust API → Calc Client: **200** JSON.
13. Calc Client:
    - проверяет `Content-Type`, строго разбирает JSON, размер ≤ 512 КиБ;
    - `verify`: эхо входа совпадает, точек `months + 1` по порядку, точка 0 = P0, `S_m = P0 + m·C` в копейках, итог = последней точке, инвариант нулевой ставки.
14. Calc Client → Breaker (сбрасывает счётчик отказов) → Service → Handler: `Forecast`.
15. Handler → Flutter App: **200** `{… points[37], total_contributed, estimated_final_value, disclaimer}`. Дисклеймер добавляет Go.
16. Flutter App показывает график (взносы и расчётная стоимость), итоги и закреплённый дисклеймер.

## alt «Rust недоступен: тайм-аут, отказ соединения, DNS, 5xx» → 503

- Шаг 8: `c.http.Do` возвращает ошибку (контейнер остановлен, зависание > 2 s) или Rust отвечает ≥ 500 → `ErrUnavailable`.
- Service: `mapCalcError` → `apperr.CalculationUnavailable`.
- Handler → Flutter App: **503** `CALCULATION_UNAVAILABLE`. Текст ошибки Rust клиенту не передаётся.
- Flutter App показывает «Расчёт временно недоступен» и кнопку «Повторить». Портфель, цели и уроки работают, потому что Rust в них не участвует.
- Breaker считает `ErrUnavailable` подряд. Отмена запроса клиентом отказом не считается; 422, 502 и успех сбрасывают счётчик.
- Измерено:
  - остановленный контейнер → 503 примерно за 0,5–0,67 s (DialTimeout; acceptance E7 611 мс, нагрузка D p50 503 мс, замер P9 до E6);
  - зависший Rust → 503 за 2,002 s (`TestRustHangingGives503WithinBudget`).

## alt «Цепь разомкнута» (E6) → 503 без вызова Rust

- Условие: 5 отказов `ErrUnavailable` подряд → состояние **open**, в лог одна строка `WARN calculation_circuit state=open` (без данных пользователя).
- Шаг 7: Breaker → Service сразу `ErrCircuitOpen` (оборачивает `ErrUnavailable`), Calc Client и Rust не вызываются. Service → Handler → Flutter App: **503** `CALCULATION_UNAVAILABLE`, тот же ответ, что и выше.
- Через 5 s → **half-open**: один пробный вызов идёт в Rust, остальные одновременные сразу получают 503. Проба успешна → **closed**; проба неуспешна → снова **open** на 5 s.
- Измерено (`TestE6_CircuitBreaker`, E6): 5 отказов по ~502 мс, следующие 503 — за ~1 мс; после запуска Rust прогноз снова 200 через 3,8 s.

## alt «Ответ Rust нарушает контракт» → 502

- Шаг 13: неожиданный код (например, 413), не JSON, лишние поля, неверное число точек, расхождение суммы взносов или тело > 512 КиБ → `ErrBadGateway`.
- Service пишет в лог `calculation_contract_violation` (`request_id`, `check`).
- Handler → Flutter App: **502** `BAD_GATEWAY`.

## alt «Rust отклонил вход» → 422

- Шаг 9 или 10: Rust → Calc Client: **422** `VALIDATION_ERROR` (`field`) или `OUT_OF_RANGE` (результат не помещается в 12 цифр целой части).
- Service: `VALIDATION_ERROR` → 422 с полем, сообщение Go; `OUT_OF_RANGE` → 422 `OUT_OF_RANGE`.
- Handler → Flutter App: **422**, Flutter подсвечивает поле.

## alt «Нет токена» → 401

- Шаг 2: Auth Middleware → Flutter App: **401**, Rust не вызывается.
