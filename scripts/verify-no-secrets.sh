#!/usr/bin/env bash
# Поиск секретов в отслеживаемых файлах, в логах стенда и (если собран) в APK.
#   bash scripts/verify-no-secrets.sh
#   bash scripts/verify-no-secrets.sh <каталог>   # только проверка каталога (архив доказательств, P10)
# Exit 0 — ничего не найдено; 1 — найдено (печатаются только файл:строка, без значения).
set -uo pipefail
target=""
if [[ $# -gt 0 ]]; then target=$(cd "$1" && pwd) || exit 2; fi
cd "$(dirname "$0")/.."
fail=0
report() { echo "FAIL: $*"; fail=1; }

# Режим каталога: те же шаблоны по всем текстовым файлам каталога плюс фактические значения
# JWT_SECRET и POSTGRES_PASSWORD из локального .env (если он есть) — они не должны встречаться нигде.
if [[ -n "$target" ]]; then
  find "$target" -name '.env' -o -name '*.env' -o -name '*.jks' -o -name '*.keystore' -o -name '*.pem' -o -name '*.key' \
    | while read -r f; do echo "FAIL: файл $f в каталоге"; done | grep . && fail=1
  dir_pattern() { # name regex
    local hits
    hits=$(grep -rnIE -e "$2" "$target" 2>/dev/null \
      | grep -vE '\$a2V5a2V5a2V5a2V5|change_me_dev_only|replace_with_at_least_32_random_bytes_base64|test_only_pw|e2e_only_secret_32_bytes_minimum__|0/LmGf15QnRioK|k2aKrizVkr0yjuNWPfJfGUtJueY|\$\{|<.*>' || true)
    if [[ -n "$hits" ]]; then report "$1:"; echo "$hits" | cut -d: -f1,2 | sed 's/^/    /'; fi
  }
  dir_pattern "JWT_SECRET со значением"        'JWT_SECRET(=|:[[:space:]]+)["'"'"']?[A-Za-z0-9+/_-]{8,}'
  dir_pattern "JWT_PRIVATE_KEY со значением"   'JWT_PRIVATE_KEY(=|:[[:space:]]+)["'"'"']?[A-Za-z0-9+/_-]{8,}'
  dir_pattern "POSTGRES_PASSWORD со значением" 'POSTGRES_PASSWORD(=|:[[:space:]]+)["'"'"']?[A-Za-z0-9+/_-]{6,}'
  dir_pattern "приватный ключ"                 '-----BEGIN [A-Z ]*PRIVATE KEY-----'
  dir_pattern "JWT-токен"                      'eyJ[A-Za-z0-9_-]{10,}\.eyJ[A-Za-z0-9_-]{10,}\.'
  dir_pattern "хеш Argon2id"                   '\$argon2id\$v=[0-9]+\$m=[0-9]+,t=[0-9]+,p=[0-9]+\$[A-Za-z0-9+/]{10,}'
  dir_pattern "заголовок Authorization"        '[Aa]uthorization["=: ]+[Bb]earer [A-Za-z0-9]'
  if [[ -f .env ]]; then
    for var in JWT_SECRET JWT_PRIVATE_KEY POSTGRES_PASSWORD; do
      val=$(grep -E "^$var=" .env | head -1 | cut -d= -f2-)
      [[ ${#val} -ge 6 ]] || continue
      if grep -rqF -- "$val" "$target" 2>/dev/null; then report "значение $var из .env найдено в $target"; fi
    done
  fi
  [[ $fail -eq 0 ]] && echo "verify-no-secrets: каталог $target — OK"
  exit $fail
fi

# 1. .env и прочие локальные файлы не отслеживаются Git.
for f in .env services/api-go/.env mobile/.env; do
  if git ls-files --error-unmatch "$f" >/dev/null 2>&1; then report "$f отслеживается Git"; fi
done
git ls-files | grep -E '\.(apk|aab|jks|keystore|p12|pem|key)$' | while read -r f; do echo "FAIL: бинарный/ключевой файл в Git: $f"; done | grep . && fail=1

# 2. Паттерны секретов в отслеживаемых файлах.
# Разрешены только явно примерные/тестовые значения (см. .env.example, compose.test.yaml)
# и синтетические хеши unit-тестов (ключ «keykey…» = $a2V5a2V5…).
allowed='\$a2V5a2V5a2V5a2V5|change_me_dev_only|replace_with_at_least_32_random_bytes_base64|test_only_pw|e2e_only_secret_32_bytes_minimum__|0/LmGf15QnRioK|k2aKrizVkr0yjuNWPfJfGUtJueY|\$\{|\$\$\{|<.*>'
check_pattern() { # name regex
  local hits
  hits=$(git grep -nIE -e "$2" -- . ':!scripts/verify-no-secrets.sh' ':!*.lock' ':!mobile/pubspec.lock' | grep -vE "$allowed" || true)
  if [[ -n "$hits" ]]; then
    report "$1:"; echo "$hits" | cut -d: -f1,2 | sed 's/^/    /'
  fi
}
check_pattern "JWT_SECRET со значением"        'JWT_SECRET(=|:[[:space:]]+)["'"'"']?[A-Za-z0-9+/_-]{8,}'
check_pattern "JWT_PRIVATE_KEY со значением"   'JWT_PRIVATE_KEY(=|:[[:space:]]+)["'"'"']?[A-Za-z0-9+/_-]{8,}'
check_pattern "JWT_PRIVATE_KEY со значением"   'JWT_PRIVATE_KEY(=|:[[:space:]]+)["'"'"']?[A-Za-z0-9+/_-]{8,}'
check_pattern "POSTGRES_PASSWORD со значением" 'POSTGRES_PASSWORD(=|:[[:space:]]+)["'"'"']?[A-Za-z0-9+/_-]{6,}'
check_pattern "приватный ключ"                 '-----BEGIN [A-Z ]*PRIVATE KEY-----'
check_pattern "JWT-токен"                      'eyJ[A-Za-z0-9_-]{10,}\.eyJ[A-Za-z0-9_-]{10,}\.'
check_pattern "хеш Argon2id"                   '\$argon2id\$v=[0-9]+\$m=[0-9]+,t=[0-9]+,p=[0-9]+\$[A-Za-z0-9+/]{10,}'
check_pattern "AWS/GitHub-токен"               '(AKIA[0-9A-Z]{16}|gh[pousr]_[A-Za-z0-9]{36})'

# 3. Логи запущенных стендов (если есть).
for p in microinvest microinvest-test; do
  if docker compose -p "$p" ps -q gateway >/dev/null 2>&1 && [[ -n "$(docker compose -p "$p" ps -q gateway 2>/dev/null)" ]]; then
    logs=$(docker compose -p "$p" logs --no-color gateway auth-service portfolio-service projection-service learning-service calculation-rust 2>/dev/null)
    if grep -qE 'eyJ[A-Za-z0-9_-]{10,}\.' <<<"$logs"; then report "JWT в логах проекта $p"; fi
    if grep -qF '$argon2id$' <<<"$logs"; then report "хеш Argon2id в логах проекта $p"; fi
    if grep -qiE 'authorization["=: ]+bearer' <<<"$logs"; then report "заголовок Authorization в логах $p"; fi
    if grep -qE '"password"[[:space:]]*:' <<<"$logs"; then report "поле password в логах $p"; fi
    echo "ok   логи проекта $p проверены ($(wc -c <<<"$logs") байт)"
  fi
done

# 3б. Логи локальных стендов без Docker (scripts/local.sh).
for f in tmp/local/*-gateway.log tmp/local/*-*-service.log tmp/local/*-calculation-rust.log; do
  [[ -s "$f" ]] || continue
  if grep -qE 'eyJ[A-Za-z0-9_-]{10,}\.' "$f"; then report "JWT в $f"; fi
  if grep -qF '$argon2id$' "$f"; then report "хеш Argon2id в $f"; fi
  if grep -qiE 'authorization["=: ]+bearer' "$f"; then report "заголовок Authorization в $f"; fi
  if grep -qE '"password"[[:space:]]*:' "$f"; then report "поле password в $f"; fi
  echo "ok   $f проверен ($(wc -c <"$f") байт)"
done

# 4. APK (после сборки в P7/P9).
for apk in mobile/build/app/outputs/flutter-apk/*.apk; do
  [[ -f "$apk" ]] || continue
  if unzip -p "$apk" 2>/dev/null | LC_ALL=C grep -aqE 'JWT_SECRET|JWT_PRIVATE_KEY|POSTGRES_PASSWORD|change_me_dev_only|test_only_pw|e2e_only_secret'; then
    report "секрет в $apk"
  else
    echo "ok   $apk без секретов"
  fi
done

if [[ $fail -eq 0 ]]; then echo "verify-no-secrets: OK"; fi
exit $fail
