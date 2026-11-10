-- MicroInvest Edu — начальная схема (мастер-план §5).
-- Все суммы виртуальные; реальных платёжных операций нет.

CREATE EXTENSION IF NOT EXISTS pgcrypto; -- gen_random_uuid()

-- 5.1 users -------------------------------------------------------------------
CREATE TABLE users (
    id            uuid         PRIMARY KEY DEFAULT gen_random_uuid(),
    email         varchar(254) NOT NULL,
    password_hash text         NOT NULL,
    created_at    timestamptz  NOT NULL DEFAULT now(),
    updated_at    timestamptz  NOT NULL DEFAULT now(),
    CONSTRAINT users_email_key UNIQUE (email),
    CONSTRAINT users_email_canonical CHECK (email = lower(btrim(email)) AND email <> ''),
    CONSTRAINT users_password_hash_argon2id CHECK (password_hash LIKE '$argon2id$%')
);

-- 5.2 goals -------------------------------------------------------------------
CREATE TABLE goals (
    id                  uuid          PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id             uuid          NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    title               varchar(100)  NOT NULL,
    target_amount       numeric(14,2) NOT NULL,
    contribution_amount numeric(14,2) NOT NULL,
    period_months       int           NOT NULL,
    created_at          timestamptz   NOT NULL DEFAULT now(),
    updated_at          timestamptz   NOT NULL DEFAULT now(),
    CONSTRAINT goals_title_not_blank CHECK (btrim(title) <> ''),
    CONSTRAINT goals_target_amount_range CHECK (target_amount >= 1.00 AND target_amount <= 1000000000.00),
    CONSTRAINT goals_contribution_amount_range CHECK (contribution_amount > 0 AND contribution_amount <= 1000000.00),
    CONSTRAINT goals_period_months_range CHECK (period_months BETWEEN 1 AND 600)
);
CREATE INDEX goals_user_id_idx ON goals (user_id);

-- 5.3 portfolios --------------------------------------------------------------
CREATE TABLE portfolios (
    id            uuid         PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id       uuid         NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    title         varchar(100) NOT NULL DEFAULT 'Учебный портфель',
    base_currency char(3)      NOT NULL DEFAULT 'RUB',
    created_at    timestamptz  NOT NULL DEFAULT now(),
    updated_at    timestamptz  NOT NULL DEFAULT now(),
    CONSTRAINT portfolios_base_currency_rub CHECK (base_currency = 'RUB'),
    CONSTRAINT portfolios_id_user_key UNIQUE (id, user_id) -- цель составного FK из virtual_transactions
);
CREATE INDEX portfolios_user_id_idx ON portfolios (user_id);

-- 5.4 instruments / positions (только учебный справочник) ----------------------
CREATE TABLE instruments (
    id      uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    symbol  varchar(32) NOT NULL,
    name    text        NOT NULL,
    kind    varchar(32) NOT NULL,
    is_demo boolean     NOT NULL DEFAULT true,
    CONSTRAINT instruments_symbol_key UNIQUE (symbol),
    CONSTRAINT instruments_demo_only CHECK (is_demo)
);

CREATE TABLE positions (
    id            uuid          PRIMARY KEY DEFAULT gen_random_uuid(),
    portfolio_id  uuid          NOT NULL REFERENCES portfolios (id) ON DELETE CASCADE,
    instrument_id uuid          NOT NULL REFERENCES instruments (id),
    units         numeric(20,6) NOT NULL,
    CONSTRAINT positions_units_non_negative CHECK (units >= 0),
    CONSTRAINT positions_portfolio_instrument_key UNIQUE (portfolio_id, instrument_id)
);

-- 5.5 virtual_transactions ----------------------------------------------------
CREATE TABLE virtual_transactions (
    id              uuid          PRIMARY KEY DEFAULT gen_random_uuid(),
    portfolio_id    uuid          NOT NULL,
    user_id         uuid          NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    amount          numeric(14,2) NOT NULL,
    operation_type  varchar(24)   NOT NULL,
    idempotency_key uuid          NOT NULL,
    request_hash    char(64)      NOT NULL,
    created_at      timestamptz   NOT NULL DEFAULT now(),
    CONSTRAINT vt_amount_range CHECK (amount >= 0.01 AND amount <= 1000000.00),
    CONSTRAINT vt_operation_type CHECK (operation_type IN ('CONTRIBUTION')),
    CONSTRAINT vt_request_hash_hex CHECK (request_hash ~ '^[0-9a-f]{64}$'),
    CONSTRAINT vt_user_idempotency_key UNIQUE (user_id, idempotency_key),
    -- операция не может ссылаться на портфель другого пользователя даже при ошибке в коде
    CONSTRAINT vt_portfolio_owner_fk FOREIGN KEY (portfolio_id, user_id)
        REFERENCES portfolios (id, user_id) ON DELETE CASCADE
);
CREATE INDEX vt_portfolio_created_idx ON virtual_transactions (portfolio_id, created_at DESC, id DESC);

-- 5.6 learning content ---------------------------------------------------------
CREATE TABLE learning_modules (
    id            uuid         PRIMARY KEY,
    slug          varchar(64)  NOT NULL,
    title         varchar(200) NOT NULL,
    body          text         NOT NULL,
    display_order int          NOT NULL,
    is_published  boolean      NOT NULL DEFAULT true,
    CONSTRAINT learning_modules_slug_key UNIQUE (slug),
    CONSTRAINT learning_modules_display_order_key UNIQUE (display_order)
);

CREATE TABLE quiz_questions (
    id            uuid PRIMARY KEY,
    module_id     uuid NOT NULL REFERENCES learning_modules (id) ON DELETE CASCADE,
    prompt        text NOT NULL,
    display_order int  NOT NULL,
    CONSTRAINT quiz_questions_module_order_key UNIQUE (module_id, display_order),
    CONSTRAINT quiz_questions_id_module_key UNIQUE (id, module_id)
);

CREATE TABLE quiz_options (
    id            uuid    PRIMARY KEY,
    question_id   uuid    NOT NULL REFERENCES quiz_questions (id) ON DELETE CASCADE,
    label         text    NOT NULL,
    is_correct    boolean NOT NULL,
    display_order int     NOT NULL,
    CONSTRAINT quiz_options_question_order_key UNIQUE (question_id, display_order),
    CONSTRAINT quiz_options_id_question_key UNIQUE (id, question_id)
);
-- не более одного верного варианта на вопрос (ровно один — проверяет db/scripts/assert_seed.sql)
CREATE UNIQUE INDEX quiz_options_one_correct_idx ON quiz_options (question_id) WHERE is_correct;

-- 5.7 quiz attempts ------------------------------------------------------------
CREATE TABLE quiz_attempts (
    id              uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    module_id       uuid        NOT NULL REFERENCES learning_modules (id),
    score           int         NOT NULL,
    total           int         NOT NULL,
    passed          boolean     NOT NULL,
    idempotency_key uuid        NOT NULL,
    request_hash    char(64)    NOT NULL,
    created_at      timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT quiz_attempts_score_range CHECK (score >= 0 AND total > 0 AND score <= total),
    CONSTRAINT quiz_attempts_request_hash_hex CHECK (request_hash ~ '^[0-9a-f]{64}$'),
    CONSTRAINT quiz_attempts_user_idempotency_key UNIQUE (user_id, idempotency_key)
);
CREATE INDEX quiz_attempts_user_module_created_idx ON quiz_attempts (user_id, module_id, created_at DESC);

CREATE TABLE quiz_attempt_answers (
    attempt_id  uuid NOT NULL REFERENCES quiz_attempts (id) ON DELETE CASCADE,
    question_id uuid NOT NULL,
    option_id   uuid NOT NULL,
    PRIMARY KEY (attempt_id, question_id),
    -- выбранный вариант обязан принадлежать своему вопросу
    CONSTRAINT qaa_option_question_fk FOREIGN KEY (option_id, question_id)
        REFERENCES quiz_options (id, question_id)
);

-- 5.8 achievements ---------------------------------------------------------------
CREATE TABLE achievement_definitions (
    code        varchar(64)  PRIMARY KEY,
    title       varchar(160) NOT NULL,
    description text         NOT NULL,
    rule_type   varchar(32)  NOT NULL
);

CREATE TABLE user_achievements (
    id                uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id           uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    achievement_code  varchar(64) NOT NULL REFERENCES achievement_definitions (code),
    -- уточнение реализации (§0.1 п.5): попытка, которой выдано достижение;
    -- позволяет вернуть те же new_achievements при идемпотентном повторе
    source_attempt_id uuid        NULL REFERENCES quiz_attempts (id) ON DELETE SET NULL,
    earned_at         timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT user_achievements_user_code_key UNIQUE (user_id, achievement_code)
);
CREATE INDEX user_achievements_user_idx ON user_achievements (user_id);
CREATE INDEX user_achievements_source_attempt_idx ON user_achievements (source_attempt_id);
