-- E9: проверка ролей микросервисов после service_roles.sql — права ровно такие, как задумано.
-- Нарушение → RAISE EXCEPTION, db-migrate завершается с ошибкой и сервисы не стартуют.
\set ON_ERROR_STOP on

DO $$
DECLARE
    bad text;
BEGIN
    -- Ни одна роль сервиса не суперпользователь и не может создавать роли/БД.
    SELECT string_agg(rolname, ', ') INTO bad FROM pg_roles
    WHERE rolname LIKE 'svc\_%' AND (rolsuper OR rolcreaterole OR rolcreatedb OR rolbypassrls);
    IF bad IS NOT NULL THEN RAISE EXCEPTION 'service roles too powerful: %', bad; END IF;

    -- Владение данными: чужие таблицы недоступны.
    IF has_table_privilege('svc_auth', 'goals', 'SELECT')
       OR has_table_privilege('svc_auth', 'virtual_transactions', 'SELECT')
       OR has_table_privilege('svc_auth', 'quiz_attempts', 'SELECT') THEN
        RAISE EXCEPTION 'svc_auth reads foreign tables';
    END IF;
    IF has_table_privilege('svc_portfolio', 'users', 'SELECT')
       OR has_table_privilege('svc_portfolio', 'quiz_options', 'SELECT') THEN
        RAISE EXCEPTION 'svc_portfolio reads foreign tables';
    END IF;
    IF has_table_privilege('svc_projection', 'users', 'SELECT')
       OR has_table_privilege('svc_projection', 'virtual_transactions', 'SELECT')
       OR has_table_privilege('svc_projection', 'goals', 'INSERT')
       OR has_table_privilege('svc_projection', 'goals', 'UPDATE') THEN
        RAISE EXCEPTION 'svc_projection has more than SELECT on goals';
    END IF;
    IF has_column_privilege('svc_learning', 'users', 'password_hash', 'SELECT')
       OR has_column_privilege('svc_learning', 'users', 'email', 'SELECT')
       OR has_table_privilege('svc_learning', 'goals', 'SELECT') THEN
        RAISE EXCEPTION 'svc_learning reads foreign data';
    END IF;
    -- Никто из сервисов не удаляет строки и не меняет схему.
    SELECT string_agg(DISTINCT grantee, ', ') INTO bad FROM information_schema.role_table_grants
    WHERE grantee LIKE 'svc\_%' AND privilege_type IN ('DELETE', 'TRUNCATE', 'REFERENCES', 'TRIGGER');
    IF bad IS NOT NULL THEN RAISE EXCEPTION 'service roles may delete or alter: %', bad; END IF;
    IF has_schema_privilege('svc_auth', 'public', 'CREATE') OR has_schema_privilege('svc_learning', 'public', 'CREATE')
       OR has_schema_privilege('svc_portfolio', 'public', 'CREATE') OR has_schema_privilege('svc_projection', 'public', 'CREATE') THEN
        RAISE EXCEPTION 'service roles may create objects in public';
    END IF;
END $$;
