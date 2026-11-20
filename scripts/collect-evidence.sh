#!/usr/bin/env bash
# Архив доказательств для ВКР (P10 §7): коммит, состояние стенда, отчёты, замеры, скриншоты, логи.
#   bash scripts/collect-evidence.sh            # основной стенд (compose.yaml, проект microinvest)
#   EVIDENCE_PROJECT=microinvest-test bash scripts/collect-evidence.sh
# Результат: evidence/<дата-время>/ и evidence/<дата-время>.tar.gz (каталог evidence/ — в .gitignore).
# Архив проверяется на секреты (scripts/verify-no-secrets.sh <каталог>); при находке — exit 1, tar не создаётся.
set -euo pipefail
cd "$(dirname "$0")/.."

PROJECT="${EVIDENCE_PROJECT:-microinvest}"
OUT="evidence/$(date +%Y%m%d-%H%M)"
mkdir -p "$OUT"

git rev-parse HEAD >"$OUT/commit.txt"
git describe --tags --always >>"$OUT/commit.txt"
git status --porcelain >"$OUT/git-status.txt"
git log --oneline >"$OUT/git-log.txt"
git tag -n1 >"$OUT/git-tags.txt"

{
  echo "date: $(date '+%F %T %z')"
  echo "uname: $(uname -a)"
  echo "docker: $(docker version --format '{{.Server.Version}}' 2>/dev/null || echo 'недоступен')"
  echo "compose: $(docker compose version --short 2>/dev/null || echo 'недоступен')"
  echo "flutter: $( (flutter --version 2>/dev/null || true) | head -1)"
} >"$OUT/environment.txt"

if docker compose -p "$PROJECT" ps -q >/dev/null 2>&1 && [[ -n "$(docker compose -p "$PROJECT" ps -q 2>/dev/null)" ]]; then
  docker compose -p "$PROJECT" ps --format json >"$OUT/compose-ps.json"
  # Только сервисы приложения; логи Go и Rust не содержат токенов и паролей (§12, TestNFR01_NoSecretsInLogs).
  docker compose -p "$PROJECT" logs --no-color --since 1h gateway auth-service portfolio-service projection-service learning-service calculation-rust >"$OUT/compose-logs.txt" 2>&1 || true
else
  echo "стенд $PROJECT не запущен — compose-ps и логи НЕ СОБИРАЛИСЬ" | tee "$OUT/compose-ps.txt"
fi

cp README.md docs/TEST_REPORT.md docs/MVP_ACCEPTANCE.md docs/THESIS_EVIDENCE.md docs/AI_USAGE_LOG.md \
  docs/IMPLEMENTATION_STATUS.md docs/ARCHITECTURE.md docs/SECURITY.md docs/DESIGN.md "$OUT/"
cp -r docs/performance docs/screenshots docs/diagram-specs "$OUT/"

if ! bash scripts/verify-no-secrets.sh "$OUT"; then
  echo "collect-evidence: в $OUT найдены секреты — архив не создан, каталог оставлен для разбора" >&2
  exit 1
fi
tar -czf "$OUT.tar.gz" -C evidence "$(basename "$OUT")"
echo "collect-evidence: $OUT.tar.gz ($(du -h "$OUT.tar.gz" | cut -f1))"
