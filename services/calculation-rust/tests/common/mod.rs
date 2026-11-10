#![allow(dead_code)]

use std::path::PathBuf;

use serde_json::Value;

/// Путь к общему golden-fixture (contracts/fixtures/projection_golden.json).
pub fn fixture_path() -> PathBuf {
    PathBuf::from(env!("CARGO_MANIFEST_DIR"))
        .join("..")
        .join("..")
        .join("contracts")
        .join("fixtures")
        .join("projection_golden.json")
}

pub fn load_fixture() -> Value {
    let raw = std::fs::read_to_string(fixture_path()).expect("golden fixture must be readable");
    serde_json::from_str(&raw).expect("golden fixture must be valid JSON")
}

pub fn cases<'a>(fixture: &'a Value, section: &str) -> &'a Vec<Value> {
    fixture[section]
        .as_array()
        .expect("fixture section must be an array")
}
