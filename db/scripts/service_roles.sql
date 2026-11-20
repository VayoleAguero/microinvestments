-- E9: роли PostgreSQL для микросервисов Go — принцип минимальных привилегий.
-- Каждый сервис подключается своей ролью и видит только свои таблицы. Владелец схемы
-- (POSTGRES_USER) остаётся только у db-migrate. Скрипт идемпотентен: повторный запуск
-- меняет пароли (ротация) и пересоздаёт права.
--
-- Запуск (db/scripts/migrate.sh, роль с CREATEROLE):
--   psql "$DATABASE_URL" -v ON_ERROR_STOP=1 \
--     -v pw_auth=… -v pw_portfolio=… -v pw_projection=… -v pw_learning=… -f service_roles.sql
--
-- Ограничения ролей (защита от зависших и «тяжёлых» запросов, исчерпания соединений):
--   CONNECTION LIMIT 25 (пул Go — 20 соединений), statement_timeout 5 s, lock_timeout 5 s,
--   idle_in_transaction_session_timeout 10 s.

\set ON_ERROR_STOP on

SELECT format('CREATE ROLE %I LOGIN', r)
FROM unnest(ARRAY['svc_auth', 'svc_portfolio', 'svc_projection', 'svc_learning']) AS r
WHERE NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = r) \gexec

ALTER ROLE svc_auth       LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS CONNECTION LIMIT 25 PASSWORD :'pw_auth';
ALTER ROLE svc_portfolio  LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS CONNECTION LIMIT 25 PASSWORD :'pw_portfolio';
ALTER ROLE svc_projection LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS CONNECTION LIMIT 25 PASSWORD :'pw_projection';
ALTER ROLE svc_learning   LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS CONNECTION LIMIT 25 PASSWORD :'pw_learning';

SELECT format('ALTER ROLE %I SET %s = %L', r, s, v)
FROM unnest(ARRAY['svc_auth', 'svc_portfolio', 'svc_projection', 'svc_learning']) AS r,
     (VALUES ('statement_timeout', '5s'), ('lock_timeout', '5s'),
             ('idle_in_transaction_session_timeout', '10s')) AS t(s, v) \gexec

-- Доступ к БД и схеме — только подключение и использование, без создания объектов.
REVOKE ALL ON SCHEMA public FROM PUBLIC;
REVOKE ALL ON ALL TABLES IN SCHEMA public FROM PUBLIC;
SELECT format('GRANT CONNECT ON DATABASE %I TO svc_auth, svc_portfolio, svc_projection, svc_learning',
              current_database()) \gexec
GRANT USAGE ON SCHEMA public TO svc_auth, svc_portfolio, svc_projection, svc_learning;

-- Повторный запуск начинает с чистого листа: у ролей нет прав, кроме перечисленных ниже.
REVOKE ALL ON ALL TABLES IN SCHEMA public FROM svc_auth, svc_portfolio, svc_projection, svc_learning;

-- auth-service: учётные записи; при регистрации в той же транзакции создаётся учебный портфель.
GRANT SELECT, INSERT ON users TO svc_auth;
GRANT INSERT ON portfolios TO svc_auth;

-- portfolio-service: цели, портфели, виртуальные взносы. UPDATE (updated_at) на portfolios нужен
-- только для блокировки SELECT … FOR SHARE (PostgreSQL требует право UPDATE хотя бы на один столбец).
GRANT SELECT, INSERT, UPDATE ON goals TO svc_portfolio;
GRANT SELECT ON portfolios TO svc_portfolio;
GRANT UPDATE (updated_at) ON portfolios TO svc_portfolio;
GRANT SELECT, INSERT ON virtual_transactions TO svc_portfolio;

-- projection-service: только проверка владения целью (goal_id).
GRANT SELECT ON goals TO svc_projection;

-- learning-service: контент — только чтение; попытки и достижения — чтение и вставка.
-- users: SELECT (id) и UPDATE (updated_at) — для SELECT 1 FROM users WHERE id = $1 FOR UPDATE
-- (сериализация попыток пользователя); email и password_hash этой роли недоступны.
GRANT SELECT ON learning_courses, learning_units, learning_modules, lesson_cards,
                quiz_questions, quiz_options, achievement_definitions TO svc_learning;
GRANT SELECT, INSERT ON quiz_attempts, quiz_attempt_answers, user_achievements TO svc_learning;
GRANT SELECT (id), UPDATE (updated_at) ON users TO svc_learning;
