//! Детерминированный учебный прогноз (мастер-план §7.2).
//!
//! Модель: `V0 = P0`; для m = 1..n: `Vm = max(0, V(m-1) * (1 + r/1200) + C)`, `Sm = P0 + m*C`.
//! Взнос зачисляется в конце месяца. Внутри рекурсии значения НЕ округляются
//! (используется полная точность `rust_decimal`, ~28 значащих цифр); до копеек
//! округляются только значения, попадающие в ответ, методом midpoint away from zero.

use rust_decimal::{Decimal, RoundingStrategy};

use crate::error::DomainError;
use crate::model::{ForecastDto, PointDto, ValidInput};

/// Максимальная денежная сумма, представимая в контракте (12 цифр целой части).
pub const MAX_MONEY_OUT: Decimal = Decimal::from_parts(276_447_231, 23_283, 0, false, 2); // 999_999_999_999.99

/// Округляет до копеек и форматирует ровно с двумя знаками.
pub fn money_out(value: Decimal) -> Result<String, DomainError> {
    let mut rounded = value.round_dp_with_strategy(2, RoundingStrategy::MidpointAwayFromZero);
    if rounded.is_sign_negative() || rounded > MAX_MONEY_OUT {
        return Err(DomainError::OutOfRange);
    }
    rounded.rescale(2);
    Ok(rounded.to_string())
}

/// Форматирует ставку ровно с четырьмя знаками.
pub fn percent_out(value: Decimal) -> String {
    let mut v = if value.is_zero() {
        Decimal::ZERO
    } else {
        value
    };
    v.rescale(4);
    v.to_string()
}

/// Чистая функция расчёта прогноза.
pub fn calculate(input: &ValidInput) -> Result<ForecastDto, DomainError> {
    let monthly_rate = input
        .rate_percent
        .checked_div(Decimal::from(1200u32))
        .ok_or(DomainError::OutOfRange)?;
    let growth = Decimal::ONE
        .checked_add(monthly_rate)
        .ok_or(DomainError::OutOfRange)?;

    let mut value = input.initial;
    let mut points = Vec::with_capacity(input.months as usize + 1);
    points.push(point(0, input.initial, value)?);

    for m in 1..=input.months {
        value = value
            .checked_mul(growth)
            .and_then(|v| v.checked_add(input.contribution))
            .ok_or(DomainError::OutOfRange)?;
        if value.is_sign_negative() {
            value = Decimal::ZERO; // учебная стоимость не может быть отрицательной
        }
        let contributed = input
            .contribution
            .checked_mul(Decimal::from(m))
            .and_then(|c| c.checked_add(input.initial))
            .ok_or(DomainError::OutOfRange)?;
        points.push(point(m, contributed, value)?);
    }

    let last = points.last().cloned().ok_or(DomainError::OutOfRange)?;
    Ok(ForecastDto {
        initial_amount: money_out(input.initial)?,
        periodic_contribution: money_out(input.contribution)?,
        months: input.months,
        annual_rate_percent: percent_out(input.rate_percent),
        total_contributed: last.total_contributed,
        estimated_final_value: last.estimated_value,
        points,
    })
}

fn point(month: u32, contributed: Decimal, value: Decimal) -> Result<PointDto, DomainError> {
    Ok(PointDto {
        month,
        total_contributed: money_out(contributed)?,
        estimated_value: money_out(value)?,
    })
}

#[cfg(test)]
mod tests {
    use super::*;
    use std::str::FromStr;

    fn d(s: &str) -> Decimal {
        Decimal::from_str(s).unwrap_or_default()
    }

    fn input(p0: &str, c: &str, n: u32, r: &str) -> ValidInput {
        ValidInput {
            initial: d(p0),
            contribution: d(c),
            months: n,
            rate_percent: d(r),
        }
    }

    #[test]
    fn max_money_constant_is_correct() {
        assert_eq!(MAX_MONEY_OUT.to_string(), "999999999999.99");
    }

    #[test]
    fn rounding_is_midpoint_away_from_zero() {
        assert_eq!(money_out(d("0.505")), Ok("0.51".into()));
        assert_eq!(money_out(d("0.504999")), Ok("0.50".into()));
        assert_eq!(money_out(d("2.675")), Ok("2.68".into()));
        assert_eq!(money_out(d("7")), Ok("7.00".into()));
    }

    #[test]
    fn negative_rate_one_month() {
        let f = calculate(&input("1000.00", "0.00", 1, "-12")).map(|f| f.estimated_final_value);
        assert_eq!(f, Ok("990.00".into()));
    }

    #[test]
    fn value_never_negative_even_at_minimum_rate() {
        let f = calculate(&input("1000000000.00", "0.00", 600, "-50"));
        assert!(f.is_ok());
        if let Ok(f) = f {
            assert!(f.points.iter().all(|p| !p.estimated_value.starts_with('-')));
        }
    }

    #[test]
    fn zero_rate_invariant_is_exact() {
        let f = calculate(&input("123.45", "67.89", 600, "0"));
        assert!(f.is_ok());
        if let Ok(f) = f {
            assert_eq!(f.total_contributed, f.estimated_final_value);
            assert_eq!(f.total_contributed, "40857.45");
        }
    }

    #[test]
    fn negative_zero_rate_is_normalized() {
        assert_eq!(percent_out(d("-0")), "0.0000");
        assert_eq!(percent_out(d("6")), "6.0000");
        assert_eq!(percent_out(d("-12.5")), "-12.5000");
    }

    #[test]
    fn overflow_of_money_format_is_out_of_range() {
        let f = calculate(&input("1000000000.00", "1000000.00", 600, "50"));
        assert_eq!(f, Err(DomainError::OutOfRange));
    }
}
