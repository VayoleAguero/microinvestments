# Текстовые спецификации диаграмм (§17)

Здесь только текстовые описания. Рисунки UML, IDEF0 и ER строит автор ВКР самостоятельно, по этим спецификациям. Все спецификации составлены по **фактическому** коду и сверены 2026-11-13 на коммите `5521048` (P10.3) и повторно 2026-11-16 после доработок E4–E6 (E7.3): серия дней удалена, добавлены курсы и circuit breaker. У каждого элемента указан файл, на котором он основан.

| Файл | Диаграмма | Источник истины |
|---|---|---|
| [`IDEF0_A-0.md`](IDEF0_A-0.md) | IDEF0, контекстная A-0 | весь проект |
| [`IDEF0_A0.md`](IDEF0_A0.md) | IDEF0, декомпозиция A0 (6 функций) | пакеты `services/api-go/internal/*`, экраны `mobile/lib/features/*` |
| [`UML_use_cases.md`](UML_use_cases.md) | UML, варианты использования | `contracts/openapi.yaml`, маршруты Flutter |
| [`UML_components.md`](UML_components.md) | UML, компоненты | `compose.yaml`, пакеты Go и Rust |
| [`UML_sequence_contribution.md`](UML_sequence_contribution.md) | UML, последовательность: виртуальный взнос | `internal/transactions/*` |
| [`UML_sequence_projection.md`](UML_sequence_projection.md) | UML, последовательность: прогноз | `internal/projections`, `internal/calculation`, Rust `api.rs` и `forecast.rs` |
| [`ER_model.md`](ER_model.md) | ER-модель | `db/migrations/000001–000005_*.up.sql` |

При изменении кода спецификацию нужно сверить заново и обновить дату и коммит.
