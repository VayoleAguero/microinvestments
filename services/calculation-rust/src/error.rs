//! Ошибки предметной области и их отображение в единый JSON-формат (мастер-план §4.3).

use axum::http::StatusCode;
use axum::response::{IntoResponse, Response};
use axum::Json;
use serde::Serialize;
use thiserror::Error;

/// Ошибки валидации и вычисления. Не содержат пользовательских данных.
#[derive(Debug, Clone, PartialEq, Eq, Error)]
pub enum DomainError {
    /// Поле отсутствует, имеет неверный тип, формат или диапазон.
    #[error("invalid field `{field}`")]
    Validation { field: String },
    /// Результат не помещается в формат денежной суммы контракта.
    #[error("result is out of supported range")]
    OutOfRange,
}

impl DomainError {
    pub fn validation(field: impl Into<String>) -> Self {
        Self::Validation {
            field: field.into(),
        }
    }
}

/// Ошибка HTTP-уровня в формате `{"error":{code,message,details,request_id}}`.
#[derive(Debug, Clone)]
pub struct ApiError {
    pub status: StatusCode,
    pub code: &'static str,
    pub message: &'static str,
    pub field: Option<String>,
    pub request_id: String,
}

impl ApiError {
    pub fn from_domain(err: DomainError, request_id: &str) -> Self {
        match err {
            DomainError::Validation { field } => Self {
                status: StatusCode::UNPROCESSABLE_ENTITY,
                code: "VALIDATION_ERROR",
                message: "Проверьте введённые данные",
                field: Some(field),
                request_id: request_id.to_owned(),
            },
            DomainError::OutOfRange => Self {
                status: StatusCode::UNPROCESSABLE_ENTITY,
                code: "OUT_OF_RANGE",
                message: "Результат расчёта выходит за допустимый диапазон сумм",
                field: None,
                request_id: request_id.to_owned(),
            },
        }
    }

    pub fn malformed_json(request_id: &str) -> Self {
        Self {
            status: StatusCode::BAD_REQUEST,
            code: "VALIDATION_ERROR",
            message: "Некорректный JSON",
            field: None,
            request_id: request_id.to_owned(),
        }
    }

    pub fn unsupported_media_type(request_id: &str) -> Self {
        Self {
            status: StatusCode::UNPROCESSABLE_ENTITY,
            code: "VALIDATION_ERROR",
            message: "Ожидается Content-Type: application/json",
            field: Some("Content-Type".to_owned()),
            request_id: request_id.to_owned(),
        }
    }

    pub fn payload_too_large(request_id: &str) -> Self {
        Self {
            status: StatusCode::PAYLOAD_TOO_LARGE,
            code: "PAYLOAD_TOO_LARGE",
            message: "Слишком большой запрос",
            field: None,
            request_id: request_id.to_owned(),
        }
    }

    pub fn internal(request_id: &str) -> Self {
        Self {
            status: StatusCode::INTERNAL_SERVER_ERROR,
            code: "INTERNAL_ERROR",
            message: "Внутренняя ошибка",
            field: None,
            request_id: request_id.to_owned(),
        }
    }
}

#[derive(Serialize)]
struct ErrorBody<'a> {
    error: ErrorPayload<'a>,
}

#[derive(Serialize)]
struct ErrorPayload<'a> {
    code: &'a str,
    message: &'a str,
    #[serde(skip_serializing_if = "Option::is_none")]
    details: Option<Details<'a>>,
    request_id: &'a str,
}

#[derive(Serialize)]
struct Details<'a> {
    field: &'a str,
}

impl IntoResponse for ApiError {
    fn into_response(self) -> Response {
        let body = ErrorBody {
            error: ErrorPayload {
                code: self.code,
                message: self.message,
                details: self.field.as_deref().map(|field| Details { field }),
                request_id: &self.request_id,
            },
        };
        (self.status, Json(body)).into_response()
    }
}
