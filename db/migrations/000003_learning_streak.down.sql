-- Откат E2: дни активности и часовой пояс.
DROP TABLE IF EXISTS learning_activity_days;
ALTER TABLE quiz_attempts DROP CONSTRAINT IF EXISTS quiz_attempts_id_user_key;
ALTER TABLE users
    DROP CONSTRAINT IF EXISTS users_time_zone_not_blank,
    DROP COLUMN IF EXISTS time_zone_changed_at,
    DROP COLUMN IF EXISTS time_zone;
