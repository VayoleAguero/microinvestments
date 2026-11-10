-- ВНИМАНИЕ: только для одноразовых dev/test стендов. Удаляет ВСЕ данные.
DROP TABLE IF EXISTS user_achievements;
DROP TABLE IF EXISTS achievement_definitions;
DROP TABLE IF EXISTS quiz_attempt_answers;
DROP TABLE IF EXISTS quiz_attempts;
DROP TABLE IF EXISTS quiz_options;
DROP TABLE IF EXISTS quiz_questions;
DROP TABLE IF EXISTS learning_modules;
DROP TABLE IF EXISTS virtual_transactions;
DROP TABLE IF EXISTS positions;
DROP TABLE IF EXISTS instruments;
DROP TABLE IF EXISTS portfolios;
DROP TABLE IF EXISTS goals;
DROP TABLE IF EXISTS users;
DROP EXTENSION IF EXISTS pgcrypto;
