//! HTTP-тесты роутера (кейс 7 §7.3, лимиты, формат ошибок) через tower::ServiceExt::oneshot.

mod common;

use axum::body::Body;
use axum::http::{header, Request, StatusCode};
use http_body_util::BodyExt;
use serde_json::{json, Value};
use tower::ServiceExt;

const URL: &str = "/internal/v1/calculate";

async fn send(req: Request<Body>) -> (StatusCode, Option<String>, Value) {
    let resp = calculation_rust::router()
        .oneshot(req)
        .await
        .expect("infallible");
    let status = resp.status();
    let rid = resp
        .headers()
        .get("x-request-id")
        .and_then(|v| v.to_str().ok())
        .map(str::to_owned);
    let bytes = resp.into_body().collect().await.expect("body").to_bytes();
    let body = serde_json::from_slice(&bytes).unwrap_or(Value::Null);
    (status, rid, body)
}

fn post_json(body: impl Into<Body>) -> Request<Body> {
    Request::post(URL)
        .header(header::CONTENT_TYPE, "application/json")
        .body(body.into())
        .expect("request")
}

fn assert_error(body: &Value, code: &str) {
    assert_eq!(body["error"]["code"], code, "{body}");
    assert!(body["error"]["message"].is_string(), "{body}");
    assert!(body["error"]["request_id"].is_string(), "{body}");
}

#[tokio::test]
async fn healthz_ok() {
    let (status, rid, body) =
        send(Request::get("/healthz").body(Body::empty()).expect("req")).await;
    assert_eq!(status, StatusCode::OK);
    assert_eq!(body, json!({"status": "ok"}));
    assert!(rid.is_some());
}

#[tokio::test]
async fn calculate_golden_case_3_over_http() {
    let req = post_json(
        r#"{"initial_amount":"100.00","periodic_contribution":"100.00","months":1,"annual_rate_percent":"12.0000"}"#,
    );
    let (status, _, body) = send(req).await;
    assert_eq!(status, StatusCode::OK);
    assert_eq!(body["estimated_final_value"], "201.00");
    assert_eq!(body["total_contributed"], "200.00");
    assert_eq!(body["points"].as_array().map(Vec::len), Some(2));
    assert_eq!(
        body["points"][1],
        json!({"month":1,"total_contributed":"200.00","estimated_value":"201.00"})
    );
    assert!(
        body.get("disclaimer").is_none(),
        "disclaimer is added by Go"
    );
}

#[tokio::test]
async fn all_invalid_fixture_cases_return_422_with_field() {
    let fixture = common::load_fixture();
    for case in common::cases(&fixture, "invalid") {
        let name = case["name"].as_str().unwrap_or("?");
        let (status, _, body) = send(post_json(case["input"].to_string())).await;
        assert_eq!(status, StatusCode::UNPROCESSABLE_ENTITY, "{name}");
        assert_error(&body, "VALIDATION_ERROR");
        assert_eq!(body["error"]["details"]["field"], case["field"], "{name}");
    }
}

#[tokio::test]
async fn out_of_range_returns_422_out_of_range() {
    let fixture = common::load_fixture();
    for case in common::cases(&fixture, "out_of_range") {
        let (status, _, body) = send(post_json(case["input"].to_string())).await;
        assert_eq!(status, StatusCode::UNPROCESSABLE_ENTITY);
        assert_error(&body, "OUT_OF_RANGE");
    }
}

#[tokio::test]
async fn malformed_json_is_400() {
    for raw in [r#"{"initial_amount":"1.00""#, "not json", "", "{}}"] {
        let (status, _, body) = send(post_json(raw.to_owned())).await;
        assert_eq!(status, StatusCode::BAD_REQUEST, "{raw:?}");
        assert_error(&body, "VALIDATION_ERROR");
    }
}

#[tokio::test]
async fn non_object_json_is_422() {
    let (status, _, body) = send(post_json("[1,2,3]")).await;
    assert_eq!(status, StatusCode::UNPROCESSABLE_ENTITY);
    assert_eq!(body["error"]["details"]["field"], "body");
}

#[tokio::test]
async fn body_over_16_kib_is_413() {
    let big = format!(r#"{{"initial_amount":"{}"}}"#, "1".repeat(17 * 1024));
    let (status, _, body) = send(post_json(big)).await;
    assert_eq!(status, StatusCode::PAYLOAD_TOO_LARGE);
    assert_error(&body, "PAYLOAD_TOO_LARGE");
}

#[tokio::test]
async fn wrong_content_type_is_422() {
    let req = Request::post(URL)
        .header(header::CONTENT_TYPE, "text/plain")
        .body(Body::from(r#"{"initial_amount":"1.00","periodic_contribution":"0","months":1,"annual_rate_percent":"0"}"#))
        .expect("req");
    let (status, _, body) = send(req).await;
    assert_eq!(status, StatusCode::UNPROCESSABLE_ENTITY);
    assert_eq!(body["error"]["details"]["field"], "Content-Type");
}

#[tokio::test]
async fn request_id_is_propagated_when_valid_and_replaced_when_invalid() {
    let rid = "11111111-2222-4333-8444-555555555555";
    let req = Request::post(URL)
        .header(header::CONTENT_TYPE, "application/json")
        .header("x-request-id", rid)
        .body(Body::from("{"))
        .expect("req");
    let (_, header_rid, body) = send(req).await;
    assert_eq!(header_rid.as_deref(), Some(rid));
    assert_eq!(body["error"]["request_id"], rid);

    let req = Request::post(URL)
        .header(header::CONTENT_TYPE, "application/json")
        .header("x-request-id", "not-a-uuid; drop table")
        .body(Body::from("{"))
        .expect("req");
    let (_, header_rid, _) = send(req).await;
    let generated = header_rid.unwrap_or_default();
    assert_ne!(generated, "not-a-uuid; drop table");
    assert_eq!(generated.len(), 36);
}

#[tokio::test]
async fn unknown_route_is_404_json() {
    let (status, _, body) = send(
        Request::get("/internal/v1/users")
            .body(Body::empty())
            .expect("req"),
    )
    .await;
    assert_eq!(status, StatusCode::NOT_FOUND);
    assert_error(&body, "NOT_FOUND");
}

#[tokio::test]
async fn get_on_calculate_is_405() {
    let (status, _, _) = send(Request::get(URL).body(Body::empty()).expect("req")).await;
    assert_eq!(status, StatusCode::METHOD_NOT_ALLOWED);
}
