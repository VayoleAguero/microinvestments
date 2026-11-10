#!/bin/sh
# Однократный job: миграции -> seed -> проверки seed. Запускается до старта Go API.
# Требует: migrate (golang-migrate), psql, переменная DATABASE_URL.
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

echo "db-migrate: done"
