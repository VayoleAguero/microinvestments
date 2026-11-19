#!/usr/bin/env bash
# Быстрый happy-path (§10.3, ≤ 30 с). По умолчанию — тестовый стенд 127.0.0.1:18080:
#   make test-stand && make smoke
#   API_BASE_URL=http://localhost:8080 bash scripts/smoke.sh   # основной стенд
set -euo pipefail
source "$(dirname "$0")/lib.sh"
start=$SECONDS

EMAIL="smoke+$(date +%s)$RANDOM@example.org"
PASS="Smoke_Test_Pass_$RANDOM$RANDOM"
M1=$(module_id 0)
M2=$(module_id 1)

req 200 GET /healthz
req 200 GET /readyz
check "readyz: postgres и calculation up" '.components.postgres == "up" and .components.calculation == "up"'

req 201 POST /api/v1/auth/register "{\"email\":\"$EMAIL\",\"password\":\"$PASS\"}"
TOKEN=$(json .access_token)
req 200 GET /api/v1/me
check "me: email совпадает" ".email == \"$EMAIL\""

req 200 GET /api/v1/portfolios
PORTFOLIO=$(json '.items[0].id')
check "портфель создан при регистрации, 0.00" '.items[0].total_contributed == "0.00"'

req 201 POST /api/v1/goals '{"title":"Smoke","target_amount":"120000.00","contribution_amount":"1500.00","period_months":12}'

KEY=$(uuid)
TX='{"amount":"1500.00","operation_type":"CONTRIBUTION"}'
req 201 POST "/api/v1/portfolios/$PORTFOLIO/transactions" "$TX" "$KEY"
TX_ID=$(json .transaction.id)
check "сумма после взноса 1500.00" '.current_total_contributed == "1500.00"'
req 200 POST "/api/v1/portfolios/$PORTFOLIO/transactions" "$TX" "$KEY"
check "повтор тем же ключом — та же операция" ".transaction.id == \"$TX_ID\" and .current_total_contributed == \"1500.00\""

req 200 POST /api/v1/projections '{"initial_amount":"1500.00","periodic_contribution":"1500.00","months":12,"annual_rate_percent":"6.0000"}'
check "прогноз: 13 точек, внесено 19500.00" '(.points | length) == 13 and .total_contributed == "19500.00"'

req 200 GET /api/v1/learning/course
check "курс по умолчанию: 5 разделов, 17 уроков" '(.units | length) == 5 and .total_modules == 17 and .slug == "financial-literacy"'
req 200 GET /api/v1/learning/courses
check "каталог: 3 курса" '(.items | length) == 3 and .items[1].slug == "investing-masters" and .items[2].slug == "investing-practice"'
req 200 GET "/api/v1/learning/modules/$M1"
check "правильные ответы и пояснения не раскрываются" '[.. | objects | (has("is_correct") or has("explanation"))] | any | not'

req 409 POST "/api/v1/learning/modules/$M2/attempts" "$(module_answers 1)" "$(uuid)"
check "урок 2 закрыт до прохождения урока 1" '.error.code == "MODULE_LOCKED"'
req 201 POST "/api/v1/learning/modules/$M1/attempts" "$(module_answers 0)" "$(uuid)"
check "урок 1 пройден на 5/5, разбор по 5 вопросам" '.passed == true and .score == 5 and (.results | length) == 5'

req 200 GET /api/v1/achievements
check "получено достижение FIRST_LESSON_PASSED" '[.items[] | select(.unlocked) | .code] == ["FIRST_LESSON_PASSED"]'

echo "SMOKE OK за $((SECONDS - start)) с"
