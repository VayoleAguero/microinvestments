# Общие функции smoke/acceptance. Подключать через `source`.
# Токены и пароли не печатаются: тело ответа выводится только при ошибке, без заголовков.

need() { command -v "$1" >/dev/null 2>&1 || { echo "нужна утилита: $1" >&2; exit 2; }; }
need curl
need jq

BASE="${API_BASE_URL:-http://127.0.0.1:18080}"
TOKEN=""
BODY_FILE="$(mktemp)"
REQ_FILE="$(mktemp)"
trap 'rm -f "$BODY_FILE" "$REQ_FILE"' EXIT

uuid() {
  if command -v uuidgen >/dev/null 2>&1; then uuidgen | tr 'A-Z' 'a-z'
  elif [[ -r /proc/sys/kernel/random/uuid ]]; then cat /proc/sys/kernel/random/uuid
  else powershell.exe -NoProfile -Command '[guid]::NewGuid().ToString()' | tr -d '\r'
  fi
}

# req EXPECT METHOD PATH [BODY] [IDEMPOTENCY_KEY] — тело ответа в $BODY_FILE, выход при другом коде.
req() {
  local expect="$1" method="$2" path="$3" body="${4:-}" key="${5:-}"
  local args=(-sS -m 15 -o "$BODY_FILE" -w '%{http_code}' -X "$method" "$BASE$path"
    -H 'Accept: application/json')
  [[ -n "$TOKEN" ]] && args+=(-H "Authorization: Bearer $TOKEN")
  [[ -n "$key" ]] && args+=(-H "Idempotency-Key: $key")
  # Тело — через файл: аргументы командной строки на Windows искажают не-ASCII (UTF-8).
  if [[ -n "$body" ]]; then
    printf '%s' "$body" >"$REQ_FILE"
    args+=(-H 'Content-Type: application/json' --data-binary "@$REQ_FILE")
  fi
  local code
  code=$(curl "${args[@]}") || code="curl-error"
  if [[ "$code" != "$expect" ]]; then
    echo "FAIL $method $path: ожидался $expect, получен $code" >&2
    jq -c 'del(.access_token)' "$BODY_FILE" 2>/dev/null >&2 || true
    exit 1
  fi
  echo "ok   $code $method $path"
}

json() { jq -r "$1" "$BODY_FILE"; }

check() { # check "описание" <условие jq, которое должно дать true>
  if [[ "$(jq -r "$2" "$BODY_FILE")" != "true" ]]; then
    echo "FAIL $1" >&2
    jq -c 'del(.access_token)' "$BODY_FILE" >&2
    exit 1
  fi
  echo "ok   $1"
}

# Ключ ответов учебного курса (генерирует services/api-go/cmd/coursegen) — только для тестов.
# Модули в нём — в порядке прохождения курса (display_order).
ANSWER_KEY="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)/contracts/fixtures/learning_answer_key.json"
# module_id N — id N-го урока курса (с 0).
module_id() { jq -r ".modules[$1].module_id" "$ANSWER_KEY" | tr -d '\r'; }
# module_answers N — тело попытки со всеми верными ответами N-го урока.
module_answers() {
  jq -c ".modules[$1].correct | {answers: [to_entries[] | {question_id: .key, option_id: .value}]}" "$ANSWER_KEY" | tr -d '\r'
}
