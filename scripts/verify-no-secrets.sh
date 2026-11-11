#!/usr/bin/env bash
# Поиск секретов в отслеживаемых файлах, в логах стенда и (если собран) в APK.
#   bash scripts/verify-no-secrets.sh
# Exit 0 — ничего не найдено; 1 — найдено (печатаются только файл:строка, без значения).
set -uo pipefail
cd "$(dirname "$0")/.."
fail=0
report() { echo "FAIL: $*"; fail=1; }

# 1. .env и прочие локальные файлы не отслеживаются Git.
for f in .env services/api-go/.env mobile/.env; do
  if git ls-files --error-unmatch "$f" >/dev/null 2>&1; then report "$f отслеживается Git"; fi
done
git ls-files | grep -E '\.(apk|aab|jks|keystore|p12|pem|key)$' | while read -r f; do echo "FAIL: бинарный/ключевой файл в Git: $f"; done | grep . && fail=1

# 2. Паттерны секретов в отслеживаемых файлах.
# Разрешены только явно примерные/тестовые значения (см. .env.example, compose.test.yaml)
# и синтетические хеши unit-тестов (ключ «keykey…» = $a2V5a2V5…).
allowed='\$a2V5a2V5a2V5a2V5|change_me_dev_only|replace_with_at_least_32_random_bytes_base64|test_only_pw|e2e_only_secret_32_bytes_minimum__|\$\{|\$\$\{|<.*>'
check_pattern() { # name regex
  local hits
  hits=$(git grep -nIE -e "$2" -- . ':!scripts/verify-no-secrets.sh' ':!*.lock' ':!mobile/pubspec.lock' | grep -vE "$allowed" || true)
  if [[ -n "$hits" ]]; then
    report "$1:"; echo "$hits" | cut -d: -f1,2 | sed 's/^/    /'
  fi
}
check_pattern "JWT_SECRET со значением"        'JWT_SECRET(=|:[[:space:]]+)["'"'"']?[A-Za-z0-9+/_-]{8,}'
check_pattern "POSTGRES_PASSWORD со значением" 'POSTGRES_PASSWORD(=|:[[:space:]]+)["'"'"']?[A-Za-z0-9+/_-]{6,}'
check_pattern "приватный ключ"                 '-----BEGIN [A-Z ]*PRIVATE KEY-----'
check_pattern "JWT-токен"                      'eyJ[A-Za-z0-9_-]{10,}\.eyJ[A-Za-z0-9_-]{10,}\.'
check_pattern "хеш Argon2id"                   '\$argon2id\$v=[0-9]+\$m=[0-9]+,t=[0-9]+,p=[0-9]+\$[A-Za-z0-9+/]{10,}'
check_pattern "AWS/GitHub-токен"               '(AKIA[0-9A-Z]{16}|gh[pousr]_[A-Za-z0-9]{36})'

# 3. Логи запущенных стендов (если есть).
for p in microinvest microinvest-test; do
  if docker compose -p "$p" ps -q api-go >/dev/null 2>&1 && [[ -n "$(docker compose -p "$p" ps -q api-go 2>/dev/null)" ]]; then
    logs=$(docker compose -p "$p" logs --no-color api-go calculation-rust 2>/dev/null)
    if grep -qE 'eyJ[A-Za-z0-9_-]{10,}\.' <<<"$logs"; then report "JWT в логах проекта $p"; fi
    if grep -qF '$argon2id$' <<<"$logs"; then report "хеш Argon2id в логах проекта $p"; fi
    if grep -qiE 'authorization["=: ]+bearer' <<<"$logs"; then report "заголовок Authorization в логах $p"; fi
    if grep -qE '"password"[[:space:]]*:' <<<"$logs"; then report "поле password в логах $p"; fi
    echo "ok   логи проекта $p проверены ($(wc -c <<<"$logs") байт)"
  fi
done

# 4. APK (после сборки в P7/P9).
for apk in mobile/build/app/outputs/flutter-apk/*.apk; do
  [[ -f "$apk" ]] || continue
  if unzip -p "$apk" 2>/dev/null | LC_ALL=C grep -aqE 'JWT_SECRET|POSTGRES_PASSWORD|change_me_dev_only|test_only_pw|e2e_only_secret'; then
    report "секрет в $apk"
  else
    echo "ok   $apk без секретов"
  fi
done

if [[ $fail -eq 0 ]]; then echo "verify-no-secrets: OK"; fi
exit $fail
