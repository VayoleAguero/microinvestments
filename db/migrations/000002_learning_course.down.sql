-- Откат E1: удаляет карточки, разделы и новые колонки. Тексты уроков и вопросы остаются.
ALTER TABLE quiz_questions DROP COLUMN IF EXISTS explanation;
DROP TABLE IF EXISTS lesson_cards;
DROP INDEX IF EXISTS learning_modules_unit_idx;
ALTER TABLE learning_modules
    DROP CONSTRAINT IF EXISTS learning_modules_estimated_minutes_range,
    DROP COLUMN IF EXISTS estimated_minutes,
    DROP COLUMN IF EXISTS summary,
    DROP COLUMN IF EXISTS unit_id;
DROP TABLE IF EXISTS learning_units;
