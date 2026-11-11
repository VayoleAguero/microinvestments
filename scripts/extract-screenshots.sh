#!/usr/bin/env bash
# Собирает скриншоты интеграционного теста из его вывода.
# Тест печатает каждый PNG строками `[png] <name> <i>/<n> <base64>` (см.
# mobile/integration_test/app_flow_test.dart), потому что при `flutter test`
# на устройстве нет драйвера, а приложение с его кэшем удаляется после прогона.
#   cd mobile && flutter test integration_test/app_flow_test.dart -d <device> \
#     --dart-define=API_BASE_URL=http://10.0.2.2:8080 > ../itest.log 2>&1
#   bash scripts/extract-screenshots.sh itest.log [docs/screenshots]
set -euo pipefail
log="${1:?usage: extract-screenshots.sh <log> [out-dir]}"
out="${2:-$(dirname "$0")/../docs/screenshots}"
mkdir -p "$out"

# Префиксы logcat/flutter (`I/flutter (123): `) отбрасываются; CR от Windows — тоже.
lines=$(tr -d '\r' <"$log" | sed -n 's/.*\[png\] /[png] /p')
[[ -n "$lines" ]] || { echo "в $log нет строк [png]" >&2; exit 1; }

fail=0
for name in $(awk '{print $2}' <<<"$lines" | sort -u); do
  parts=$(awk -v n="$name" '$2 == n {print $3}' <<<"$lines")
  total=${parts##*/}
  got=$(awk -v n="$name" '$2 == n' <<<"$lines" | awk '{print $3}' | sort -u | wc -l)
  if [[ "$got" -ne "$total" ]]; then
    echo "FAIL $name: получено $got из $total частей" >&2; fail=1; continue
  fi
  awk -v n="$name" '$2 == n {split($3, p, "/"); print p[1], $4}' <<<"$lines" |
    sort -n -u -k1,1 | awk '{printf "%s", $2}' | base64 -d >"$out/$name.png"
  if [[ "$(head -c 8 "$out/$name.png" | od -An -tx1 | tr -d ' \n')" != "89504e470d0a1a0a" ]]; then
    echo "FAIL $name: не PNG" >&2; fail=1; continue
  fi
  echo "ok   $name.png ($(wc -c <"$out/$name.png") байт)"
done
exit $fail
