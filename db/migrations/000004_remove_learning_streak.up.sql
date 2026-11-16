-- E4: отказ от серии дней (решение владельца 2026-11-16, ADR-002; §21 п.4 мастер-плана —
-- streaks запрещены в MVP). 000003 не редактируется: она уже применена на стендах.
-- Удаляются дни активности, часовой пояс пользователя (нужен был только серии) и награды за серии.

DELETE FROM user_achievements
WHERE achievement_code IN (SELECT code FROM achievement_definitions WHERE rule_type = 'STREAK_DAYS');
DELETE FROM achievement_definitions WHERE rule_type = 'STREAK_DAYS';

DROP TABLE IF EXISTS learning_activity_days;
ALTER TABLE quiz_attempts DROP CONSTRAINT IF EXISTS quiz_attempts_id_user_key;
ALTER TABLE users
    DROP CONSTRAINT IF EXISTS users_time_zone_not_blank,
    DROP COLUMN IF EXISTS time_zone_changed_at,
    DROP COLUMN IF EXISTS time_zone;
