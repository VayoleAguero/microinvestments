#!/usr/bin/env bash
# MicroInvest Edu — запуск всего проекта локально, без Docker (Git Bash на Windows, Linux, macOS).
#
#   bash run.sh            # = start: стенд (PostgreSQL на хосте + Go API + Rust) + эмулятор + приложение
#   bash run.sh backend    # только стенд: API http://127.0.0.1:8080
#   bash run.sh phone      # стенд + приложение на реальном Android-телефоне по USB (без эмулятора)
#   bash run.sh phone-lite # самый лёгкий: стенд + быстрая AOT-сборка (ARM) на телефон, без эмулятора
#                          # и без hot reload — для слабого ПК и старых телефонов (Android 7+)
#   bash run.sh apk-light  # только лёгкие APK (armeabi-v7a и arm64) в mobile/build/app/outputs/flutter-apk
#   bash run.sh lite       # экономный режим (~1,5 ГБ): сначала APK и остановка Gradle,
#                          # потом маленький эмулятор microinvest_lite (480×800, 1,5 ГБ RAM)
#   bash run.sh ui-test    # автоматический UI-сценарий на эмуляторе + скриншоты в docs/screenshots
#   bash run.sh stop       # остановить стенд и эмулятор (данные в PostgreSQL сохраняются)
#   bash run.sh status
#
# Один раз перед первым запуском (подробно — README, раздел «Запуск без Docker»):
#   cp .env.example .env               # задать ключи JWT (go run ./cmd/jwtkeygen) и пароли БД
#   bash scripts/local.sh db-init      # роли и БД (пароль суперпользователя PostgreSQL — .env.pgsuper)
#
# Переменные: AVD (по умолчанию microinvest_api35), ANDROID_HOME (по умолчанию ~/AppData/Local/Android/Sdk
# на Windows, ~/Android/Sdk иначе), DEVICE (id устройства, если подключено несколько).
# Машине с 8 ГБ RAM: перед запуском закройте браузер и другие тяжёлые программы —
# сборка Gradle и эмулятор вместе занимают 4–5 ГБ.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")" && pwd)"
LOG="$ROOT/tmp/run"
mkdir -p "$LOG"

case "$(uname -s)" in
  MINGW* | MSYS* | CYGWIN*) EXE=.exe SDK_DEFAULT="$HOME/AppData/Local/Android/Sdk" ;;
  Darwin) EXE= SDK_DEFAULT="$HOME/Library/Android/sdk" ;;
  *) EXE= SDK_DEFAULT="$HOME/Android/Sdk" ;;
esac
SDK="${ANDROID_HOME:-${ANDROID_SDK_ROOT:-$SDK_DEFAULT}}"
ADB="$SDK/platform-tools/adb$EXE"
EMULATOR="$SDK/emulator/emulator$EXE"
AVD="${AVD:-microinvest_api35}"
# Эмулятор Android видит loopback хоста как 10.0.2.2; стенд слушает только 127.0.0.1.
API_FOR_DEVICE="http://10.0.2.2:8080"

say() { printf '\n== %s\n' "$*"; }
die() { echo "run: $*" >&2; exit 1; }

backend() {
  [[ -f "$ROOT/.env" ]] || die "нет .env: cp .env.example .env и задайте ключи JWT и пароли БД"
  say "Сборка Go API и Rust (лог: tmp/run/build.log)"
  bash "$ROOT/scripts/local.sh" build >"$LOG/build.log" 2>&1 || { tail -30 "$LOG/build.log"; die "сборка не удалась"; }
  say "Миграции, seed и запуск стенда (лог: tmp/run/backend.log)"
  # Вывод в файл, а не в конвейер: на Windows запущенные процессы держат дескриптор (см. scripts/local.sh).
  bash "$ROOT/scripts/local.sh" up main >"$LOG/backend.log" 2>&1 || { cat "$LOG/backend.log"; die "стенд не поднялся"; }
  tail -1 "$LOG/backend.log"
  curl -s http://127.0.0.1:8080/readyz && echo
}

device_id() {
  "$ADB" devices | tr -d '\r' | awk 'NR > 1 && $2 == "device" {print $1}' | head -1
}

emulator_up() {
  [[ -x "$ADB" ]] || die "нет adb ($ADB): задайте ANDROID_HOME"
  if [[ -n "${DEVICE:-}" ]]; then return 0; fi
  if [[ -z "$(device_id)" ]]; then
    [[ -x "$EMULATOR" ]] || die "нет эмулятора ($EMULATOR)"
    say "Запуск эмулятора $AVD (лог: tmp/run/emulator.log)"
    # shellcheck disable=SC2086 # EMU_FLAGS — список флагов
    nohup "$EMULATOR" -avd "$AVD" -no-snapshot-save -no-audio -no-boot-anim ${EMU_FLAGS:-} >"$LOG/emulator.log" 2>&1 &
    disown || true
    "$ADB" wait-for-device
  fi
  say "Ожидание загрузки Android"
  for _ in $(seq 1 120); do
    [[ "$("$ADB" shell getprop sys.boot_completed 2>/dev/null | tr -d '\r')" == 1 ]] && break
    sleep 2
  done
  [[ "$("$ADB" shell getprop sys.boot_completed 2>/dev/null | tr -d '\r')" == 1 ]] || die "эмулятор не загрузился за 4 минуты"
  DEVICE="$(device_id)"
  echo "устройство: $DEVICE"
}

app() {
  say "Сборка и запуск приложения на $DEVICE (r — hot reload, q — выход)"
  cd "$ROOT/mobile"
  flutter pub get >/dev/null
  flutter run -d "$DEVICE" --dart-define=API_BASE_URL="$API_FOR_DEVICE"
}

ui_test() {
  say "UI-сценарий на $DEVICE: регистрация → цель → взнос → прогноз → оба курса → достижения → тёмная тема"
  echo "лог: tmp/run/ui-test.log (несколько минут: сборка APK + прогон)"
  local start=$SECONDS code=0
  (cd "$ROOT/mobile" && flutter pub get >/dev/null &&
    flutter test integration_test/app_flow_test.dart -d "$DEVICE" \
      --dart-define=API_BASE_URL="$API_FOR_DEVICE") >"$LOG/ui-test.log" 2>&1 || code=$?
  tr -d '\r' <"$LOG/ui-test.log" | sed -n 's/.*\(\[flow\].*\)/\1/p'
  echo "exit $code за $((SECONDS - start)) s"
  if [[ $code -ne 0 ]]; then
    grep -aE "EXCEPTION|Expected|Actual|Which:|Some tests failed" "$LOG/ui-test.log" | head -20 || true
    die "UI-сценарий не прошёл — полный вывод в tmp/run/ui-test.log"
  fi
  say "Скриншоты → docs/screenshots"
  bash "$ROOT/scripts/extract-screenshots.sh" "$LOG/ui-test.log" "$ROOT/docs/screenshots"
}

# Реальный телефон: USB-отладка включена, телефон подключён кабелем и отладка разрешена на экране.
# adb reverse пробрасывает 127.0.0.1:8080 телефона на 127.0.0.1:8080 ПК — стенд остаётся только на
# loopback, сеть Wi-Fi не нужна, а debug-сборка разрешает HTTP именно для 127.0.0.1.
phone_device() {
  [[ -x "$ADB" ]] || die "нет adb ($ADB): задайте ANDROID_HOME или поставьте platform-tools"
  if [[ -z "${DEVICE:-}" ]]; then
    DEVICE="$("$ADB" devices | tr -d '\r' | awk 'NR > 1 && $2 == "device" && $1 !~ /^emulator-/ {print $1}' | head -1)"
  fi
  if [[ -z "$DEVICE" ]]; then
    "$ADB" devices
    die "телефон не найден: включите «Отладка по USB», подключите кабель и подтвердите доступ на телефоне"
  fi
  "$ADB" -s "$DEVICE" reverse tcp:8080 tcp:8080 >/dev/null
  echo "телефон: $DEVICE, adb reverse tcp:8080 → ПК"
}

phone() {
  phone_device
  API_FOR_DEVICE="http://127.0.0.1:8080"
  app
}

# Экономный режим: Gradle (до 2 ГБ) и эмулятор не работают одновременно. APK собирается до запуска
# эмулятора, демоны Gradle/Kotlin останавливаются, затем flutter run ставит готовый APK.
# Hot reload работает; после правок в android/ или pubspec.yaml — снова run.sh lite.
LITE_APK="build/app/outputs/flutter-apk/app-debug.apk"
lite_build() {
  say "Сборка APK до запуска эмулятора (лог: tmp/run/apk.log, несколько минут)"
  (cd "$ROOT/mobile" && flutter pub get >/dev/null &&
    flutter build apk --debug --dart-define=API_BASE_URL="$API_FOR_DEVICE") >"$LOG/apk.log" 2>&1 ||
    { tail -30 "$LOG/apk.log"; die "сборка APK не удалась"; }
  say "Остановка Gradle и Kotlin daemon — память под эмулятор"
  (cd "$ROOT/mobile/android" && ./gradlew --stop) >/dev/null 2>&1 || true
}

# Профиль microinvest_lite создаётся из уже скачанного образа android-35 (без новых загрузок).
lite_avd() {
  local cfg="$HOME/.android/avd/$AVD.avd/config.ini"
  [[ -f "$cfg" ]] && return 0
  say "Создание лёгкого эмулятора $AVD (480×800, 1,5 ГБ RAM)"
  echo no | "$SDK/cmdline-tools/latest/bin/avdmanager${EXE:+.bat}" create avd -n "$AVD" \
    -k "system-images;android-35;google_apis;x86_64" -d "Nexus S" >/dev/null ||
    die "не удалось создать AVD: нужен образ system-images;android-35;google_apis;x86_64"
  local kv
  for kv in hw.ramSize=1536M vm.heapSize=128M hw.lcd.width=480 hw.lcd.height=800 hw.lcd.density=240 \
    showDeviceFrame=no hw.audioInput=no hw.audioOutput=no hw.camera.back=none hw.camera.front=none \
    hw.gpu.enabled=yes hw.gpu.mode=swiftshader_indirect hw.keyboard=yes disk.dataPartition.size=2G; do
    sed -i "/^${kv%%=*} *=/d" "$cfg"
    echo "$kv" >>"$cfg"
  done
}

lite_app() {
  say "Установка и запуск на $DEVICE (r — hot reload, q — выход)"
  cd "$ROOT/mobile"
  flutter run -d "$DEVICE" --use-application-binary="$LITE_APK" --dart-define=API_BASE_URL="$API_FOR_DEVICE"
}

stop() {
  bash "$ROOT/scripts/local.sh" down all >"$LOG/stop.log" 2>&1 || true
  cat "$LOG/stop.log"
  if [[ -x "$ADB" && -n "$(device_id)" ]]; then
    "$ADB" emu kill >/dev/null 2>&1 && echo "эмулятор остановлен" || true
  fi
}

# Слабый телефон и слабый ПК: без эмулятора. Profile-сборка — машинный код (AOT), как в релизе,
# только для ARM-телефонов (32 и 64 бит), с R8-сжатием; HTTP разрешён лишь для 127.0.0.1 (adb reverse).
# Gradle останавливается сразу после сборки, на ПК остаются только Go API, Rust и PostgreSQL.
LIGHT_ABIS="android-arm,android-arm64"
light_apk() {
  local api="${1:-http://127.0.0.1:8080}"
  say "Лёгкая сборка APK (profile, ARM, лог: tmp/run/apk-light.log, несколько минут)"
  (cd "$ROOT/mobile" && flutter pub get >/dev/null &&
    flutter build apk --profile --split-per-abi --target-platform "$LIGHT_ABIS" \
      --dart-define=API_BASE_URL="$api") >"$LOG/apk-light.log" 2>&1 ||
    { tail -30 "$LOG/apk-light.log"; die "сборка APK не удалась"; }
  (cd "$ROOT/mobile/android" && ./gradlew --stop) >/dev/null 2>&1 || true
  ls -l "$ROOT"/mobile/build/app/outputs/flutter-apk/app-*-profile.apk | awk '{printf "  %s  %.1f МБ\n", $NF, $5/1048576}'
}

phone_lite() {
  phone_device
  light_apk "http://127.0.0.1:8080"
  local abi apk
  abi="$("$ADB" -s "$DEVICE" shell getprop ro.product.cpu.abi | tr -d '\r')"
  case "$abi" in
    arm64*) apk="app-arm64-v8a-profile.apk" ;;
    armeabi*) apk="app-armeabi-v7a-profile.apk" ;;
    *) die "процессор телефона $abi не ARM — используйте bash run.sh phone" ;;
  esac
  say "Установка $apk на $DEVICE ($abi)"
  "$ADB" -s "$DEVICE" install -r "$ROOT/mobile/build/app/outputs/flutter-apk/$apk" >/dev/null
  "$ADB" -s "$DEVICE" shell monkey -p edu.microinvest.microinvest_edu -c android.intent.category.LAUNCHER 1 >/dev/null 2>&1
  echo "приложение запущено; стенд работает, остановка — bash run.sh stop"
}

case "${1:-start}" in
  start) backend; emulator_up; app ;;
  backend) backend ;;
  phone) backend; phone ;;
  phone-lite) backend; phone_lite ;;
  apk-light) light_apk "${API_BASE_URL:-http://127.0.0.1:8080}" ;;
  lite)
    AVD="${AVD_LITE:-microinvest_lite}"
    EMU_FLAGS="-memory 1536 -gpu swiftshader_indirect -no-snapshot-load"
    backend; lite_build; lite_avd; emulator_up; lite_app ;;
  ui-test) backend; emulator_up; ui_test ;;
  stop) stop ;;
  status)
    bash "$ROOT/scripts/local.sh" status
    [[ -x "$ADB" ]] && "$ADB" devices | tr -d '\r' | sed -n '2,$p' ;;
  *) sed -n '2,23p' "$0"; exit 1 ;;
esac
