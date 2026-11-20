#!/usr/bin/env bash
# Локальный эквивалент .github/workflows/ci.yml (R-01: удалённого CI нет).
#   bash scripts/ci-local.sh            # все job'ы
#   bash scripts/ci-local.sh go-lint-test integration   # выбранные
# Go- и Rust-инструменты аудита запускаются в контейнерах (R-02: Smart App Control
# на Windows блокирует свежесобранные *.exe). Нужны: bash, docker, jq, curl, node/npx,
# flutter, cargo, go (для e2e на хосте).
# Итог печатается таблицей; exit 1, если упал хотя бы один блокирующий job.
set -uo pipefail
cd "$(dirname "$0")/.." || exit 2

GO_IMAGE=golang:1.27.4
RUST_IMAGE=rust:1.99.1-slim-bookworm
REDOCLY_VERSION=2.71.2
GOVULNCHECK_VERSION=v1.9.0
CARGO_AUDIT_VERSION=0.23.0
GITLEAKS_IMAGE=zricethezav/gitleaks:v8.21.2
FLUTTER_VERSION=3.47.9

export MSYS_NO_PATHCONV=1
gorun() { # gorun <каталог модуля> <команда…>
  local dir="$1"; shift
  docker run --rm -v "$PWD:/repo" -v microinvest-gomod:/go/pkg/mod \
    -v microinvest-gocache:/root/.cache/go-build -w "/repo/$dir" "$GO_IMAGE" sh -c "$*"
}

job_contract_lint() {
  npx --yes "@redocly/cli@$REDOCLY_VERSION" lint &&
    gorun tests/contract 'test -z "$(gofmt -l .)" && go vet ./... && go test -count=1 ./...'
}

job_go_lint_test() {
  gorun services/api-go 'out="$(gofmt -l .)"; [ -z "$out" ] || { echo "$out"; exit 1; };
    go vet ./... && go vet -tags=integration ./... && go test -count=1 ./... && CGO_ENABLED=1 go test -race -count=1 ./...'
}

job_go_integration() { make test-integration; }

job_rust_lint_test() {
  (cd services/calculation-rust &&
    cargo fmt --check && cargo clippy --all-targets --locked -- -D warnings && cargo test --all --locked)
}

job_flutter_check() {
  local v; v=$(flutter --version 2>/dev/null | head -1 | awk '{print $2}')
  [[ "$v" == "$FLUTTER_VERSION" ]] || { echo "ожидался Flutter $FLUTTER_VERSION, найден $v"; return 1; }
  (cd mobile && flutter pub get --enforce-lockfile >/dev/null &&
    dart format --output=none --set-exit-if-changed lib test integration_test test_driver &&
    flutter analyze && flutter test)
}

job_docker_build() {
  # Как в CI: конфигурация из .env.example. Локальный .env не трогается.
  local tmp; tmp=$(mktemp -d)
  cp .env.example "$tmp/.env"
  docker compose --env-file "$tmp/.env" build; local rc=$?
  rm -rf "$tmp"; return $rc
}

job_integration() {
  make test-stand && make smoke && make acceptance && make test-e2e && make verify-no-secrets
}

job_security() {
  gorun services/api-go "go run golang.org/x/vuln/cmd/govulncheck@$GOVULNCHECK_VERSION ./..." || return 1
  # База RustSec клонируется git-контейнером: встроенный libgit2 cargo-audit
  # на этой машине падает с «A pack entry could not be extracted».
  docker run --rm -v microinvest-advisory-db:/db alpine/git:2.47.2 -C /db/advisory-db pull -q 2>/dev/null ||
    docker run --rm -v microinvest-advisory-db:/db alpine/git:2.47.2 clone --depth 1 -q \
      https://github.com/RustSec/advisory-db.git /db/advisory-db || return 1
  docker run --rm -v "$PWD/services/calculation-rust:/src:ro" -v microinvest-cargo:/usr/local/cargo/registry \
    -v microinvest-cargo-tools:/opt/tools -v microinvest-advisory-db:/db -w /src "$RUST_IMAGE" sh -c "
      /opt/tools/bin/cargo-audit --version 2>/dev/null | grep -q \" $CARGO_AUDIT_VERSION\" || cargo install cargo-audit --version $CARGO_AUDIT_VERSION --locked --force --root /opt/tools
      /opt/tools/bin/cargo-audit audit --db /db/advisory-db --no-fetch" || return 1
  docker run --rm -v "$PWD:/repo" "$GITLEAKS_IMAGE" git /repo --redact --no-banner \
    --gitleaks-ignore-path /repo/.gitleaksignore --exit-code 1 || return 1
  echo "--- flutter pub outdated (информативно)"
  (cd mobile && flutter pub outdated --no-dev-dependencies --show-all) || true
}

job_android_build() {
  (cd mobile && flutter pub get --enforce-lockfile >/dev/null &&
    flutter build apk --debug --dart-define=API_BASE_URL=https://example.invalid) || return 1
  if unzip -p mobile/build/app/outputs/flutter-apk/app-debug.apk |
    LC_ALL=C grep -aqE 'JWT_SECRET|JWT_PRIVATE_KEY|POSTGRES_PASSWORD|change_me_dev_only|test_only_pw|e2e_only_secret'; then
    echo "секрет в APK"; return 1
  fi
}

ALL=(contract-lint go-lint-test go-integration rust-lint-test flutter-check docker-build integration security android-build)
JOBS=("${@:-${ALL[@]}}")
declare -A RESULT TIME
failed=0
for j in "${JOBS[@]}"; do
  fn="job_${j//-/_}"
  declare -F "$fn" >/dev/null || { echo "неизвестный job: $j (есть: ${ALL[*]})"; exit 2; }
  echo; echo "===== $j"
  t0=$SECONDS
  if "$fn"; then RESULT[$j]=PASS; else RESULT[$j]=FAIL; failed=1; fi
  TIME[$j]=$((SECONDS - t0))
done

echo; echo "===== итог ci-local ($(date -Iseconds), $(git rev-parse --short HEAD))"
for j in "${JOBS[@]}"; do printf '%-16s %-5s %4ss\n' "$j" "${RESULT[$j]}" "${TIME[$j]}"; done
exit $failed
