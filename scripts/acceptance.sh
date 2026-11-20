#!/usr/bin/env bash
# Сценарий приёмки §15, шаги 3–14, без UI — против одноразового стенда compose.test.yaml.
#   make test-stand && make acceptance
#   без Docker: make acceptance-local (стенд scripts/local.sh, STAND=local)
# Шаги 12–13 останавливают Rust и перезапускают Go — поэтому только проект microinvest-test.
set -euo pipefail
source "$(dirname "$0")/lib.sh"
cd "$(dirname "$0")/.."

PROJECT="${COMPOSE_TEST_PROJECT:-microinvest-test}"
[[ "$PROJECT" == "microinvest-test" ]] || { echo "acceptance: только проект microinvest-test" >&2; exit 1; }
if [[ "${STAND:-docker}" == local ]]; then
  COMPOSE=(bash scripts/local.sh ctl test) # стенд без Docker: make local-test-stand
else
  COMPOSE=(docker compose -p "$PROJECT" -f compose.test.yaml)
fi
start=$SECONDS
step() { echo; echo "== Шаг $1"; }

wait_ready() { # wait_ready up|down
  for _ in $(seq 1 120); do
    if curl -s -m 2 "$BASE/readyz" | jq -e ".components.postgres == \"up\" and .components.calculation == \"$1\"" >/dev/null 2>&1; then
      return 0
    fi
    sleep 0.5
  done
  echo "FAIL стенд не перешёл в calculation=$1" >&2; exit 1
}
restore_rust() { "${COMPOSE[@]}" start calculation-rust >/dev/null 2>&1 || true; }
trap 'restore_rust; rm -f "$BODY_FILE" "$REQ_FILE"' EXIT

# Первые три урока курса по порядку (открываются последовательно) и верные ответы к ним.
M=("$(module_id 0)" "$(module_id 1)" "$(module_id 2)")
ANS=("$(module_answers 0)" "$(module_answers 1)" "$(module_answers 2)")

req 200 GET /readyz
check "стенд готов: postgres и calculation up" '.components.postgres == "up" and .components.calculation == "up"'

step "3: регистрация учебной учётной записи"
EMAIL="acceptance+$(date +%s)$RANDOM@example.org"
PASS="Acceptance_Pass_$RANDOM$RANDOM"
CREDS="{\"email\":\"$EMAIL\",\"password\":\"$PASS\"}"
req 201 POST /api/v1/auth/register "$CREDS"
TOKEN=$(json .access_token)
check "токен Bearer выдан" '.token_type == "Bearer" and (.access_token | length) > 20'

step "4: пустой виртуальный портфель 0.00"
req 200 GET /api/v1/portfolios
PORTFOLIO=$(json '.items[0].id')
check "один портфель, 0.00 RUB" '(.items | length) == 1 and .items[0].total_contributed == "0.00" and .items[0].base_currency == "RUB"'

step "5: цель «Обучение» 120000.00 / 3000.00 / 36 мес."
req 201 POST /api/v1/goals '{"title":"Обучение","target_amount":"120000.00","contribution_amount":"3000.00","period_months":36}'
GOAL=$(json .id)
check "цель сохранена с десятичными строками" '.title == "Обучение" and .target_amount == "120000.00" and .contribution_amount == "3000.00" and .period_months == 36'

step "6: виртуальный взнос 1500.00, история и сумма"
KEY=$(uuid)
TX='{"amount":"1500.00","operation_type":"CONTRIBUTION"}'
req 201 POST "/api/v1/portfolios/$PORTFOLIO/transactions" "$TX" "$KEY"
TX_ID=$(json .transaction.id)
check "сумма взносов 1500.00" '.current_total_contributed == "1500.00"'
req 200 GET "/api/v1/portfolios/$PORTFOLIO/transactions"
check "в истории одна операция 1500.00" '(.items | length) == 1 and .items[0].amount == "1500.00"'

step "7: тот же запрос с тем же Idempotency-Key — второй операции нет"
req 200 POST "/api/v1/portfolios/$PORTFOLIO/transactions" "$TX" "$KEY"
check "возвращена та же операция" ".transaction.id == \"$TX_ID\" and .current_total_contributed == \"1500.00\""
req 200 GET "/api/v1/portfolios/$PORTFOLIO/transactions"
check "в истории по-прежнему одна операция" '(.items | length) == 1'

step "8: прогноз 1500.00 + 3000.00 × 36 мес. под 6.0000 %"
PROJ="{\"initial_amount\":\"1500.00\",\"periodic_contribution\":\"3000.00\",\"months\":36,\"annual_rate_percent\":\"6.0000\",\"goal_id\":\"$GOAL\"}"
req 200 POST /api/v1/projections "$PROJ"
check "37 точек, внесено 109500.00, есть дисклеймер" '(.points | length) == 37 and .total_contributed == "109500.00" and (.disclaimer | length) > 0'
check "расчётная стоимость > внесённого при 6 %" '(.estimated_final_value | tonumber) > 109500'
echo "     расчётная стоимость: $(json .estimated_final_value)"

step "9: 1-й учебный модуль — первое достижение"
req 201 POST "/api/v1/learning/modules/${M[0]}/attempts" "${ANS[0]}" "$(uuid)"
check "PASS 5/5 и FIRST_LESSON_PASSED" '.passed == true and .score == 5 and (.results | length) == 5 and ([.new_achievements[].code] == ["FIRST_LESSON_PASSED"])'

step "10: ещё 2 урока по порядку — 3 из 45 и второе достижение"
req 201 POST "/api/v1/learning/modules/${M[1]}/attempts" "${ANS[1]}" "$(uuid)"
check "урок 2 пройден" '.passed == true'
req 201 POST "/api/v1/learning/modules/${M[2]}/attempts" "${ANS[2]}" "$(uuid)"
check "урок 3 пройден и THREE_LESSONS_PASSED" '.passed == true and ([.new_achievements[].code] == ["THREE_LESSONS_PASSED"])'
req 200 GET /api/v1/learning/progress
check "прогресс 3 из 45" '.passed_modules == 3 and .total_modules == 45 and .total_units == 12'

step "10a: второй курс «Инвестирование» — своя цепочка уроков"
C2=$(jq -r ".modules[17].course_id" "$ANSWER_KEY" | tr -d '')
I1=$(module_id 17)
I2=$(module_id 18)
req 200 GET /api/v1/learning/courses
check "в каталоге 3 курса: 17, 16 и 12 уроков" '(.items | length) == 3 and .items[2].total_modules == 12 and .items[0].total_modules == 17 and .items[0].passed_modules == 3 and .items[1].slug == "investing-masters" and .items[1].total_modules == 16 and .items[1].passed_modules == 0'
req 200 GET "/api/v1/learning/course?course_id=$C2"
check "курс инвестирования: 4 раздела, 16 уроков, первый открыт" '(.units | length) == 4 and .total_modules == 16 and .units[0].modules[0].status == "not_started" and .units[0].modules[1].status == "locked"'
req 409 POST "/api/v1/learning/modules/$I2/attempts" "$(module_answers 18)" "$(uuid)"
check "урок 2 второго курса закрыт" '.error.code == "MODULE_LOCKED"'
req 201 POST "/api/v1/learning/modules/$I1/attempts" "$(module_answers 17)" "$(uuid)"
check "урок 1 второго курса пройден без прохождения первого курса" '.passed == true and (.new_achievements | length) == 0'
req 200 GET /api/v1/learning/progress
check "общий прогресс 4 из 45" '.passed_modules == 4'

step "11: выход и повторный вход — состояние сохранено"
TOKEN=""
req 200 POST /api/v1/auth/login "$CREDS"
TOKEN=$(json .access_token)
req 200 GET "/api/v1/goals/$GOAL"
check "цель на месте" '.title == "Обучение"'
req 200 GET "/api/v1/portfolios/$PORTFOLIO"
check "сумма взносов 1500.00" '.total_contributed == "1500.00"'
req 200 GET /api/v1/achievements
check "2 достижения получены" '([.items[] | select(.unlocked)] | length) == 2'

step "12: Rust остановлен — прогноз 503, портфель и уроки работают"
"${COMPOSE[@]}" stop calculation-rust >/dev/null 2>&1
wait_ready down
t0=$(date +%s%N)
req 503 POST /api/v1/projections "$PROJ"
ms=$(( ($(date +%s%N) - t0) / 1000000 ))
check "контролируемая ошибка CALCULATION_UNAVAILABLE" '.error.code == "CALCULATION_UNAVAILABLE"'
echo "     503 за $ms мс"
(( ms <= 2500 )) || { echo "FAIL 503 дольше 2.5 с" >&2; exit 1; }
req 200 GET "/api/v1/portfolios/$PORTFOLIO"
req 201 POST "/api/v1/portfolios/$PORTFOLIO/transactions" '{"amount":"100.00","operation_type":"CONTRIBUTION"}' "$(uuid)"
check "взнос без Rust: сумма 1600.00" '.current_total_contributed == "1600.00"'
req 200 GET /api/v1/learning/modules
req 200 GET /api/v1/achievements

step "13: Rust запущен — прогноз работает; перезапуск Go — данные на месте"
"${COMPOSE[@]}" start calculation-rust >/dev/null 2>&1
wait_ready up
req 200 POST /api/v1/projections "$PROJ"
"${COMPOSE[@]}" restart gateway auth-service portfolio-service projection-service learning-service >/dev/null 2>&1
wait_ready up
req 200 GET "/api/v1/portfolios/$PORTFOLIO"
check "после перезапуска Go сумма 1600.00" '.total_contributed == "1600.00"'
req 200 GET /api/v1/learning/progress
check "после перезапуска Go прогресс 4 из 45" '.passed_modules == 4'

step "14: второй пользователь не видит портфель первого — 404"
OWNER_TOKEN=$TOKEN
req 201 POST /api/v1/auth/register "{\"email\":\"acceptance-b+$(date +%s)$RANDOM@example.org\",\"password\":\"Acceptance_B_$RANDOM$RANDOM\"}"
TOKEN=$(json .access_token)
req 404 GET "/api/v1/portfolios/$PORTFOLIO"
check "тело 404 без данных первого" '.error.code == "NOT_FOUND" and (tostring | contains("1600.00") | not)'
req 404 GET "/api/v1/goals/$GOAL"
req 404 GET "/api/v1/portfolios/$PORTFOLIO/transactions"
TOKEN=$OWNER_TOKEN
req 200 GET "/api/v1/portfolios/$PORTFOLIO"

echo
echo "ACCEPTANCE OK (шаги 3–14) за $((SECONDS - start)) с"
