# P2 — Rust Calculation Service

> **Мастер-план:** §2 (границы), §4.2 (деньги), §7 (математика и golden tests), §11 п.3, §14 P2.
> **Зависит от:** [P1](P1-contracts-migrations.md) (`contracts/calculation-openapi.yaml`, `contracts/fixtures/projection_golden.json`)
> **Следующий этап:** [P3 — Go skeleton + auth](P3-go-auth.md)
> **Где работать:** `services/calculation-rust/`, сервис `calculation-rust` в `compose.yaml`.

---

## 1. Цель этапа

Stateless HTTP-сервис, который по 4 параметрам детерминированно строит помесячный прогноз в `rust_decimal::Decimal`, валидирует ввод без `panic`, отдаёт ошибки в едином формате §4.3 и собирается в маленький non-root образ.

## 2. Структура

```text
services/calculation-rust/
├── Cargo.toml
├── Cargo.lock                 # коммитится
├── rust-toolchain.toml        # [toolchain] channel = "1.8x.0", components = ["rustfmt","clippy"]
├── Dockerfile
├── .dockerignore              # target/
├── src/
│   ├── main.rs        # env, tracing, bind, graceful shutdown, --healthcheck
│   ├── lib.rs         # pub mod ...; pub fn app() -> Router
│   ├── api.rs         # маршруты, лимиты, маппинг ошибок
│   ├── model.rs       # DTO + строгий парсинг decimal-строк
│   ├── validation.rs  # диапазоны
│   ├── forecast.rs    # чистая calculate()
│   └── error.rs       # DomainError, ApiError -> Response
└── tests/
    ├── golden.rs      # читает ../../contracts/fixtures/projection_golden.json
    ├── http_api.rs    # tower::ServiceExt::oneshot по Router
    └── properties.rs  # proptest
```

## 3. Зависимости (`Cargo.toml`)

```toml
[dependencies]
axum = "0.7"                    # закрепить точную версию через Cargo.lock
tokio = { version = "1", features = ["rt-multi-thread", "macros", "signal", "net"] }
tower = "0.4"
tower-http = { version = "0.5", features = ["limit", "timeout", "trace", "request-id"] }
serde = { version = "1", features = ["derive"] }
serde_json = "1"
rust_decimal = "1"
thiserror = "1"
tracing = "0.1"
tracing-subscriber = { version = "0.3", features = ["json", "env-filter"] }

[dev-dependencies]
proptest = "1"
http-body-util = "0.1"

[profile.release]
lto = true
codegen-units = 1
panic = "abort"   # panic недопустим, но если случится — процесс перезапустится, а не зависнет
```

`#![forbid(unsafe_code)]` в `lib.rs`; в CI `clippy -D warnings` + `#![deny(clippy::unwrap_used, clippy::expect_used)]` для не-тестового кода.

## 4. Модель и строгий парсинг (`model.rs`, `validation.rs`)

```rust
#[derive(Deserialize)]
#[serde(deny_unknown_fields)]
pub struct CalculateRequestRaw {
    pub initial_amount: String,        // JSON number здесь => ошибка десериализации => 422
    pub periodic_contribution: String,
    pub months: u32,                   // строка/дробь/отрицательное => 422
    pub annual_rate_percent: String,
}
```

Почему `String`, а не `Decimal` с serde-фичей: `rust_decimal` с `serde-float`/`serde-arbitrary-precision` принимает JSON number, а контракт требует **строку**. Парсим сами:

1. Проверка regex-эквивалентом (без зависимости `regex` — ручной разбор): деньги `^(0|[1-9][0-9]{0,11})(\.[0-9]{1,2})?$`, ставка `^-?(0|[1-9][0-9]?)(\.[0-9]{1,4})?$`.
2. `Decimal::from_str_exact` (не `from_str` — он молча округляет).
3. Диапазоны (§4.2): `initial 0.00..=1_000_000_000.00`, `contribution 0.00..=1_000_000.00`, `months 1..=600`, `rate -50.0000..=50.0000`.
4. Ошибка возвращает `field` → `details.field` в ответе.

Ошибка axum `Json` extractor по умолчанию отдаёт свой текст и 400/415/422 — **заменить** собственным extractor-обёрткой или `Bytes` + `serde_json::from_slice`, чтобы любое нарушение давало единый JSON-формат ошибки:
- синтаксически битый JSON → `400 VALIDATION_ERROR` (или 422 — выбрать одно и записать в контракт);
- неверный тип/лишнее поле/диапазон → `422 VALIDATION_ERROR`;
- не `application/json` → `415` или `422` (зафиксировать).

## 5. Алгоритм (`forecast.rs`)

```rust
pub fn calculate(input: &ValidInput) -> Result<Forecast, DomainError> {
    let hundred = Decimal::ONE_HUNDRED;
    let twelve = Decimal::from(12u32);
    let q = input.rate.checked_div(hundred).and_then(|r| r.checked_div(twelve))
        .ok_or(DomainError::OutOfRange)?;
    let growth = Decimal::ONE.checked_add(q).ok_or(DomainError::OutOfRange)?;

    let mut v = input.initial;               // V0 = P0 — НЕ округлять внутри цикла
    let mut points = Vec::with_capacity(input.months as usize + 1);
    points.push(point(0, input.initial, v)?);
    for m in 1..=input.months {
        v = v.checked_mul(growth).and_then(|x| x.checked_add(input.contribution))
             .ok_or(DomainError::OutOfRange)?;
        if v < Decimal::ZERO { v = Decimal::ZERO; }        // max(0, …)
        let s = input.initial.checked_add(
            input.contribution.checked_mul(Decimal::from(m)).ok_or(DomainError::OutOfRange)?)
            .ok_or(DomainError::OutOfRange)?;
        points.push(point(m, s, v)?);
    }
    ...
}

fn money_out(d: Decimal) -> Result<String, DomainError> {
    let mut r = d.round_dp_with_strategy(2, RoundingStrategy::MidpointAwayFromZero);
    r.rescale(2);                                   // всегда ровно 2 знака: "300.00"
    if r > MAX_MONEY { return Err(DomainError::OutOfRange); }   // 999_999_999_999.99
    Ok(r.to_string())
}
```

Замечания:
- `q = r/12` для ставок вроде `7` — бесконечная дробь; `Decimal` хранит 28 значащих цифр, это и есть «достаточная точность». Записать в документацию.
- Худший случай: `P0=1e9`, `rate=+50`, `n=600` → значение ~`4·10^19` — в `Decimal` помещается, но **не помещается** в формат `MoneyOut` (12 цифр целой части) → `422 OUT_OF_RANGE`. Это правило документируется в контракте (решение из P1 §3). Альтернатива (поднять лимит формата для прогноза) — только через ADR.
- `annual_rate_percent` в ответе — `rescale(4)` → `"6.0000"`; `months` — эхо.
- `total_contributed` = `S_n`; `estimated_final_value` = последняя точка.
- Нулевая ставка: `V_n == P0 + n*C` **точно** (проверяется тестом).

## 6. HTTP (`api.rs`, `main.rs`)

- `POST /internal/v1/calculate`, `GET /healthz` → `{"status":"ok"}`.
- `DefaultBodyLimit::max(16 * 1024)` → превышение `413` в едином формате.
- `TimeoutLayer` (например, 1 s — меньше, чем таймаут Go 2 s).
- Логи JSON через `tracing-subscriber` (`RUST_LOG`), поле `request_id` из заголовка `X-Request-ID`, если пришёл. **Не логировать тело запроса.**
- `main.rs`: адрес из `CALC_BIND_ADDR` (default `0.0.0.0:8081`); `axum::serve(...).with_graceful_shutdown(shutdown_signal())` (SIGTERM + Ctrl+C).
- Подкоманда `--healthcheck`: делает `GET http://127.0.0.1:8081/healthz` через `tokio::net::TcpStream` (минимальный HTTP/1.0-запрос) и возвращает exit 0/1 — нужно потому, что в distroless нет `curl`.
- Никаких переменных окружения с БД/JWT. Сервис их не читает и не должен получать.

## 7. Тесты

| Файл | Что проверяет |
|---|---|
| `tests/golden.rs` | Кейсы 1–5 из §7.3 по общему fixture: точное равенство строк, количество точек `months+1` |
| `tests/golden.rs` | Кейс 6: `n=600`, все комбинации граничных значений (`P0∈{0,1e9}`, `C∈{0,1e6}`, `rate∈{-50,0,50}`) → либо `Ok`, либо `OutOfRange`, **без panic** |
| `tests/http_api.rs` | Кейс 7: `"12.345"`, `"abc"`, `"NaN"`, `12.5` (number), `"-1.00"`, `months=0/601/"12"`, `rate="50.0001"`, лишнее поле, пустое тело, 17 KiB тела → 4xx с единым форматом и `details.field` |
| `tests/properties.rs` | Кейс 8: при `rate=0` `S(n+1)-S(n)==C` и `V==S`; кейс 9: два вызова → побайтно одинаковый JSON |
| `forecast.rs` (unit) | отрицательная ставка: `V1=990.00`; clamp в 0 при `rate=-50` и `C=0` не уходит ниже нуля |

Формат fixture (пример):

```json
[{"name":"zero_rate_contrib_only",
  "input":{"initial_amount":"0.00","periodic_contribution":"100.00","months":3,"annual_rate_percent":"0"},
  "expect":{"total_contributed":"300.00","estimated_final_value":"300.00",
            "points":[[0,"0.00","0.00"],[1,"100.00","100.00"],[2,"200.00","200.00"],[3,"300.00","300.00"]]}}]
```

(структуру `points` выбрать удобную и одинаковую для Rust и Go.)

## 8. Dockerfile

```dockerfile
FROM rust:1.8x-slim AS build            # версия = rust-toolchain.toml
WORKDIR /src
COPY Cargo.toml Cargo.lock rust-toolchain.toml ./
RUN mkdir src && echo "fn main(){}" > src/main.rs && cargo build --release --locked && rm -rf src
COPY src ./src
RUN touch src/main.rs && cargo build --release --locked

FROM gcr.io/distroless/cc-debian12:nonroot
COPY --from=build /src/target/release/calculation-rust /app/calculation-rust
USER nonroot
EXPOSE 8081
ENTRYPOINT ["/app/calculation-rust"]
```

В `compose.yaml`:

```yaml
  calculation-rust:
    build: ./services/calculation-rust
    environment: { CALC_BIND_ADDR: "0.0.0.0:8081", RUST_LOG: info }
    expose: ["8081"]                 # НЕ ports:
    read_only: true
    healthcheck:
      test: ["CMD", "/app/calculation-rust", "--healthcheck"]
      interval: 10s
      timeout: 3s
      retries: 5
```

Для ручной проверки на хосте — временный override (`compose.dev.yaml`) с `ports: ["127.0.0.1:8081:8081"]`, либо `docker compose exec`/`run` с curl-контейнером в той же сети.

## 9. Проверка

```bash
cd services/calculation-rust
cargo fmt --check
cargo clippy --all-targets -- -D warnings
cargo test --all
docker compose build calculation-rust && docker compose up -d calculation-rust
docker run --rm --network microinvest_default curlimages/curl:8.x -sS \
  -X POST http://calculation-rust:8081/internal/v1/calculate \
  -H 'Content-Type: application/json' \
  -d '{"initial_amount":"100.00","periodic_contribution":"100.00","months":1,"annual_rate_percent":"12.0000"}'
# ожидается estimated_final_value "201.00", total_contributed "200.00", 2 точки
docker compose ps        # calculation-rust healthy, PORTS пусто
```

## Коммиты этапа

Тяжёлая логика (точная арифметика, строгий парсинг) — делить по модулям; в каждом коммите `cargo fmt --check && cargo clippy --all-targets -- -D warnings && cargo test` → exit 0.

| # | Сообщение | Содержимое |
|---|---|---|
| 1 | `P2.1: каркас crate calculation-rust` | `Cargo.toml`, `Cargo.lock`, `rust-toolchain.toml`, `.dockerignore`, `lib.rs`, `error.rs`, `main.rs` (env, логи, graceful shutdown, `/healthz`) |
| 2 | `P2.2: строгие DTO и валидация входа` | `model.rs`, `validation.rs` + unit-тесты парсинга денег/ставки/срока |
| 3 | `P2.3: алгоритм прогноза и golden tests` | `forecast.rs`, `tests/golden.rs`, `tests/properties.rs` (кейсы 1–6, 8–9) |
| 4 | `P2.4: HTTP API, лимиты и единый формат ошибок` | `api.rs`, `tests/http_api.rs` (кейс 7, 413, лишние поля) |
| 5 | `P2.5: Docker-образ и сервис в compose` | `Dockerfile`, `--healthcheck`, блок `calculation-rust` в `compose.yaml`, `OUT_OF_RANGE` в контракте |
| 6 | `P2: отчёт этапа` + тег `p2-done` | STATUS, TEST_REPORT (вывод команд) |

## 10. Definition of Done

- [ ] `cargo fmt --check`, `cargo clippy --all-targets -- -D warnings`, `cargo test --all` → exit 0 (вывод в TEST_REPORT).
- [ ] Golden 1–9 проходят, fixture общий с Go.
- [ ] Нет `unwrap/expect/panic!` на пути обработки внешнего ввода.
- [ ] JSON number в денежном поле → 422; лишнее поле → 422; 17 KiB → 413.
- [ ] Образ non-root, healthcheck зелёный, порт не опубликован.
- [ ] Graceful shutdown проверен (`docker compose stop` → лог завершения, exit 0).
- [ ] Правило `OUT_OF_RANGE` для прогноза задокументировано в `calculation-openapi.yaml`.

## 11. Чего не делать

- Округлять `V_m` на каждом шаге («недельные/месячные округления» не выдумывать — §14 P2).
- Принимать или логировать любые пользовательские идентификаторы.
- Добавлять БД, кэш, Redis, gRPC.
