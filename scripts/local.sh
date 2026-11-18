#!/usr/bin/env bash
# Локальный запуск без Docker: PostgreSQL установлен на хосте, Go API и Rust — нативные процессы.
# Стенды:
#   main — как compose.yaml:      API 127.0.0.1:8080, Rust 127.0.0.1:8081, БД из .env (POSTGRES_*)
#   test — как compose.test.yaml: API 127.0.0.1:18080, Rust 127.0.0.1:18081, БД microinvest_test
# Всё слушает только loopback (эмулятор Android ходит на 10.0.2.2 = loopback хоста).
#
#   bash scripts/local.sh build                   # go build + cargo build --release
#   bash scripts/local.sh db-init                 # роли и БД (нужен пароль суперпользователя)
#   bash scripts/local.sh up   [main|test]        # миграции + seed + запуск, ожидание /readyz
#   bash scripts/local.sh down [main|test|all]
#   bash scripts/local.sh ctl  <stand> stop|start|restart|pause|unpause <api-go|calculation-rust>
#   bash scripts/local.sh logs <stand> <svc...>
#   bash scripts/local.sh psql <stand> -c 'SQL'
#   bash scripts/local.sh reset-test              # пересоздать microinvest_test (только *_test)
#   CONFIRM=yes bash scripts/local.sh destroy-main # удалить данные основного стенда
#   bash scripts/local.sh status
#
# Windows: запущенные процессы наследуют дескрипторы, поэтому вывод `up`/`ctl start` нельзя
# отправлять в конвейер (`| tail` не дождётся EOF) — перенаправляйте в файл.
# Пароль суперпользователя PostgreSQL — PGSUPER_PASSWORD (env или файл .env.pgsuper, не в Git).
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
RUN="$ROOT/tmp/local"
mkdir -p "$RUN"

case "$(uname -s)" in
  MINGW* | MSYS* | CYGWIN*) WIN=1 EXE=.exe ;;
  *) WIN=0 EXE= ;;
esac
if [[ $WIN == 1 && -z "${PG_BIN:-}" && -d "/c/Program Files/PostgreSQL/16/bin" ]]; then
  PG_BIN="/c/Program Files/PostgreSQL/16/bin"
fi
PSQL="${PG_BIN:+$PG_BIN/}psql"
MIGRATE="${MIGRATE:-$(command -v migrate || echo "$HOME/go/bin/migrate$EXE")}"
PGHOST_LOCAL="${PGHOST_LOCAL:-127.0.0.1}"
PGPORT_LOCAL="${PGPORT_LOCAL:-5432}"

API_BIN="$ROOT/services/api-go/bin/api$EXE"
CALC_BIN="$ROOT/services/calculation-rust/target/release/calculation-rust$EXE"

die() { echo "local: $*" >&2; exit 1; }

load_env() {
  [[ -f "$ROOT/.env" ]] || die "нет .env (cp .env.example .env и задайте секреты)"
  set -a
  # shellcheck disable=SC1091
  . "$ROOT/.env"
  set +a
}

# Параметры стенда: порты, DSN, переменные Go.
stand() {
  case "$1" in
    main)
      load_env
      API_PORT=8080 CALC_PORT=8081
      DSN="postgres://$POSTGRES_USER:$POSTGRES_PASSWORD@$PGHOST_LOCAL:$PGPORT_LOCAL/$POSTGRES_DB?sslmode=disable"
      GO_ENV=(APP_ENV="$APP_ENV" JWT_SECRET="$JWT_SECRET" JWT_ISSUER="$JWT_ISSUER" JWT_AUDIENCE="$JWT_AUDIENCE"
        JWT_TTL="$JWT_TTL" PASS_PERCENT="$PASS_PERCENT" RATE_LIMIT_AUTH_PER_MIN="$RATE_LIMIT_AUTH_PER_MIN"
        ARGON2_MEMORY_KIB="$ARGON2_MEMORY_KIB" ARGON2_TIME="$ARGON2_TIME" ARGON2_THREADS="$ARGON2_THREADS"
        LOG_LEVEL="$LOG_LEVEL")
      RUST_LOG_LEVEL="${RUST_LOG:-info}"
      ;;
    test)
      API_PORT=18080 CALC_PORT=18081
      DSN="postgres://test:test_only_pw@$PGHOST_LOCAL:$PGPORT_LOCAL/microinvest_test?sslmode=disable"
      GO_ENV=(APP_ENV=test JWT_SECRET=e2e_only_secret_32_bytes_minimum__ JWT_ISSUER=microinvest-edu
        JWT_AUDIENCE=microinvest-mobile JWT_TTL=15m PASS_PERCENT=60 RATE_LIMIT_AUTH_PER_MIN=5
        ARGON2_MEMORY_KIB=19456 ARGON2_TIME=2 ARGON2_THREADS=1 LOG_LEVEL=info)
      RUST_LOG_LEVEL=warn
      ;;
    *) die "стенд '$1': ожидался main или test" ;;
  esac
  NAME="$1"
}

# Минимальное окружение процесса: только явные переменные (Rust не видит секретов, §2).
base_env() {
  if [[ $WIN == 1 ]]; then
    printf '%s\n' "SYSTEMROOT=${SYSTEMROOT:-C:\\Windows}" "PATH=$PATH" "TEMP=${TEMP:-}" "TMP=${TMP:-}"
  else
    printf '%s\n' "PATH=$PATH" "HOME=$HOME"
  fi
}

port_pids() {
  if [[ $WIN == 1 ]]; then
    netstat -ano | awk -v p=":$1" '$1=="TCP" && $4=="LISTENING" && substr($2, length($2)-length(p)+1)==p {print $5}' | sort -u
  else
    (command -v lsof >/dev/null && lsof -t -iTCP:"$1" -sTCP:LISTEN) || true
  fi
}

kill_port() {
  local pid
  for pid in $(port_pids "$1"); do
    if [[ $WIN == 1 ]]; then taskkill //F //PID "$pid" >/dev/null 2>&1 || true; else kill "$pid" 2>/dev/null || true; fi
  done
  for _ in $(seq 1 50); do [[ -z "$(port_pids "$1")" ]] && return 0; sleep 0.1; done
  die "порт $1 не освободился"
}

wait_port() {
  for _ in $(seq 1 100); do [[ -n "$(port_pids "$1")" ]] && return 0; sleep 0.1; done
  return 1
}

start_svc() {
  local svc=$1 log="$RUN/$NAME-$1.log"
  [[ -z "$(port_pids "$(svc_port "$svc")")" ]] || return 0
  local -a envs
  mapfile -t envs < <(base_env)
  case "$svc" in
    calculation-rust)
      [[ -x "$CALC_BIN" ]] || die "нет $CALC_BIN — bash scripts/local.sh build"
      nohup env -i "${envs[@]}" CALC_BIND_ADDR="127.0.0.1:$CALC_PORT" RUST_LOG="$RUST_LOG_LEVEL" \
        "$CALC_BIN" >>"$log" 2>&1 &
      ;;
    api-go)
      [[ -x "$API_BIN" ]] || die "нет $API_BIN — bash scripts/local.sh build"
      nohup env -i "${envs[@]}" "${GO_ENV[@]}" API_ADDR="127.0.0.1:$API_PORT" DATABASE_URL="$DSN" \
        CALCULATION_URL="http://127.0.0.1:$CALC_PORT" "$API_BIN" >>"$log" 2>&1 &
      ;;
    *) die "сервис '$svc'" ;;
  esac
  disown || true
  wait_port "$(svc_port "$svc")" || { tail -20 "$log" >&2; die "$svc ($NAME) не стартовал"; }
}

svc_port() { case "$1" in api-go) echo "$API_PORT" ;; calculation-rust) echo "$CALC_PORT" ;; *) die "сервис '$1'" ;; esac; }

stop_svc() { kill_port "$(svc_port "$1")"; }

# pause/unpause — аналог docker pause: процесс заморожен, порт открыт, ответа нет (тайм-аут).
signal_svc() {
  local pid fn
  for pid in $(port_pids "$(svc_port "$2")"); do
    if [[ $WIN == 1 ]]; then
      fn=NtSuspendProcess
      [[ $1 == unpause ]] && fn=NtResumeProcess
      powershell.exe -NoProfile -NonInteractive -Command "Add-Type -Namespace W -Name N -MemberDefinition '[DllImport(\"ntdll.dll\")] public static extern int $fn(IntPtr h);'; if ([W.N]::$fn((Get-Process -Id $pid).Handle) -ne 0) { exit 1 }" ||
        die "$1 $2: не удалось"
    else
      kill "-$([[ $1 == pause ]] && echo STOP || echo CONT)" "$pid"
    fi
  done
}

wait_ready() {
  local body
  for _ in $(seq 1 100); do
    body=$(curl -s "http://127.0.0.1:$API_PORT/readyz" || true)
    [[ "$body" == *'"postgres":"up"'* && "$body" == *'"calculation":"up"'* ]] && return 0
    sleep 0.2
  done
  echo "$body" >&2
  die "$NAME: /readyz не готов"
}

migrate_db() {
  [[ -x "$MIGRATE" ]] || die "нет migrate: go install -tags postgres github.com/golang-migrate/migrate/v4/cmd/migrate@v4.18.3"
  "$MIGRATE" -path "$ROOT/db/migrations" -database "$DSN" up 2>&1 | sed "s/^/migrate($NAME): /"
  local f
  for f in "$ROOT"/db/seeds/*.sql; do
    "$PSQL" -v ON_ERROR_STOP=1 -q -f "$f" -d "$DSN"
  done
  "$PSQL" -v ON_ERROR_STOP=1 -q -f "$ROOT/db/scripts/assert_seed.sql" -d "$DSN"
}

superuser() {
  if [[ -z "${PGSUPER_PASSWORD:-}" && -f "$ROOT/.env.pgsuper" ]]; then
    PGSUPER_PASSWORD=$(sed -n 's/^PGSUPER_PASSWORD=//p' "$ROOT/.env.pgsuper")
  fi
  [[ -n "${PGSUPER_PASSWORD:-}" ]] || die "задайте PGSUPER_PASSWORD (или файл .env.pgsuper)"
  PGPASSWORD="$PGSUPER_PASSWORD" "$PSQL" -h "$PGHOST_LOCAL" -p "$PGPORT_LOCAL" -U "${PGSUPER_USER:-postgres}" \
    -d postgres -v ON_ERROR_STOP=1 -q "$@"
}

cmd=${1:-}
shift || true
case "$cmd" in
  build)
    (cd "$ROOT/services/api-go" && go build -trimpath -o "bin/api$EXE" ./cmd/api)
    (cd "$ROOT/services/calculation-rust" && cargo build --release --locked)
    ;;
  db-init)
    load_env
    superuser -v u="$POSTGRES_USER" -v pw="$POSTGRES_PASSWORD" -v d="$POSTGRES_DB" <<'SQL'
SELECT format('CREATE ROLE %I LOGIN PASSWORD %L', :'u', :'pw') WHERE NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = :'u') \gexec
SELECT format('CREATE DATABASE %I OWNER %I', :'d', :'u') WHERE NOT EXISTS (SELECT 1 FROM pg_database WHERE datname = :'d') \gexec
SELECT 'CREATE ROLE test LOGIN PASSWORD ''test_only_pw''' WHERE NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'test') \gexec
SELECT 'CREATE DATABASE microinvest_test OWNER test' WHERE NOT EXISTS (SELECT 1 FROM pg_database WHERE datname = 'microinvest_test') \gexec
SQL
    echo "local: роли и БД готовы"
    ;;
  up)
    stand "${1:-main}"
    : >"$RUN/$NAME-api-go.log"
    : >"$RUN/$NAME-calculation-rust.log"
    migrate_db
    start_svc calculation-rust
    start_svc api-go
    wait_ready
    echo "local: стенд $NAME готов — http://127.0.0.1:$API_PORT (логи: tmp/local/$NAME-*.log)"
    ;;
  down)
    for s in $([[ "${1:-main}" == all ]] && echo main test || echo "${1:-main}"); do
      [[ $s == main ]] && API_PORT=8080 CALC_PORT=8081 || API_PORT=18080 CALC_PORT=18081
      stop_svc api-go
      stop_svc calculation-rust
      echo "local: стенд $s остановлен"
    done
    ;;
  ctl)
    stand "${1:?стенд}"
    action=${2:?stop|start|restart}
    shift 2
    for svc in "$@"; do
      case "$action" in
        stop) stop_svc "$svc" ;;
        start) start_svc "$svc" ;;
        restart) stop_svc "$svc" && start_svc "$svc" ;;
        pause | unpause) signal_svc "$action" "$svc" ;;
        *) die "действие '$action'" ;;
      esac
    done
    ;;
  logs)
    stand "${1:?стенд}"
    shift
    for svc in "$@"; do cat "$RUN/$NAME-$svc.log" 2>/dev/null || true; done
    ;;
  psql)
    stand "${1:?стенд}"
    shift
    "$PSQL" -d "$DSN" "$@"
    ;;
  reset-test)
    stand test
    db=microinvest_test
    [[ "$db" == *_test ]] || die "отказ: БД '$db' не *_test"
    stop_svc api-go
    superuser -c "DROP DATABASE IF EXISTS $db WITH (FORCE)" -c "CREATE DATABASE $db OWNER test"
    echo "local: БД $db пересоздана (основная БД не затрагивается)"
    ;;
  destroy-main)
    # Аналог make destroy-volumes: удаляет ВСЕ данные основного стенда — только с CONFIRM=yes.
    [[ "${CONFIRM:-}" == yes ]] || die "удалит БД основного стенда со всеми данными. Повторите: CONFIRM=yes bash scripts/local.sh destroy-main"
    stand main
    stop_svc api-go
    superuser -v d="$POSTGRES_DB" -v u="$POSTGRES_USER" <<'SQL'
SELECT format('DROP DATABASE IF EXISTS %I WITH (FORCE)', :'d') \gexec
SELECT format('CREATE DATABASE %I OWNER %I', :'d', :'u') \gexec
SQL
    echo "local: БД $POSTGRES_DB пересоздана пустой"
    ;;
  status)
    for p in 8080 8081 18080 18081; do
      printf '%-6s %s\n' "$p" "$([[ -n "$(port_pids $p)" ]] && echo слушает || echo -)"
    done
    ;;
  *)
    sed -n '2,18p' "$0"
    exit 1
    ;;
esac
