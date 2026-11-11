#!/usr/bin/env bash
# Удаляет ТОЛЬКО одноразовый тестовый стенд (проект microinvest-test, БД *_test).
# Основной стенд (проект microinvest, том pgdata) не затрагивается никогда.
set -euo pipefail

PROJECT="${COMPOSE_TEST_PROJECT:-microinvest-test}"
FILE="${COMPOSE_TEST_FILE:-compose.test.yaml}"
cd "$(dirname "$0")/.."

if [[ "$PROJECT" != "microinvest-test" ]]; then
  echo "reset-test-db: отказ — проект '$PROJECT', ожидался 'microinvest-test'" >&2
  exit 1
fi
db=$(docker compose -p "$PROJECT" -f "$FILE" config --format json |
  jq -r '.services.postgres.environment.POSTGRES_DB')
if [[ "$db" != *_test ]]; then
  echo "reset-test-db: отказ — имя БД '$db' не оканчивается на _test" >&2
  exit 1
fi

docker compose -p "$PROJECT" -f "$FILE" down -v --remove-orphans
echo "reset-test-db: стенд $PROJECT удалён (БД $db на tmpfs уничтожена)"
