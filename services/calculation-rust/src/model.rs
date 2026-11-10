//! DTO внутреннего контракта и строгий разбор входного JSON.
//!
//! Вход разбирается вручную из `serde_json::Value`, чтобы:
//! - отклонять JSON number в денежных полях (контракт требует строки);
//! - отклонять неизвестные поля (Rust не должен принимать user_id, email, токены);
//! - сообщать точное имя поля в `details.field`.

use rust_decimal::Decimal;
use serde::Serialize;
use serde_json::{Map, Value};

use crate::error::DomainError;
use crate::validation::{check_months, parse_money, parse_rate, MAX_CONTRIBUTION, MAX_INITIAL};

pub const F_INITIAL: &str = "initial_amount";
pub const F_CONTRIBUTION: &str = "periodic_contribution";
pub const F_MONTHS: &str = "months";
pub const F_RATE: &str = "annual_rate_percent";
const ALLOWED_FIELDS: [&str; 4] = [F_INITIAL, F_CONTRIBUTION, F_MONTHS, F_RATE];

/// Проверенный вход расчёта.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct ValidInput {
    pub initial: Decimal,
    pub contribution: Decimal,
    pub months: u32,
    pub rate_percent: Decimal,
}

impl ValidInput {
    /// Разбирает и проверяет JSON-объект запроса.
    pub fn from_json(value: &Value) -> Result<Self, DomainError> {
        let obj = value
            .as_object()
            .ok_or_else(|| DomainError::validation("body"))?;
        if let Some(unknown) = obj.keys().find(|k| !ALLOWED_FIELDS.contains(&k.as_str())) {
            return Err(DomainError::validation(unknown.as_str()));
        }
        let initial = parse_money(string_field(obj, F_INITIAL)?, F_INITIAL, MAX_INITIAL)?;
        let contribution = parse_money(
            string_field(obj, F_CONTRIBUTION)?,
            F_CONTRIBUTION,
            MAX_CONTRIBUTION,
        )?;
        let months = match obj.get(F_MONTHS) {
            Some(Value::Number(n)) => n
                .as_u64()
                .ok_or_else(|| DomainError::validation(F_MONTHS))?,
            _ => return Err(DomainError::validation(F_MONTHS)),
        };
        let months = check_months(months, F_MONTHS)?;
        let rate_percent = parse_rate(string_field(obj, F_RATE)?, F_RATE)?;
        Ok(Self {
            initial,
            contribution,
            months,
            rate_percent,
        })
    }
}

fn string_field<'a>(obj: &'a Map<String, Value>, field: &str) -> Result<&'a str, DomainError> {
    match obj.get(field) {
        Some(Value::String(s)) => Ok(s.as_str()),
        _ => Err(DomainError::validation(field)),
    }
}

/// Точка прогноза в ответе API.
#[derive(Debug, Clone, PartialEq, Eq, Serialize)]
pub struct PointDto {
    pub month: u32,
    pub total_contributed: String,
    pub estimated_value: String,
}

/// Ответ `POST /internal/v1/calculate`.
#[derive(Debug, Clone, PartialEq, Eq, Serialize)]
pub struct ForecastDto {
    pub initial_amount: String,
    pub periodic_contribution: String,
    pub months: u32,
    pub annual_rate_percent: String,
    pub total_contributed: String,
    pub estimated_final_value: String,
    pub points: Vec<PointDto>,
}

#[cfg(test)]
mod tests {
    use super::*;
    use serde_json::json;

    fn base() -> Value {
        json!({"initial_amount":"1000.00","periodic_contribution":"500.00","months":12,"annual_rate_percent":"6.0000"})
    }

    #[test]
    fn parses_valid_input() {
        let v = ValidInput::from_json(&base());
        assert!(v.is_ok());
        assert_eq!(v.map(|v| v.months), Ok(12));
    }

    #[test]
    fn rejects_unknown_field_with_its_name() {
        let mut v = base();
        v["email"] = json!("x@example.org");
        assert_eq!(
            ValidInput::from_json(&v),
            Err(DomainError::validation("email"))
        );
    }

    #[test]
    fn rejects_json_number_for_money() {
        let mut v = base();
        v["initial_amount"] = json!(1000.0);
        assert_eq!(
            ValidInput::from_json(&v),
            Err(DomainError::validation(F_INITIAL))
        );
    }

    #[test]
    fn rejects_bad_months_types() {
        for m in [json!("12"), json!(1.5), json!(-1), json!(null), json!(1.0)] {
            let mut v = base();
            v["months"] = m.clone();
            assert_eq!(
                ValidInput::from_json(&v),
                Err(DomainError::validation(F_MONTHS)),
                "{m}"
            );
        }
    }

    #[test]
    fn rejects_non_object() {
        assert_eq!(
            ValidInput::from_json(&json!([1, 2])),
            Err(DomainError::validation("body"))
        );
    }
}
