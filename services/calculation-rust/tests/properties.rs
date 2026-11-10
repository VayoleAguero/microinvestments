//! Property-based проверки §7.3 (кейсы 8–9).

use calculation_rust::forecast::calculate;
use calculation_rust::model::ValidInput;
use proptest::prelude::*;
use rust_decimal::Decimal;
use std::str::FromStr;

fn money(cents: u64) -> String {
    format!("{}.{:02}", cents / 100, cents % 100)
}

fn input(p0: &str, c: &str, n: u32, r: &str) -> ValidInput {
    ValidInput::from_json(&serde_json::json!({
        "initial_amount": p0, "periodic_contribution": c, "months": n, "annual_rate_percent": r
    }))
    .expect("generated input must be valid")
}

proptest! {
    #![proptest_config(ProptestConfig::with_cases(200))]

    /// При нулевой ставке увеличение n на 1 увеличивает сумму взносов ровно на C, а V == S.
    #[test]
    fn zero_rate_increment_equals_contribution(
        p0 in 0u64..=100_000_000_000u64,
        c in 0u64..=100_000_000u64,
        n in 1u32..600,
    ) {
        let (p0s, cs) = (money(p0), money(c));
        let a = calculate(&input(&p0s, &cs, n, "0")).expect("ok");
        let b = calculate(&input(&p0s, &cs, n + 1, "0")).expect("ok");
        let sa = Decimal::from_str(&a.total_contributed).expect("decimal");
        let sb = Decimal::from_str(&b.total_contributed).expect("decimal");
        prop_assert_eq!(sb - sa, Decimal::from_str(&cs).expect("decimal"));
        prop_assert_eq!(&b.total_contributed, &b.estimated_final_value);
    }

    /// Одинаковый вход даёт побайтно одинаковый JSON (порядок точек и числа).
    #[test]
    fn calculation_is_deterministic(
        p0 in 0u64..=100_000_000_000u64,
        c in 0u64..=100_000_000u64,
        n in 1u32..=600,
        r in -500_000i64..=500_000i64,
    ) {
        let rate = Decimal::new(r, 4).to_string();
        let v = input(&money(p0), &money(c), n, &rate);
        let a = calculate(&v).map(|f| serde_json::to_vec(&f).expect("json"));
        let b = calculate(&v).map(|f| serde_json::to_vec(&f).expect("json"));
        prop_assert_eq!(a, b);
    }

    /// Стоимость никогда не отрицательна, точек ровно months+1.
    #[test]
    fn values_are_non_negative(
        p0 in 0u64..=1_000_000_000u64,
        c in 0u64..=1_000_000u64,
        n in 1u32..=120,
        r in -500_000i64..=0i64,
    ) {
        let rate = Decimal::new(r, 4).to_string();
        let f = calculate(&input(&money(p0), &money(c), n, &rate)).expect("ok");
        prop_assert_eq!(f.points.len(), n as usize + 1);
        prop_assert!(f.points.iter().all(|p| !p.estimated_value.starts_with('-')));
    }
}
