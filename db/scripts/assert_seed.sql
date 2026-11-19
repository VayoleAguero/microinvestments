-- Проверки целостности учебного seed (курсы E1, E5, E8). Любое нарушение -> ошибка и ненулевой код psql.
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM learning_units WHERE course_id IS NULL) THEN
        RAISE EXCEPTION 'seed: learning unit without course';
    END IF;

    -- Курс проходится целиком: у каждого курса с уроками есть достижение COURSE_COMPLETED.
    IF EXISTS (SELECT 1 FROM learning_courses c
               WHERE EXISTS (SELECT 1 FROM learning_units u WHERE u.course_id = c.id)
                 AND NOT EXISTS (SELECT 1 FROM achievement_definitions d
                                 WHERE d.code = c.completion_achievement_code
                                   AND d.rule_type = 'COURSE_COMPLETED')) THEN
        RAISE EXCEPTION 'seed: course without COURSE_COMPLETED achievement';
    END IF;

    IF (SELECT count(*) FROM learning_courses) < 3 THEN
        RAISE EXCEPTION 'seed: less than 3 learning courses';
    END IF;

    IF (SELECT count(*) FROM learning_units) < 12 THEN
        RAISE EXCEPTION 'seed: less than 12 learning units';
    END IF;

    IF (SELECT count(*) FROM learning_modules WHERE is_published) < 45 THEN
        RAISE EXCEPTION 'seed: less than 45 published learning modules';
    END IF;

    IF EXISTS (SELECT 1 FROM learning_modules WHERE is_published AND unit_id IS NULL) THEN
        RAISE EXCEPTION 'seed: published module without unit';
    END IF;

    IF EXISTS (SELECT 1 FROM learning_modules m
               WHERE m.is_published
                 AND (SELECT count(*) FROM lesson_cards c WHERE c.module_id = m.id) < 4) THEN
        RAISE EXCEPTION 'seed: published module with fewer than 4 lesson cards';
    END IF;

    IF EXISTS (SELECT 1 FROM learning_modules m
               WHERE m.is_published
                 AND (SELECT count(*) FROM quiz_questions q WHERE q.module_id = m.id) < 5) THEN
        RAISE EXCEPTION 'seed: published module with fewer than 5 questions';
    END IF;

    IF EXISTS (SELECT 1 FROM quiz_questions q
               WHERE (SELECT count(*) FROM quiz_options o
                      WHERE o.question_id = q.id AND o.is_correct) <> 1) THEN
        RAISE EXCEPTION 'seed: question without exactly one correct option';
    END IF;

    IF EXISTS (SELECT 1 FROM quiz_questions q
               WHERE (SELECT count(*) FROM quiz_options o WHERE o.question_id = q.id) NOT BETWEEN 3 AND 4) THEN
        RAISE EXCEPTION 'seed: question with option count outside 3..4';
    END IF;

    IF EXISTS (SELECT 1 FROM quiz_questions q JOIN learning_modules m ON m.id = q.module_id
               WHERE m.is_published AND btrim(q.explanation) = '') THEN
        RAISE EXCEPTION 'seed: question without explanation';
    END IF;

    -- Порядок уроков сквозной и без пропусков: 1..N.
    IF EXISTS (SELECT 1 FROM (
                   SELECT display_order, row_number() OVER (ORDER BY display_order) AS rn
                   FROM learning_modules WHERE is_published) s
               WHERE s.display_order <> s.rn) THEN
        RAISE EXCEPTION 'seed: published module display_order is not 1..N';
    END IF;

    IF (SELECT count(*) FROM achievement_definitions
        WHERE code IN ('FIRST_LESSON_PASSED', 'THREE_LESSONS_PASSED', 'HALF_COURSE', 'COURSE_COMPLETED',
                       'COURSE_COMPLETED_INVESTING_MASTERS')) <> 5 THEN
        RAISE EXCEPTION 'seed: required achievement definitions are missing';
    END IF;

    -- У каждого раздела есть достижение по правилу UNIT_COMPLETED_<SLUG> (internal/achievements).
    IF EXISTS (SELECT 1 FROM learning_units u
               WHERE NOT EXISTS (SELECT 1 FROM achievement_definitions d
                                 WHERE d.code = 'UNIT_COMPLETED_' || upper(replace(u.slug, '-', '_'))
                                   AND d.rule_type = 'UNIT_COMPLETED')) THEN
        RAISE EXCEPTION 'seed: unit without UNIT_COMPLETED achievement';
    END IF;
END $$;

SELECT 'assert_seed: OK' AS result;
