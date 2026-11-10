//! Golden-тесты §7.3 по общему fixture (кейсы 1–7). Те же кейсы использует Go (P5).

mod common;

use calculation_rust::error::DomainError;
use calculation_rust::forecast::calculate;
use calculation_rust::model::ValidInput;
use serde_json::Value;

#[test]
fn valid_cases_match_golden_values() {
    let fixture = common::load_fixture();
    let cases = common::cases(&fixture, "valid");
    assert!(cases.len() >= 11, "expected at least 11 valid golden cases");

    for case in cases {
        let name = case["name"].as_str().unwrap_or("?");
        let input = ValidInput::from_json(&case["input"])
            .unwrap_or_else(|e| panic!("{name}: input rejected: {e:?}"));
        let f = calculate(&input).unwrap_or_else(|e| panic!("{name}: calculation failed: {e:?}"));
        let expect = &case["expect"];

        for (field, actual) in [
            ("initial_amount", &f.initial_amount),
            ("periodic_contribution", &f.periodic_contribution),
            ("annual_rate_percent", &f.annual_rate_percent),
            ("total_contributed", &f.total_contributed),
        ] {
            assert_eq!(
                expect[field].as_str(),
                Some(actual.as_str()),
                "{name}: {field}"
            );
        }
        if let Some(v) = expect.get("estimated_final_value").and_then(Value::as_str) {
            assert_eq!(v, f.estimated_final_value, "{name}: estimated_final_value");
        }
        assert_eq!(
            expect["months"].as_u64(),
            Some(u64::from(f.months)),
            "{name}: months"
        );

        let count = expect["points_count"].as_u64().unwrap_or(0) as usize;
        assert_eq!(f.points.len(), count, "{name}: points_count");
        assert_eq!(
            f.points.len(),
            f.months as usize + 1,
            "{name}: months+1 points"
        );
        for (i, p) in f.points.iter().enumerate() {
            assert_eq!(p.month as usize, i, "{name}: point order");
        }
        assert_eq!(
            f.points.last().map(|p| p.estimated_value.as_str()),
            Some(f.estimated_final_value.as_str())
        );

        if let Some(points) = expect.get("points").and_then(Value::as_array) {
            assert_eq!(
                points.len(),
                f.points.len(),
                "{name}: explicit points length"
            );
            for (exp, act) in points.iter().zip(&f.points) {
                assert_eq!(exp[0].as_u64(), Some(u64::from(act.month)), "{name}: month");
                assert_eq!(
                    exp[1].as_str(),
                    Some(act.total_contributed.as_str()),
                    "{name}: S{}",
                    act.month
                );
                assert_eq!(
                    exp[2].as_str(),
                    Some(act.estimated_value.as_str()),
                    "{name}: V{}",
                    act.month
                );
            }
        }
    }
}

#[test]
fn out_of_range_cases_are_rejected_without_panic() {
    let fixture = common::load_fixture();
    for case in common::cases(&fixture, "out_of_range") {
        let name = case["name"].as_str().unwrap_or("?");
        let input =
            ValidInput::from_json(&case["input"]).unwrap_or_else(|e| panic!("{name}: {e:?}"));
        assert_eq!(calculate(&input), Err(DomainError::OutOfRange), "{name}");
    }
}

#[test]
fn invalid_cases_report_expected_field() {
    let fixture = common::load_fixture();
    for case in common::cases(&fixture, "invalid") {
        let name = case["name"].as_str().unwrap_or("?");
        let field = case["field"].as_str().unwrap_or("?");
        assert_eq!(
            ValidInput::from_json(&case["input"]),
            Err(DomainError::validation(field)),
            "{name}"
        );
    }
}

/// Кейс 6 §7.3: худшие допустимые комбинации на максимальном сроке — только Ok или OutOfRange.
#[test]
fn boundary_matrix_never_panics() {
    for p0 in ["0.00", "0.01", "1000000000.00"] {
        for c in ["0.00", "0.01", "1000000.00"] {
            for r in ["-50.0000", "-0.0001", "0", "0.0001", "50.0000"] {
                for n in [1u32, 2, 599, 600] {
                    let input = serde_json::json!({
                        "initial_amount": p0, "periodic_contribution": c, "months": n, "annual_rate_percent": r
                    });
                    let v =
                        ValidInput::from_json(&input).unwrap_or_else(|e| panic!("{input}: {e:?}"));
                    match calculate(&v) {
                        Ok(f) => assert_eq!(f.points.len(), n as usize + 1),
                        Err(e) => assert_eq!(e, DomainError::OutOfRange, "{input}"),
                    }
                }
            }
        }
    }
}
