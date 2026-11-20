#!/usr/bin/env bash
# Нагрузочное тестирование по методике мастер-плана §16 (P9).
#   make test-stand && bash scripts/load_test.sh        (≈ 14 мин)
# Стенд — compose.test.yaml (проект microinvest-test): те же образы, что compose.yaml,
# БД на tmpfs. Выделенный пользователь load+<ts>@example.org остаётся только
# в этой одноразовой БД и исчезает при `make reset-test-db` / `down`.
# k6 работает в контейнере в сети стенда (http://gateway:8080; E9: лимит шлюза на IP выключите — GATEWAY_RATE_LIMIT_PER_SEC=0 make test-stand), клиент нагрузки —
# на той же машине: его CPU конкурирует с сервисами — указано в README замеров.
# Результаты: docs/performance/raw/<сценарий>_<прогон>.{json,csv.gz} и stats_*.csv.
set -euo pipefail
source "$(dirname "$0")/lib.sh"
cd "$(dirname "$0")/.."

PROJECT=microinvest-test
[[ "${COMPOSE_TEST_PROJECT:-$PROJECT}" == "$PROJECT" ]] || { echo "load_test: только проект $PROJECT" >&2; exit 1; }
COMPOSE=(docker compose -p "$PROJECT" -f compose.test.yaml)
K6_IMAGE=grafana/k6:1.0.0
VUS=${VUS:-10}
DURATION=${DURATION:-60s}
RUNS=${RUNS:-3}
PAUSE=${PAUSE:-10}
WARMUP=${WARMUP:-60s}
OUT=${LOAD_OUT:-docs/performance/raw}
INNER_BASE=http://gateway:8080

restore_rust() { "${COMPOSE[@]}" start calculation-rust >/dev/null 2>&1 || true; }
STATS_PID=""
stats_kill() { if [[ -n "$STATS_PID" ]]; then kill "$STATS_PID" 2>/dev/null || true; fi; STATS_PID=""; }
trap 'restore_rust; stats_kill; rm -f "$BODY_FILE" "$REQ_FILE"' EXIT

# 1. Стенд готов.
req 200 GET /readyz
check "postgres и calculation up" '.components.postgres == "up" and .components.calculation == "up"'
mkdir -p "$OUT"

# 2. Выделенный пользователь и фиксированные данные: 20 целей, 20 взносов.
EMAIL="load+$(date +%s)@example.org"
PASS="Load_Test_Pass_$RANDOM$RANDOM"
CREDS="{\"email\":\"$EMAIL\",\"password\":\"$PASS\"}"
req 201 POST /api/v1/auth/register "$CREDS" >/dev/null
TOKEN=$(json .access_token)
req 200 GET /api/v1/portfolios >/dev/null
PORTFOLIO=$(json '.items[0].id')
for i in $(seq 1 20); do
  req 201 POST /api/v1/goals "{\"title\":\"Цель $i\",\"target_amount\":\"$((i * 10000)).00\",\"contribution_amount\":\"$((i * 100)).00\",\"period_months\":$((i + 11))}" >/dev/null
  req 201 POST "/api/v1/portfolios/$PORTFOLIO/transactions" "{\"amount\":\"$((i * 50)).25\",\"operation_type\":\"CONTRIBUTION\"}" "$(uuid)" >/dev/null
done
req 200 GET "/api/v1/portfolios/$PORTFOLIO"
check "20 взносов в портфеле" '.transaction_count == 20'
echo "setup: пользователь создан, 20 целей, 20 взносов"

# JWT живёт 15 мин — перед каждым прогоном новый токен (вход: ≤ 1 раза в минуту, лимит 5/мин).
relogin() { TOKEN=""; req 200 POST /api/v1/auth/login "$CREDS" >/dev/null; TOKEN=$(json .access_token); }

stats_start() { # stats_start <файл>: docker stats раз в 2 с
  echo "ts,name,cpu_percent,mem_usage" >"$1"
  ( while true; do
      docker stats --no-stream --format '{{.Name}},{{.CPUPerc}},{{.MemUsage}}' \
        "$PROJECT-gateway-1" "$PROJECT-auth-service-1" "$PROJECT-portfolio-service-1" "$PROJECT-projection-service-1" "$PROJECT-learning-service-1" "$PROJECT-calculation-rust-1" "$PROJECT-postgres-1" 2>/dev/null |
        sed "s/^/$(date +%s),/" >>"$1"
      sleep 2
    done ) &
  STATS_PID=$!
}
stats_stop() { local p=$STATS_PID; stats_kill; if [[ -n "$p" ]]; then wait "$p" 2>/dev/null || true; fi; }

k6() { # k6 <сценарий> <имя результата> [длительность]
  local name=$2 duration=${3:-$DURATION} args=()
  if [[ -n "$name" ]]; then
    args=(--summary-export "/out/$name.json" --out "csv=/out/$name.csv.gz")
  fi
  MSYS_NO_PATHCONV=1 docker run --rm --network "${PROJECT}_edge" -v "$PWD/$OUT:/out" -v "$PWD/scripts/load:/scripts:ro" \
    -e SCENARIO="$1" -e BASE="$INNER_BASE" -e TOKEN="$TOKEN" -e PORTFOLIO="$PORTFOLIO" \
    -e VUS="$VUS" -e DURATION="$duration" \
    "$K6_IMAGE" run --quiet --no-color "${args[@]}" /scripts/scenarios.js
}

# 3. Разогрев (не учитывается).
relogin
echo; echo "== разогрев: сценарий A, $WARMUP, $VUS VUs"
k6 A "" "$WARMUP" >/dev/null

# 4–6. A, B, C: RUNS прогонов по DURATION, пауза PAUSE.
for s in A B C; do
  for r in $(seq 1 "$RUNS"); do
    relogin
    echo; echo "== сценарий $s, прогон $r/$RUNS ($DURATION, $VUS VUs)"
    stats_start "$OUT/stats_${s}_${r}.csv"
    k6 "$s" "${s}_${r}" | grep -E "http_req_duration|http_reqs|checks" || true
    stats_stop
    sleep "$PAUSE"
  done
done

# 7. Сценарий D: отказ Rust — C и A параллельно.
relogin
echo; echo "== сценарий D: calculation-rust остановлен, C + A параллельно ($DURATION)"
"${COMPOSE[@]}" stop calculation-rust >/dev/null
for _ in $(seq 1 60); do
  curl -s -m 2 "$BASE/readyz" | jq -e '.components.calculation == "down"' >/dev/null 2>&1 && break
  sleep 0.5
done
stats_start "$OUT/stats_D_1.csv"
k6 D "D_1" | grep -E "http_req_duration|http_reqs|checks" || true
stats_stop
restore_rust
for _ in $(seq 1 120); do
  curl -s -m 2 "$BASE/readyz" | jq -e '.components.calculation == "up"' >/dev/null 2>&1 && break
  sleep 0.5
done
req 200 GET /readyz
check "после сценария D calculation снова up" '.components.calculation == "up"'

# Окружение замера — рядом с сырыми данными.
{
  echo "date=$(date -Iseconds)"
  echo "commit=$(git rev-parse --short HEAD)"
  echo "k6_image=$K6_IMAGE vus=$VUS duration=$DURATION runs=$RUNS pause=${PAUSE}s warmup=$WARMUP"
  echo "docker=$(docker version --format '{{.Server.Version}}')"
  echo "images=$(docker inspect --format '{{.Config.Image}}' "$PROJECT-postgres-1") $(docker image inspect --format '{{.Id}}' "$PROJECT-gateway" | cut -c1-19) $(docker image inspect --format '{{.Id}}' "$PROJECT-calculation-rust" | cut -c1-19)"
} >"$OUT/environment.txt"

echo; echo "LOAD TEST OK: результаты в $OUT"
bash scripts/load_summary.sh "$OUT"
