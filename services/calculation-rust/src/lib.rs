//! MicroInvest Edu — stateless учебный расчётный сервис.
//!
//! Не хранит состояние, не имеет БД, не принимает идентификаторы пользователей,
//! email и токены. Единственная бизнес-операция — `POST /internal/v1/calculate`.
#![forbid(unsafe_code)]
#![cfg_attr(
    not(test),
    deny(clippy::unwrap_used, clippy::expect_used, clippy::panic)
)]

pub mod api;
pub mod error;
pub mod forecast;
pub mod model;
pub mod validation;

pub use api::router;
