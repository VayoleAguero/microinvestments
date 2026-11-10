//! Строгий разбор десятичных строк и проверка диапазонов (мастер-план §4.2).
//!
//! Регулярные выражения контракта реализованы вручную, без зависимостей:
//! - деньги: `^(0|[1-9][0-9]{0,11})(\.[0-9]{1,2})?$`
//! - ставка: `^-?(0|[1-9][0-9]?)(\.[0-9]{1,4})?$`

use rust_decimal::Decimal;
use std::str::FromStr;

use crate::error::DomainError;

/// Верхняя граница стартового капитала, RUB.
pub const MAX_INITIAL: Decimal = Decimal::from_parts(1_000_000_000, 0, 0, false, 0);
/// Верхняя граница периодического взноса, RUB.
pub const MAX_CONTRIBUTION: Decimal = Decimal::from_parts(1_000_000, 0, 0, false, 0);
/// Максимальный срок, месяцев.
pub const MAX_MONTHS: u32 = 600;
/// Модуль границы условной годовой ставки, %.
pub const MAX_RATE_ABS: Decimal = Decimal::from_parts(50, 0, 0, false, 0);

/// Проверяет формат «целая часть без ведущих нулей, до `max_int` цифр; дробь 1..=`max_frac` цифр».
fn is_decimal_literal(s: &str, max_int: usize, max_frac: usize) -> bool {
    let (int_part, frac_part) = match s.split_once('.') {
        Some((i, f)) => (i, Some(f)),
        None => (s, None),
    };
    if int_part.is_empty()
        || int_part.len() > max_int
        || !int_part.bytes().all(|b| b.is_ascii_digit())
    {
        return false;
    }
    if int_part.len() > 1 && int_part.starts_with('0') {
        return false;
    }
    match frac_part {
        None => true,
        Some(f) => !f.is_empty() && f.len() <= max_frac && f.bytes().all(|b| b.is_ascii_digit()),
    }
}

fn parse_exact(s: &str, field: &str) -> Result<Decimal, DomainError> {
    Decimal::from_str_exact(s)
        .or_else(|_| Decimal::from_str(s))
        .map_err(|_| DomainError::validation(field))
}

/// Разбирает неотрицательную денежную сумму и проверяет `0 <= value <= max`.
pub fn parse_money(s: &str, field: &str, max: Decimal) -> Result<Decimal, DomainError> {
    if !is_decimal_literal(s, 12, 2) {
        return Err(DomainError::validation(field));
    }
    let value = parse_exact(s, field)?;
    if value > max {
        return Err(DomainError::validation(field));
    }
    Ok(value)
}

/// Разбирает условную годовую ставку в процентах, диапазон -50..=50, до 4 знаков.
pub fn parse_rate(s: &str, field: &str) -> Result<Decimal, DomainError> {
    let unsigned = s.strip_prefix('-').unwrap_or(s);
    if !is_decimal_literal(unsigned, 2, 4) {
        return Err(DomainError::validation(field));
    }
    let mut value = parse_exact(s, field)?;
    if value.abs() > MAX_RATE_ABS {
        return Err(DomainError::validation(field));
    }
    if value.is_zero() {
        value = Decimal::ZERO; // нормализуем "-0" в "0"
    }
    Ok(value)
}

/// Проверяет срок в месяцах: 1..=600.
pub fn check_months(months: u64, field: &str) -> Result<u32, DomainError> {
    match u32::try_from(months) {
        Ok(m) if (1..=MAX_MONTHS).contains(&m) => Ok(m),
        _ => Err(DomainError::validation(field)),
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn money_accepts_contract_literals() {
        for s in [
            "0",
            "0.0",
            "0.00",
            "15",
            "15.5",
            "15.50",
            "999999999999.99",
            "1000000000",
        ] {
            assert!(is_decimal_literal(s, 12, 2), "{s} must be a valid literal");
        }
    }

    #[test]
    fn money_rejects_non_contract_literals() {
        for s in [
            "",
            " ",
            " 1.00",
            "1.00 ",
            "01",
            "00.5",
            "1.",
            ".5",
            "1.234",
            "-1",
            "+1",
            "1e3",
            "NaN",
            "inf",
            "1,00",
            "1 000",
            "1000000000000",
            "١٢",
        ] {
            assert!(!is_decimal_literal(s, 12, 2), "{s:?} must be rejected");
        }
    }

    #[test]
    fn money_range() {
        assert_eq!(
            parse_money("1000000000.00", "f", MAX_INITIAL).map(|d| d.to_string()),
            Ok("1000000000.00".into())
        );
        assert!(parse_money("1000000000.01", "f", MAX_INITIAL).is_err());
        assert!(parse_money("1000000.01", "f", MAX_CONTRIBUTION).is_err());
        assert_eq!(
            parse_money("abc", "initial_amount", MAX_INITIAL),
            Err(DomainError::validation("initial_amount"))
        );
    }

    #[test]
    fn rate_parsing() {
        assert_eq!(parse_rate("6", "r").map(|d| d.to_string()), Ok("6".into()));
        assert_eq!(
            parse_rate("-12.0000", "r").map(|d| d.to_string()),
            Ok("-12.0000".into())
        );
        assert_eq!(
            parse_rate("50.0000", "r").map(|d| d.to_string()),
            Ok("50.0000".into())
        );
        assert_eq!(
            parse_rate("-0", "r").map(|d| d.is_sign_negative()),
            Ok(false)
        );
        for s in [
            "50.0001", "-50.0001", "100", "7.12345", "--1", "-", "06", "abc", " 1",
        ] {
            assert!(parse_rate(s, "r").is_err(), "{s:?} must be rejected");
        }
    }

    #[test]
    fn months_range() {
        assert_eq!(check_months(1, "m"), Ok(1));
        assert_eq!(check_months(600, "m"), Ok(600));
        assert!(check_months(0, "m").is_err());
        assert!(check_months(601, "m").is_err());
        assert!(check_months(u64::MAX, "m").is_err());
    }
}
