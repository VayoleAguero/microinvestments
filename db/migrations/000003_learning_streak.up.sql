-- E2: серия дней обучения (стрик) и часовой пояс пользователя.
-- Источник истины — дни активности; «текущая серия» отдельно не хранится и считается запросом.

ALTER TABLE users
    ADD COLUMN time_zone varchar(64) NOT NULL DEFAULT 'Europe/Moscow',
    ADD COLUMN time_zone_changed_at timestamptz NULL,
    ADD CONSTRAINT users_time_zone_not_blank CHECK (btrim(time_zone) <> '');

-- Для составного FK «день → попытка того же пользователя».
ALTER TABLE quiz_attempts
    ADD CONSTRAINT quiz_attempts_id_user_key UNIQUE (id, user_id);

-- День засчитан, если в этот календарный день (по поясу пользователя в момент попытки)
-- записана хотя бы одна успешная попытка. Строка вставляется в транзакции попытки.
CREATE TABLE learning_activity_days (
    user_id          uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    activity_date    date        NOT NULL,
    first_attempt_id uuid        NOT NULL,
    created_at       timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT learning_activity_days_pkey PRIMARY KEY (user_id, activity_date),
    CONSTRAINT learning_activity_days_attempt_fk FOREIGN KEY (first_attempt_id, user_id)
        REFERENCES quiz_attempts (id, user_id) ON DELETE CASCADE,
    CONSTRAINT learning_activity_days_attempt_key UNIQUE (first_attempt_id)
);
