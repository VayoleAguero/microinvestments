#!/usr/bin/env bash
# Сводная таблица §16 из сырых результатов scripts/load_test.sh.
#   bash scripts/load_summary.sh [docs/performance/raw] > docs/performance/results.md
# Латентность — http_req_duration (мс), Success % — доля успешных check'ов,
# CPU — среднее по сэмплам docker stats (% одного ядра), RAM — максимум (MiB).
set -euo pipefail
cd "$(dirname "$0")/.."
RAW="${1:-docs/performance/raw}"
command -v jq >/dev/null || { echo "нужен jq" >&2; exit 2; }

# cpu_mem <stats.csv> <контейнер-суффикс> → "cpu_avg mem_max"
cpu_mem() {
  awk -F, -v c="$2" '
    function mib(s,   v, u) {
      v = s + 0; u = s; sub(/^[0-9.]+/, "", u)
      if (u ~ /^GiB/) return v * 1024
      if (u ~ /^KiB/) return v / 1024
      if (u ~ /^B/)   return v / 1048576
      return v
    }
    NR > 1 && $2 ~ c"-1$" {
      cpu = $3; sub(/%/, "", cpu); s += cpu; n++
      split($4, m, " / "); v = mib(m[1]); if (v > mx) mx = v
    }
    END { if (n) printf "%.0f %.0f", s / n, mx; else printf "— —" }' "$1"
}

row() { # row <файл json> <ключ сценария k6> <stats.csv> — колонки от Requests до RAM
  local f=$1 sc=$2
  jq -r --arg sc "$sc" '
    .metrics as $m
    | ($m["http_req_duration{scenario:" + $sc + "}"]) as $d
    | ($m["http_reqs{scenario:" + $sc + "}"]) as $r
    | ($m["checks{scenario:" + $sc + "}"]) as $c
    | [($r.count | tostring),
       ((100 * $c.passes / ($c.passes + $c.fails)) | . * 100 | round / 100 | tostring),
       ($r.rate | . * 10 | round / 10 | tostring),
       ($d.med | . * 10 | round / 10 | tostring), ($d["p(95)"] | . * 10 | round / 10 | tostring),
       ($d["p(99)"] | . * 10 | round / 10 | tostring), ($d.max | . * 10 | round / 10 | tostring)]
    | join(" | ")' "$f" | tr -d '\n'
  read -r gc gm <<<"$(cpu_mem "$3" gateway)"
  read -r rc rm <<<"$(cpu_mem "$3" calculation-rust)"
  read -r pc pm <<<"$(cpu_mem "$3" postgres)"
  echo " | $gc / $rc / $pc | $gm / $rm / $pm |"
}

echo "| Сценарий | Прогон | Requests | Success % | RPS | p50, ms | p95, ms | p99, ms | max, ms | CPU % Go/Rust/PG | RAM MiB Go/Rust/PG |"
echo "|---|---|---|---|---|---|---|---|---|---|---|"
for s in A B C; do
  key=$(case $s in A) echo A_goals ;; B) echo B_portfolio ;; C) echo C_projection ;; esac)
  for f in "$RAW/${s}"_*.json; do
    [[ -f "$f" ]] || continue
    r=${f##*_}; r=${r%.json}
    echo -n "| $s | $r | "; row "$f" "$key" "$RAW/stats_${s}_${r}.csv"
  done
done
if [[ -f "$RAW/D_1.json" ]]; then
  echo -n "| D: C (Rust остановлен) | 1 | "; row "$RAW/D_1.json" D_projection "$RAW/stats_D_1.csv"
  echo -n "| D: A (параллельно) | 1 | "; row "$RAW/D_1.json" D_goals "$RAW/stats_D_1.csv"
  echo
  echo "Коды ответов в сценарии D:"
  jq -r '.metrics | to_entries[] | select(.key | startswith("status_count{")) | select(.value.count > 0)
    | "- \(.key | capture("name:(?<n>[^,]+),status:(?<s>[^}]+)") | "\(.n) → \(.s)"): \(.value.count)"' "$RAW/D_1.json"
fi
