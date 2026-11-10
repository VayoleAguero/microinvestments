//! HTTP-слой: маршруты, лимит тела, заголовки, маппинг ошибок.

use std::time::{Duration, Instant};

use axum::body::Bytes;
use axum::extract::rejection::BytesRejection;
use axum::extract::{DefaultBodyLimit, Request};
use axum::http::header::CONTENT_TYPE;
use axum::http::{HeaderMap, HeaderValue, StatusCode};
use axum::middleware::{self, Next};
use axum::response::{IntoResponse, Response};
use axum::routing::{get, post};
use axum::{Json, Router};
use serde_json::{json, Value};
use tower_http::timeout::TimeoutLayer;
use uuid::Uuid;

use crate::error::ApiError;
use crate::forecast::calculate;
use crate::model::ValidInput;

/// Максимальный размер тела запроса (мастер-план §7.1).
pub const MAX_BODY_BYTES: usize = 16 * 1024;
/// Внутренний таймаут обработки (меньше бюджета Go -> Rust в 2 s).
pub const HANDLER_TIMEOUT: Duration = Duration::from_secs(1);
const REQUEST_ID_HEADER: &str = "x-request-id";

/// Идентификатор запроса, проброшенный через extensions.
#[derive(Clone, Debug)]
pub struct RequestId(pub String);

/// Собирает роутер сервиса.
pub fn router() -> Router {
    Router::new()
        .route("/healthz", get(healthz))
        .route("/internal/v1/calculate", post(calculate_handler))
        .fallback(not_found)
        .layer(DefaultBodyLimit::max(MAX_BODY_BYTES))
        .layer(TimeoutLayer::with_status_code(
            StatusCode::SERVICE_UNAVAILABLE,
            HANDLER_TIMEOUT,
        ))
        .layer(middleware::from_fn(request_context))
}

async fn healthz() -> Json<Value> {
    Json(json!({"status": "ok"}))
}

async fn not_found() -> Response {
    (StatusCode::NOT_FOUND, Json(json!({"error": {"code": "NOT_FOUND", "message": "Не найдено", "request_id": Uuid::new_v4().to_string()}}))).into_response()
}

async fn calculate_handler(
    headers: HeaderMap,
    axum::Extension(RequestId(request_id)): axum::Extension<RequestId>,
    body: Result<Bytes, BytesRejection>,
) -> Response {
    let body = match body {
        Ok(b) => b,
        Err(rejection) if rejection.status() == StatusCode::PAYLOAD_TOO_LARGE => {
            return ApiError::payload_too_large(&request_id).into_response();
        }
        Err(_) => return ApiError::malformed_json(&request_id).into_response(),
    };

    if !is_json_content_type(&headers) {
        return ApiError::unsupported_media_type(&request_id).into_response();
    }

    let value: Value = match serde_json::from_slice(&body) {
        Ok(v) => v,
        Err(_) => return ApiError::malformed_json(&request_id).into_response(),
    };

    let result = ValidInput::from_json(&value).and_then(|input| calculate(&input));
    match result {
        Ok(forecast) => (StatusCode::OK, Json(forecast)).into_response(),
        Err(err) => ApiError::from_domain(err, &request_id).into_response(),
    }
}

fn is_json_content_type(headers: &HeaderMap) -> bool {
    headers
        .get(CONTENT_TYPE)
        .and_then(|v| v.to_str().ok())
        .and_then(|v| v.split(';').next())
        .map(|mime| mime.trim().eq_ignore_ascii_case("application/json"))
        .unwrap_or(false)
}

/// Принимает валидный UUID из `X-Request-ID` или генерирует новый; пишет структурный лог
/// без тела запроса и без каких-либо пользовательских данных.
async fn request_context(mut req: Request, next: Next) -> Response {
    let request_id = req
        .headers()
        .get(REQUEST_ID_HEADER)
        .and_then(|v| v.to_str().ok())
        .and_then(|v| Uuid::parse_str(v).ok())
        .unwrap_or_else(Uuid::new_v4)
        .to_string();
    req.extensions_mut().insert(RequestId(request_id.clone()));

    let method = req.method().clone();
    let path = req.uri().path().to_owned();
    let started = Instant::now();
    let mut response = next.run(req).await;
    let status = response.status().as_u16();

    if let Ok(value) = HeaderValue::from_str(&request_id) {
        response.headers_mut().insert(REQUEST_ID_HEADER, value);
    }
    tracing::info!(
        request_id = %request_id,
        method = %method,
        path = %path,
        status,
        duration_ms = started.elapsed().as_secs_f64() * 1000.0,
        "request"
    );
    response
}
