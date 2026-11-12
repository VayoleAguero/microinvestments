-- E1: курс финансовой грамотности — разделы, карточки уроков, пояснения к вопросам.
-- 000001 не меняется: она уже применена на стендах. Контент заполняет seed (db/seeds/001_learning.sql,
-- генерируется из db/content/course/*.json командой `go run ./cmd/coursegen`).

-- Разделы курса.
CREATE TABLE learning_units (
    id            uuid         PRIMARY KEY,
    slug          varchar(64)  NOT NULL,
    title         varchar(200) NOT NULL,
    description   text         NOT NULL DEFAULT '',
    display_order int          NOT NULL,
    CONSTRAINT learning_units_slug_key UNIQUE (slug),
    CONSTRAINT learning_units_display_order_key UNIQUE (display_order),
    CONSTRAINT learning_units_title_not_blank CHECK (btrim(title) <> ''),
    CONSTRAINT learning_units_display_order_positive CHECK (display_order > 0)
);

-- Модуль (урок) принадлежит разделу. unit_id допускает NULL только на время между миграцией
-- и seed: assert_seed.sql требует раздел у каждого опубликованного модуля.
ALTER TABLE learning_modules
    ADD COLUMN unit_id           uuid NULL REFERENCES learning_units (id),
    ADD COLUMN summary           text NOT NULL DEFAULT '',
    ADD COLUMN estimated_minutes int  NOT NULL DEFAULT 3,
    ADD CONSTRAINT learning_modules_estimated_minutes_range CHECK (estimated_minutes BETWEEN 1 AND 30);
CREATE INDEX learning_modules_unit_idx ON learning_modules (unit_id);

-- Карточки урока: короткие шаги, которые показываются по одной.
CREATE TABLE lesson_cards (
    id            uuid         PRIMARY KEY,
    module_id     uuid         NOT NULL REFERENCES learning_modules (id) ON DELETE CASCADE,
    display_order int          NOT NULL,
    kind          varchar(16)  NOT NULL,
    title         varchar(200) NOT NULL,
    body          text         NOT NULL,
    CONSTRAINT lesson_cards_module_order_key UNIQUE (module_id, display_order),
    CONSTRAINT lesson_cards_kind_valid CHECK (kind IN ('text', 'example', 'tip', 'term', 'warning')),
    CONSTRAINT lesson_cards_body_not_blank CHECK (btrim(body) <> '')
);

-- Пояснение к вопросу. Секрет до сдачи попытки, как и quiz_options.is_correct.
ALTER TABLE quiz_questions
    ADD COLUMN explanation text NOT NULL DEFAULT '';
