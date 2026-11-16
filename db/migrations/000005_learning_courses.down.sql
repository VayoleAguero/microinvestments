-- Откат E5: один курс без явной сущности «курс».
DROP INDEX IF EXISTS learning_units_course_idx;
ALTER TABLE learning_units DROP COLUMN IF EXISTS course_id;
DROP TABLE IF EXISTS learning_courses;
