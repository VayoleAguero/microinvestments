-- E5: несколько курсов. Курс — набор разделов со своей цепочкой открытия уроков и своим
-- достижением за прохождение. Контент (в т.ч. курсы) заполняет seed из db/content/course/*.json.

CREATE TABLE learning_courses (
    id                          uuid         PRIMARY KEY,
    slug                        varchar(64)  NOT NULL,
    title                       varchar(200) NOT NULL,
    description                 text         NOT NULL DEFAULT '',
    display_order               int          NOT NULL,
    -- Достижение за прохождение всех опубликованных модулей курса (rule_type COURSE_COMPLETED).
    completion_achievement_code varchar(64)  NULL REFERENCES achievement_definitions (code),
    CONSTRAINT learning_courses_slug_key UNIQUE (slug),
    CONSTRAINT learning_courses_display_order_key UNIQUE (display_order),
    CONSTRAINT learning_courses_title_not_blank CHECK (btrim(title) <> ''),
    CONSTRAINT learning_courses_display_order_positive CHECK (display_order > 0)
);

-- NULL допустим только между миграцией и seed (как unit_id в 000002): assert_seed.sql
-- требует курс у каждого раздела.
ALTER TABLE learning_units
    ADD COLUMN course_id uuid NULL REFERENCES learning_courses (id);
CREATE INDEX learning_units_course_idx ON learning_units (course_id);
