#!/bin/sh
# Однократный job: миграции -> seed -> проверки seed -> роли микросервисов (E9).
# Запускается до старта Go-сервисов.
# Требует: migrate (golang-migrate), psql, переменная DATABASE_URL (владелец схемы).
# Роли сервисов создаются, если заданы DB_PASSWORD_AUTH, DB_PASSWORD_PORTFOLIO,
# DB_PASSWORD_PROJECTION, DB_PASSWORD_LEARNING (все четыре или ни одного).
set -eu

: "${DATABASE_URL:?DATABASE_URL is required}"
DB_DIR="${DB_DIR:-/db}"

echo "db-migrate: applying migrations"
migrate -path "$DB_DIR/migrations" -database "$DATABASE_URL" up

echo "db-migrate: applying seeds"
for f in "$DB_DIR"/seeds/*.sql; do
    echo "db-migrate: seed $(basename "$f")"
    psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -q -f "$f"
done

echo "db-migrate: asserting seed integrity"
psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -q -f "$DB_DIR/scripts/assert_seed.sql"

set -- "${DB_PASSWORD_AUTH:-}" "${DB_PASSWORD_PORTFOLIO:-}" "${DB_PASSWORD_PROJECTION:-}" "${DB_PASSWORD_LEARNING:-}"
given=0
for pw in "$@"; do [ -n "$pw" ] && given=$((given + 1)); done
if [ "$given" -eq 4 ]; then
    echo "db-migrate: service roles (least privilege)"
    # Пароли передаются переменными psql и не попадают в вывод.
    psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -q \
        -v pw_auth="$1" -v pw_portfolio="$2" -v pw_projection="$3" -v pw_learning="$4" \
        -f "$DB_DIR/scripts/service_roles.sql"
    psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -q -f "$DB_DIR/scripts/assert_service_roles.sql"
elif [ "$given" -ne 0 ]; then
    echo "db-migrate: set all four DB_PASSWORD_* or none" >&2
    exit 1
else
    echo "db-migrate: DB_PASSWORD_* not set, service roles skipped"
fi

echo "db-migrate: done"
