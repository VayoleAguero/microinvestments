@echo off
rem MicroInvest Edu - ekonomnyj zapusk na Windows (~1.5 GB pod Android). Tolko cmd, Git Bash ne nuzhen.
rem   run-lite.cmd           - stend (Go API + Rust) + sborka APK + malenkij emulyator + prilozhenie
rem   run-lite.cmd backend   - tolko stend: http://127.0.0.1:8080
rem   run-lite.cmd stop      - ostanovit Go API, Rust i emulyator (dannye v PostgreSQL sohranyayutsya)
rem
rem Ekonomiya pamyati: APK sobiraetsya DO zapuska emulyatora, potom Gradle ostanavlivaetsya;
rem emulyator microinvest_lite - 480x800, 1.5 GB RAM (sozdaetsya sam iz uzhe skachannogo obraza android-35).
rem Odin raz pered pervym zapuskom: .env i roli BD (README, razdel "Zapusk bez Docker").
rem Nuzhny v PATH: go, cargo, flutter. PostgreSQL 16 - sluzhba na 127.0.0.1:5432.
setlocal EnableExtensions DisableDelayedExpansion
chcp 65001 >nul
cd /d "%~dp0"
set "ROOT=%CD%"
set "LOG=%ROOT%\tmp\run"
set "SVCLOG=%ROOT%\tmp\local"
if not exist "%LOG%" mkdir "%LOG%"
if not exist "%SVCLOG%" mkdir "%SVCLOG%"

if defined ANDROID_HOME (set "SDK=%ANDROID_HOME%") else set "SDK=%LOCALAPPDATA%\Android\Sdk"
set "ADB=%SDK%\platform-tools\adb.exe"
set "EMULATOR=%SDK%\emulator\emulator.exe"
set "AVDMANAGER=%SDK%\cmdline-tools\latest\bin\avdmanager.bat"
if not defined AVD set "AVD=microinvest_lite"
set "AVD_DIR=%USERPROFILE%\.android\avd\%AVD%.avd"
if not defined PG_BIN set "PG_BIN=%ProgramFiles%\PostgreSQL\16\bin"
set "PSQL=%PG_BIN%\psql.exe"
set "MIGRATE=%USERPROFILE%\go\bin\migrate.exe"
if not exist "%MIGRATE%" for /f "delims=" %%M in ('where migrate.exe 2^>nul') do set "MIGRATE=%%M"
set "API_BIN=%ROOT%\services\api-go\bin\api.exe"
set "CALC_BIN=%ROOT%\services\calculation-rust\target\release\calculation-rust.exe"
rem Emulyator vidit loopback PK kak 10.0.2.2; stend slushaet tolko 127.0.0.1.
set "API_FOR_DEVICE=http://10.0.2.2:8080"
set "APK=%ROOT%\mobile\build\app\outputs\flutter-apk\app-debug.apk"

if /i "%~1"=="stop" goto :stop
if /i "%~1"=="backend" (
  call :backend || goto :fail
  goto :end
)
if not "%~1"=="" (
  echo Ispolzovanie: run-lite.cmd [backend^|stop]
  exit /b 1
)

call :backend || goto :fail
call :apk || goto :fail
call :avd || goto :fail
call :emulator || goto :fail
call :app
goto :end

rem ---------------------------------------------------------------- stend
:backend
call :ready_once && (
  echo == Stend uzhe rabotaet: http://127.0.0.1:8080
  exit /b 0
)
if not exist "%ROOT%\.env" (
  echo run-lite: net .env - skopirujte .env.example v .env i zadajte JWT_SECRET i parol BD
  exit /b 1
)
if not exist "%PSQL%" (
  echo run-lite: net psql: %PSQL% - zadajte PG_BIN
  exit /b 1
)
if not exist "%MIGRATE%" (
  echo run-lite: net migrate: go install -tags postgres github.com/golang-migrate/migrate/v4/cmd/migrate@v4.18.3
  exit /b 1
)
call :kill_port 8080
call :kill_port 8081

echo == Sborka Go API i Rust (log: tmp\run\build.log)
pushd "%ROOT%\services\api-go"
go build -trimpath -o bin\api.exe ./cmd/api >"%LOG%\build.log" 2>&1
set "RC=%ERRORLEVEL%"
popd
if not "%RC%"=="0" goto :build_failed
pushd "%ROOT%\services\calculation-rust"
cargo build --release --locked >>"%LOG%\build.log" 2>&1
set "RC=%ERRORLEVEL%"
popd
if not "%RC%"=="0" goto :build_failed

rem Rust zapuskaetsya DO chteniya .env: v ego okruzhenii net sekretov i DSN (Rust - bez BD i tokenov).
echo == Zapusk Rust (log: tmp\local\main-calculation-rust*.log)
setlocal
set "CALC_BIND_ADDR=127.0.0.1:8081"
set "RUST_LOG=info"
call :spawn "%CALC_BIN%" "%SVCLOG%\main-calculation-rust" || exit /b 1
endlocal

setlocal
for /f "usebackq eol=# tokens=1,* delims==" %%A in ("%ROOT%\.env") do set "%%A=%%B"
set "DSN=postgres://%POSTGRES_USER%:%POSTGRES_PASSWORD%@127.0.0.1:5432/%POSTGRES_DB%?sslmode=disable"
rem Adresa iz .env rasschitany na Compose - zamenyaem na loopback.
set "API_ADDR=127.0.0.1:8080"
set "DATABASE_URL=%DSN%"
set "CALCULATION_URL=http://127.0.0.1:8081"
set "CALC_BIND_ADDR="

echo == Migracii i seed
"%MIGRATE%" -path "%ROOT:\=/%/db/migrations" -database "%DSN%" up || exit /b 1
for %%F in ("%ROOT%\db\seeds\*.sql") do (
  "%PSQL%" -v ON_ERROR_STOP=1 -q -f "%%F" -d "%DSN%" || exit /b 1
)
"%PSQL%" -v ON_ERROR_STOP=1 -q -f "%ROOT%\db\scripts\assert_seed.sql" -d "%DSN%" || exit /b 1

echo == Zapusk Go API (log: tmp\local\main-api-go*.log)
call :spawn "%API_BIN%" "%SVCLOG%\main-api-go" || exit /b 1
endlocal

set /a WAITED=0
:wait_ready
call :ready_once && (
  echo == Stend gotov: http://127.0.0.1:8080
  exit /b 0
)
set /a WAITED+=1
if %WAITED% geq 40 (
  echo run-lite: /readyz ne gotov za 40 s - sm. tmp\local\main-*.log
  type "%LOG%\readyz.txt" 2>nul
  exit /b 1
)
ping -n 2 127.0.0.1 >nul
goto :wait_ready

:build_failed
powershell -NoProfile -Command "Get-Content -Tail 30 (Join-Path $env:LOG 'build.log')"
echo run-lite: sborka ne udalas - polnyj log tmp\run\build.log
exit /b 1

rem Gotov li stend: v /readyz i postgres, i calculation "up".
:ready_once
curl.exe -s -m 2 http://127.0.0.1:8080/readyz >"%LOG%\readyz.txt" 2>nul || exit /b 1
findstr /r /c:"postgres.:.up" "%LOG%\readyz.txt" >nul || exit /b 1
findstr /r /c:"calculation.:.up" "%LOG%\readyz.txt" >nul || exit /b 1
exit /b 0

rem Fonovyj process bez okna, zhivet posle zakrytiya etogo okna. %1 - exe, %2 - prefiks loga.
:spawn
set "SPAWN_EXE=%~1"
set "SPAWN_LOG=%~2"
powershell -NoProfile -Command "Start-Process -WindowStyle Hidden -FilePath $env:SPAWN_EXE -RedirectStandardOutput ($env:SPAWN_LOG+'.log') -RedirectStandardError ($env:SPAWN_LOG+'.err.log')" || (
  echo run-lite: ne udalos zapustit %~1
  exit /b 1
)
exit /b 0

:kill_port
for /f "tokens=5" %%P in ('netstat -ano ^| findstr /r /c:"127.0.0.1:%1 .*LISTENING"') do taskkill /F /PID %%P >nul 2>&1
exit /b 0

rem ---------------------------------------------------------------- Android
:apk
echo == Sborka APK do zapuska emulyatora (log: tmp\run\apk.log, neskolko minut)
pushd "%ROOT%\mobile"
call flutter pub get >"%LOG%\apk.log" 2>&1
call flutter build apk --debug "--dart-define=API_BASE_URL=%API_FOR_DEVICE%" >>"%LOG%\apk.log" 2>&1
set "RC=%ERRORLEVEL%"
echo == Ostanovka Gradle i Kotlin daemon - pamyat pod emulyator
pushd android
call gradlew.bat --stop >nul 2>&1
popd
popd
if not "%RC%"=="0" (
  powershell -NoProfile -Command "Get-Content -Tail 30 (Join-Path $env:LOG 'apk.log')"
  echo run-lite: sborka APK ne udalas - polnyj log tmp\run\apk.log
  exit /b 1
)
exit /b 0

:avd
if exist "%AVD_DIR%\config.ini" exit /b 0
if not exist "%AVDMANAGER%" (
  echo run-lite: net avdmanager: %AVDMANAGER%
  exit /b 1
)
echo == Sozdanie legkogo emulyatora %AVD% (480x800, 1.5 GB RAM)
echo no| "%AVDMANAGER%" create avd -n %AVD% -k "system-images;android-35;google_apis;x86_64" -d "Nexus S" >nul || (
  echo run-lite: nuzhen obraz system-images;android-35;google_apis;x86_64
  exit /b 1
)
powershell -NoProfile -Command "$f = Join-Path $env:AVD_DIR 'config.ini'; $s = [ordered]@{'hw.ramSize'='1536M';'vm.heapSize'='128M';'hw.lcd.width'='480';'hw.lcd.height'='800';'hw.lcd.density'='240';'showDeviceFrame'='no';'hw.audioInput'='no';'hw.audioOutput'='no';'hw.camera.back'='none';'hw.camera.front'='none';'hw.gpu.enabled'='yes';'hw.gpu.mode'='swiftshader_indirect';'hw.keyboard'='yes';'disk.dataPartition.size'='2G'}; $l = @(Get-Content $f | Where-Object { -not $s.Contains(($_ -split '=')[0].Trim()) }); foreach ($k in $s.Keys) { $l += $k + '=' + $s[$k] }; Set-Content -Path $f -Value $l -Encoding ascii" || exit /b 1
exit /b 0

:emulator
if not exist "%ADB%" (
  echo run-lite: net adb: %ADB% - zadajte ANDROID_HOME
  exit /b 1
)
if defined DEVICE exit /b 0
call :find_emulator
if not defined DEVICE (
  echo == Zapusk emulyatora %AVD%
  start "MicroInvest emulator" /min "%EMULATOR%" -avd %AVD% -memory 1536 -gpu swiftshader_indirect -no-snapshot-load -no-snapshot-save -no-audio -no-boot-anim
  "%ADB%" wait-for-device
)
echo == Ozhidanie zagruzki Android (pervyj raz 2-3 minuty)
set /a WAITED=0
:wait_boot
set "BOOT="
for /f %%B in ('call "%ADB%" shell getprop sys.boot_completed 2^>nul') do set "BOOT=%%B"
if defined BOOT if "%BOOT:~0,1%"=="1" goto :booted
set /a WAITED+=1
if %WAITED% geq 120 (
  echo run-lite: emulyator ne zagruzilsya za 4 minuty
  exit /b 1
)
ping -n 3 127.0.0.1 >nul
goto :wait_boot
:booted
call :find_emulator
echo ustrojstvo: %DEVICE%
exit /b 0

:find_emulator
for /f "tokens=1,2" %%A in ('call "%ADB%" devices') do (
  if "%%B"=="device" echo %%A| findstr /b "emulator-" >nul && set "DEVICE=%%A"
)
exit /b 0

:app
echo == Ustanovka i zapusk na %DEVICE% (r - hot reload, q - vyhod)
pushd "%ROOT%\mobile"
call flutter run -d %DEVICE% "--use-application-binary=%APK%" "--dart-define=API_BASE_URL=%API_FOR_DEVICE%"
popd
exit /b 0

rem ---------------------------------------------------------------- stop
:stop
call :kill_port 8080
call :kill_port 8081
echo run-lite: Go API i Rust ostanovleny
if exist "%ADB%" "%ADB%" emu kill >nul 2>&1 && echo run-lite: emulyator ostanovlen
goto :end

:fail
echo.
echo run-lite: zapusk prervan, sm. soobshcheniya vyshe
set "CODE=1"

:end
rem Pri zapuske dvojnym shelchkom okno ne zakryvaetsya srazu.
echo %CMDCMDLINE% | "%SystemRoot%\System32\find.exe" /i "%~nx0" >nul && pause
if defined CODE exit /b %CODE%
exit /b 0
