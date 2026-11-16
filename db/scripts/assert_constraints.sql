-- Негативные проверки ограничений схемы (мастер-план §5, §12).
-- Каждая запрещённая операция обязана завершиться ошибкой; если она прошла — RAISE EXCEPTION.
-- Всё выполняется в транзакции и откатывается: скрипт безопасен для тестовой БД, данных не оставляет.
-- Требует применённых миграции и seed. Запуск: psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -f assert_constraints.sql

BEGIN;

INSERT INTO users (id, email, password_hash) VALUES
    ('a0000000-0000-4000-8000-0000000000a1', 'assert-u1@example.org', '$argon2id$v=19$m=65536,t=2,p=1$c2FsdA$aGFzaA'),
    ('a0000000-0000-4000-8000-0000000000a2', 'assert-u2@example.org', '$argon2id$v=19$m=65536,t=2,p=1$c2FsdA$aGFzaA');
INSERT INTO portfolios (id, user_id) VALUES
    ('b0000000-0000-4000-8000-0000000000b1', 'a0000000-0000-4000-8000-0000000000a1');
INSERT INTO virtual_transactions (portfolio_id, user_id, amount, operation_type, idempotency_key, request_hash) VALUES
    ('b0000000-0000-4000-8000-0000000000b1', 'a0000000-0000-4000-8000-0000000000a1', 1.00, 'CONTRIBUTION',
     'c0000000-0000-4000-8000-0000000000c1', repeat('a', 64));
INSERT INTO instruments (id, symbol, name, kind) VALUES
    ('e0000000-0000-4000-8000-0000000000e1', 'ASSERT-DEMO', 'Демо-инструмент для проверки', 'demo_fund');
INSERT INTO quiz_attempts (id, user_id, module_id, score, total, passed, idempotency_key, request_hash) VALUES
    ('d0000000-0000-4000-8000-0000000000d1', 'a0000000-0000-4000-8000-0000000000a1',
     '10000000-0000-4000-8000-000000000001', 0, 3, false, gen_random_uuid(), repeat('a', 64));

CREATE TEMP TABLE _constraint_cases (name text PRIMARY KEY, stmt text NOT NULL) ON COMMIT DROP;
INSERT INTO _constraint_cases VALUES
('email not canonical',              $q$INSERT INTO users (email, password_hash) VALUES ('U@Example.org', '$argon2id$x')$q$),
('duplicate email',                  $q$INSERT INTO users (email, password_hash) VALUES ('assert-u1@example.org', '$argon2id$x')$q$),
('plaintext password hash',          $q$INSERT INTO users (email, password_hash) VALUES ('p@example.org', 'secret123')$q$),
('goal period 0',                    $q$INSERT INTO goals (user_id, title, target_amount, contribution_amount, period_months) VALUES ('a0000000-0000-4000-8000-0000000000a1', 't', 100, 10, 0)$q$),
('goal period 601',                  $q$INSERT INTO goals (user_id, title, target_amount, contribution_amount, period_months) VALUES ('a0000000-0000-4000-8000-0000000000a1', 't', 100, 10, 601)$q$),
('goal blank title',                 $q$INSERT INTO goals (user_id, title, target_amount, contribution_amount, period_months) VALUES ('a0000000-0000-4000-8000-0000000000a1', '  ', 100, 10, 1)$q$),
('goal target below 1.00',           $q$INSERT INTO goals (user_id, title, target_amount, contribution_amount, period_months) VALUES ('a0000000-0000-4000-8000-0000000000a1', 't', 0.99, 10, 1)$q$),
('goal contribution 0',              $q$INSERT INTO goals (user_id, title, target_amount, contribution_amount, period_months) VALUES ('a0000000-0000-4000-8000-0000000000a1', 't', 100, 0, 1)$q$),
('portfolio not RUB',                $q$INSERT INTO portfolios (user_id, base_currency) VALUES ('a0000000-0000-4000-8000-0000000000a1', 'USD')$q$),
('tx amount 0',                      $q$INSERT INTO virtual_transactions (portfolio_id, user_id, amount, operation_type, idempotency_key, request_hash) VALUES ('b0000000-0000-4000-8000-0000000000b1', 'a0000000-0000-4000-8000-0000000000a1', 0, 'CONTRIBUTION', gen_random_uuid(), repeat('a', 64))$q$),
('tx amount above 1000000.00',       $q$INSERT INTO virtual_transactions (portfolio_id, user_id, amount, operation_type, idempotency_key, request_hash) VALUES ('b0000000-0000-4000-8000-0000000000b1', 'a0000000-0000-4000-8000-0000000000a1', 1000000.01, 'CONTRIBUTION', gen_random_uuid(), repeat('a', 64))$q$),
('tx operation WITHDRAWAL',          $q$INSERT INTO virtual_transactions (portfolio_id, user_id, amount, operation_type, idempotency_key, request_hash) VALUES ('b0000000-0000-4000-8000-0000000000b1', 'a0000000-0000-4000-8000-0000000000a1', 1, 'WITHDRAWAL', gen_random_uuid(), repeat('a', 64))$q$),
('tx into foreign portfolio',        $q$INSERT INTO virtual_transactions (portfolio_id, user_id, amount, operation_type, idempotency_key, request_hash) VALUES ('b0000000-0000-4000-8000-0000000000b1', 'a0000000-0000-4000-8000-0000000000a2', 1, 'CONTRIBUTION', gen_random_uuid(), repeat('a', 64))$q$),
('tx duplicate idempotency key',     $q$INSERT INTO virtual_transactions (portfolio_id, user_id, amount, operation_type, idempotency_key, request_hash) VALUES ('b0000000-0000-4000-8000-0000000000b1', 'a0000000-0000-4000-8000-0000000000a1', 2, 'CONTRIBUTION', 'c0000000-0000-4000-8000-0000000000c1', repeat('b', 64))$q$),
('tx request hash not hex',          $q$INSERT INTO virtual_transactions (portfolio_id, user_id, amount, operation_type, idempotency_key, request_hash) VALUES ('b0000000-0000-4000-8000-0000000000b1', 'a0000000-0000-4000-8000-0000000000a1', 1, 'CONTRIBUTION', gen_random_uuid(), repeat('Z', 64))$q$),
('second correct option',            $q$UPDATE quiz_options SET is_correct = true WHERE id = '30000000-0000-4000-8000-000000000111'$q$),
('answer option of another question',$q$INSERT INTO quiz_attempt_answers VALUES ('d0000000-0000-4000-8000-0000000000d1', '20000000-0000-4000-8000-000000000011', '30000000-0000-4000-8000-000000000121')$q$),
('attempt score above total',        $q$INSERT INTO quiz_attempts (user_id, module_id, score, total, passed, idempotency_key, request_hash) VALUES ('a0000000-0000-4000-8000-0000000000a1', '10000000-0000-4000-8000-000000000001', 4, 3, true, gen_random_uuid(), repeat('a', 64))$q$),
('duplicate user achievement',       $q$INSERT INTO user_achievements (user_id, achievement_code) VALUES ('a0000000-0000-4000-8000-0000000000a1', 'FIRST_LESSON_PASSED'), ('a0000000-0000-4000-8000-0000000000a1', 'FIRST_LESSON_PASSED')$q$),
('unknown achievement code',         $q$INSERT INTO user_achievements (user_id, achievement_code) VALUES ('a0000000-0000-4000-8000-0000000000a1', 'XP_FOR_DEPOSITS')$q$),
('non-demo instrument',              $q$INSERT INTO instruments (symbol, name, kind, is_demo) VALUES ('REAL', 'real', 'stock', false)$q$),
('negative position units',          $q$INSERT INTO positions (portfolio_id, instrument_id, units) VALUES ('b0000000-0000-4000-8000-0000000000b1', 'e0000000-0000-4000-8000-0000000000e1', -1)$q$),
-- E1: разделы, карточки, длительность урока
('unit blank title',                 $q$INSERT INTO learning_units (id, slug, title, display_order) VALUES (gen_random_uuid(), 'assert-unit', '  ', 900)$q$),
('unit display order 0',             $q$INSERT INTO learning_units (id, slug, title, display_order) VALUES (gen_random_uuid(), 'assert-unit', 't', 0)$q$),
('module with unknown unit',         $q$UPDATE learning_modules SET unit_id = gen_random_uuid() WHERE id = '10000000-0000-4000-8000-000000000001'$q$),
('module estimated minutes 0',       $q$UPDATE learning_modules SET estimated_minutes = 0 WHERE id = '10000000-0000-4000-8000-000000000001'$q$),
('card unknown kind',                $q$INSERT INTO lesson_cards (id, module_id, display_order, kind, title, body) VALUES (gen_random_uuid(), '10000000-0000-4000-8000-000000000001', 900, 'video', 't', 'b')$q$),
('card blank body',                  $q$INSERT INTO lesson_cards (id, module_id, display_order, kind, title, body) VALUES (gen_random_uuid(), '10000000-0000-4000-8000-000000000001', 901, 'text', 't', ' ')$q$),
('card duplicate order',             $q$INSERT INTO lesson_cards (id, module_id, display_order, kind, title, body) VALUES (gen_random_uuid(), '10000000-0000-4000-8000-000000000001', 902, 'text', 't', 'b'), (gen_random_uuid(), '10000000-0000-4000-8000-000000000001', 902, 'tip', 't', 'b')$q$),
-- E5: курсы
('course blank title',               $q$INSERT INTO learning_courses (id, slug, title, display_order) VALUES (gen_random_uuid(), 'assert-course', ' ', 900)$q$),
('course display order 0',           $q$INSERT INTO learning_courses (id, slug, title, display_order) VALUES (gen_random_uuid(), 'assert-course', 't', 0)$q$),
('course unknown achievement',       $q$INSERT INTO learning_courses (id, slug, title, display_order, completion_achievement_code) VALUES (gen_random_uuid(), 'assert-course', 't', 900, 'XP_FOR_DEPOSITS')$q$),
('course duplicate slug',            $q$INSERT INTO learning_courses (id, slug, title, display_order) SELECT gen_random_uuid(), slug, 't', 900 FROM learning_courses LIMIT 1$q$),
('unit with unknown course',         $q$UPDATE learning_units SET course_id = gen_random_uuid() WHERE id = '40000000-0000-4000-8000-000000000001'$q$);

DO $$
DECLARE
    c record;
    accepted text[] := '{}';
BEGIN
    FOR c IN SELECT name, stmt FROM _constraint_cases ORDER BY name LOOP
        BEGIN
            EXECUTE c.stmt;
            accepted := accepted || c.name;   -- дошли сюда => операция не была отклонена
        EXCEPTION WHEN integrity_constraint_violation THEN
            NULL;                              -- ожидаемо: CHECK / UNIQUE / FK / NOT NULL
        END;
    END LOOP;
    IF array_length(accepted, 1) > 0 THEN
        RAISE EXCEPTION 'assert_constraints: accepted forbidden operations: %', array_to_string(accepted, '; ');
    END IF;
    RAISE NOTICE 'assert_constraints: % cases rejected as expected', (SELECT count(*) FROM _constraint_cases);
END $$;

ROLLBACK;

SELECT 'assert_constraints: OK' AS result;
