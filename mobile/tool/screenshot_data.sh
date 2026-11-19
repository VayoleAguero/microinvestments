#!/usr/bin/env bash
# Данные для скриншотов интерфейса (test/screenshots): демо-пользователь заполняется через настоящий
# Go API тестового стенда, ответы сервера сохраняются как JSON. Тест скриншотов потом рендерит
# настоящие экраны приложения на этих ответах — без эмулятора.
#
#   bash scripts/local.sh up test                  # стенд 127.0.0.1:18080 (БД microinvest_test)
#   bash mobile/tool/screenshot_data.sh            # → mobile/test/screenshots/data/*.json
#   cd mobile && SCREENSHOTS=1 flutter test test/screenshots --update-goldens
#
# Подбор бумаг берёт живые цены MOEX ISS на момент запуска. В данных нет секретов: почта демо-пользователя
# на example.org, токен в файлы не пишется.
set -euo pipefail
[[ -n "${DEBUG:-}" ]] && set -x

ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
B="${API_BASE_URL:-http://127.0.0.1:18080}/api/v1"
OUT="$ROOT/mobile/test/screenshots/data"
KEY="$ROOT/contracts/fixtures/learning_answer_key.json"
mkdir -p "$OUT"
jq() { command jq "$@" | tr -d '\r'; } # jq для Windows пишет CRLF

uuid() { cat /proc/sys/kernel/random/uuid 2>/dev/null || powershell -NoProfile -c '[guid]::NewGuid().ToString()' | tr -d '\r'; }
api() { # METHOD PATH [BODY] — с токеном и ключом идемпотентности. Тело идёт через stdin:
  # curl на Windows перекодирует аргументы командной строки в ANSI и портит кириллицу.
  local m="$1" p="$2" body="${3:-}"
  if [[ -z "$body" ]]; then
    curl -sf -X "$m" "$B$p" -H "Authorization: Bearer $T"
  else
    printf '%s' "$body" | curl -sf -X "$m" "$B$p" -H "Authorization: Bearer $T" \
      -H 'Content-Type: application/json' -H "Idempotency-Key: $(uuid)" --data-binary @-
  fi
}
save() { jq . >"$OUT/$1.json"; echo "  $1.json"; }

T=$(curl -sf -X POST "$B/auth/register" -H 'Content-Type: application/json' \
  -d "{\"email\":\"demo-$(date +%s)@example.org\",\"password\":\"Demo-Passw0rd-2026\"}" | jq -r .access_token)

echo "Цели (последняя созданная — первая в списке: «Машина», для неё план)"
api POST /goals '{"title":"Отпуск в Калининграде","target_amount":"150000.00","contribution_amount":"12500.00","period_months":12}' >/dev/null
api POST /goals '{"title":"Подушка безопасности","target_amount":"240000.00","contribution_amount":"8000.00","period_months":30}' >/dev/null
G1=$(api POST /goals '{"title":"Машина","target_amount":"600000.00","contribution_amount":"10000.00","period_months":48}' | jq -r .id)

echo "Взносы"
P=$(api GET '/portfolios?limit=1' | jq -r '.items[0].id')
for a in 50000.00 25000.00 10000.00 12500.00 10000.00 30000.00 10000.00 12500.00 15000.00 12500.00; do
  api POST "/portfolios/$P/transactions" "{\"amount\":\"$a\",\"operation_type\":\"CONTRIBUTION\"}" >/dev/null
done

echo "Уроки: первые 3 курса финграмотности и первый урок практического курса"
pass() {
  local body
  body=$(jq -c --arg id "$1" '.modules[] | select(.module_id == $id) |
    {answers: [.correct | to_entries[] | {question_id: .key, option_id: .value}]}' "$KEY")
  api POST "/learning/modules/$1/attempts" "$body"
}
for id in $(jq -r '.modules | sort_by(.display_order) | .[0:3][] .module_id' "$KEY"); do pass "$id" >/dev/null; done
PRACTICE=$(api GET '/learning/courses?limit=100' | jq -r '.items[] | select(.slug == "investing-practice") | .id')
FIRST_PRACTICE=$(api GET "/learning/course?course_id=$PRACTICE" | jq -r '.units[0].modules[0].id')
pass "$FIRST_PRACTICE" | save attempt

echo "Ответы API"
api GET /me | save me
api GET '/goals?limit=100' | save goals
api GET "/goals/$G1" | save goal
api GET "/portfolios/$P" | save portfolio
api GET "/portfolios/$P/transactions?limit=20&offset=0" | save transactions
api GET '/learning/courses?limit=100' | save courses
for c in $(api GET '/learning/courses?limit=100' | jq -r '.items[] | "\(.slug)=\(.id)"'); do
  api GET "/learning/course?course_id=${c#*=}" | save "course-${c%%=*}"
done
api GET /learning/progress | save progress
api GET "/learning/modules/$FIRST_PRACTICE" | save module
SECOND_PRACTICE=$(jq -r '.units[0].modules[1].id' "$OUT/course-investing-practice.json")
api GET "/learning/modules/$SECOND_PRACTICE" | save module-next
api GET '/achievements?limit=100' | save achievements
api GET "/investment-ideas?goal_id=$G1&risk=balanced" | save ideas
api GET "/investment-ideas?goal_id=$G1&risk=aggressive" | save ideas-aggressive
api GET "/investment-ideas/purchase?goal_id=$G1&risk=balanced" | save purchase
TOTAL=$(jq -r .total_contributed "$OUT/portfolio.json")
RATE=$(jq -r .expected_annual_rate_percent "$OUT/ideas.json")
api POST /projections "{\"initial_amount\":\"$TOTAL\",\"periodic_contribution\":\"10000.00\",\"months\":48,\"annual_rate_percent\":\"$RATE\"}" | save projection
echo "готово: $OUT"
