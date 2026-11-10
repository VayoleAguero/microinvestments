-- Проверки целостности учебного seed. Любое нарушение -> ошибка и ненулевой код psql.
DO $$
BEGIN
    IF (SELECT count(*) FROM learning_modules WHERE is_published) < 3 THEN
        RAISE EXCEPTION 'seed: less than 3 published learning modules';
    END IF;

    IF EXISTS (SELECT 1 FROM learning_modules m
               WHERE m.is_published
                 AND (SELECT count(*) FROM quiz_questions q WHERE q.module_id = m.id) < 3) THEN
        RAISE EXCEPTION 'seed: published module with fewer than 3 questions';
    END IF;

    IF EXISTS (SELECT 1 FROM quiz_questions q
               WHERE (SELECT count(*) FROM quiz_options o
                      WHERE o.question_id = q.id AND o.is_correct) <> 1) THEN
        RAISE EXCEPTION 'seed: question without exactly one correct option';
    END IF;

    IF EXISTS (SELECT 1 FROM quiz_questions q
               WHERE (SELECT count(*) FROM quiz_options o WHERE o.question_id = q.id) < 2) THEN
        RAISE EXCEPTION 'seed: question with fewer than 2 options';
    END IF;

    IF (SELECT count(*) FROM achievement_definitions
        WHERE code IN ('FIRST_LESSON_PASSED', 'THREE_LESSONS_PASSED')) <> 2 THEN
        RAISE EXCEPTION 'seed: required achievement definitions are missing';
    END IF;
END $$;

SELECT 'assert_seed: OK' AS result;
