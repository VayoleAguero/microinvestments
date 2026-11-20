@echo off
rem MicroInvest Edu - ekonomnyj zapusk na Windows (~1.5 GB pod Android). Tolko cmd, Git Bash ne nuzhen.
rem   run-lite.cmd           - stend (shlyuz + 4 mikroservisa Go + Rust) + sborka APK + malenkij emulyator + prilozhenie
rem   run-lite.cmd backend   - tolko stend: http://127.0.0.1:8080
rem   run-lite.cmd stop      - ostanovit Go-servisy, Rust i emulyator (dannye v PostgreSQL sohranyayutsya)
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
rem Go-chast (E9): shlyuz gateway (8080) i 4 mikroservisa (8091-8094), sm. scripts/local.sh.
set "GO_BIN=%ROOT%\services\api-go\bin"
set "GO_SERVICES=auth-service portfolio-service projection-service learning-service gateway"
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
  echo run-lite: net .env - skopirujte .env.example v .env i zadajte klyuchi JWT (go run ./cmd/jwtkeygen) i parol BD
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
call :kill_all

echo == Sborka Go-servisov i Rust (log: tmp\run\build.log)
type nul >"%LOG%\build.log"
pushd "%ROOT%\services\api-go"
set "RC=0"
for %%S in (%GO_SERVICES%) do (
  go build -trimpath -o bin\%%S.exe ./cmd/%%S >>"%LOG%\build.log" 2>&1 || set "RC=1"
)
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

if not defined AUTH_SERVICE_KEY (
  echo run-lite: v .env net AUTH_SERVICE_KEY i drugih klyuchej E9 - sm. .env.example
  exit /b 1
)
echo == Zapusk mikroservisov Go (logi: tmp\local\main-*-service*.log)
call :spawn_svc auth-service 8091 "%AUTH_SERVICE_KEY%" || exit /b 1
call :spawn_svc portfolio-service 8092 "%PORTFOLIO_SERVICE_KEY%" || exit /b 1
call :spawn_svc projection-service 8093 "%PROJECTION_SERVICE_KEY%" || exit /b 1
call :spawn_svc learning-service 8094 "%LEARNING_SERVICE_KEY%" || exit /b 1

echo == Zapusk shlyuza gateway (log: tmp\local\main-gateway*.log)
rem Shlyuzu ne nuzhny BD i zakrytyj klyuch JWT - tolko JWT_PUBLIC_KEY i klyuchi servisov.
set "JWT_PRIVATE_KEY="
set "DATABASE_URL="
set "API_ADDR=127.0.0.1:8080"
set "AUTH_SERVICE_URL=http://127.0.0.1:8091"
set "PORTFOLIO_SERVICE_URL=http://127.0.0.1:8092"
set "PROJECTION_SERVICE_URL=http://127.0.0.1:8093"
set "LEARNING_SERVICE_URL=http://127.0.0.1:8094"
call :spawn "%GO_BIN%\gateway.exe" "%SVCLOG%\main-gateway" || exit /b 1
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

rem Mikroservis Go: %1 - imya, %2 - port, %3 - klyuch podpisi shlyuza (INTERNAL_AUTH_KEY).
:spawn_svc
setlocal
set "API_ADDR=127.0.0.1:%~2"
set "INTERNAL_AUTH_KEY=%~3"
rem E9: zakrytyj klyuch JWT - tolko u auth-service, ostalnye poluchayut lish JWT_PUBLIC_KEY.
if /i not "%~1"=="auth-service" set "JWT_PRIVATE_KEY="
call :spawn "%GO_BIN%\%~1.exe" "%SVCLOG%\main-%~1"
set "RC=%ERRORLEVEL%"
endlocal & exit /b %RC%

:kill_all
for %%P in (8080 8081 8091 8092 8093 8094) do call :kill_port %%P
exit /b 0

:kill_port
for /f "tokens=5" %%P in ('netstat -ano ^| findstr /r /c:"127.0.0.1:%1 .*LISTENING"') do taskkill /F /PID %%P >nul 2>&1
exit /b 0

rem ---------------------------------------------------------------- Android
:apk
set "APK_RETRY="
:apk_build
echo == Sborka APK do zapuska emulyatora (log: tmp\run\apk.log, neskolko minut)
pushd "%ROOT%\mobile"
call flutter pub get >"%LOG%\apk.log" 2>&1
call flutter build apk --debug "--dart-define=API_BASE_URL=%API_FOR_DEVICE%" >>"%LOG%\apk.log" 2>&1
set "RC=%ERRORLEVEL%"
popd
call :gradle_stop
rem Prervannaya ranee sborka (nehvatka pamyati) portit kesh Gradle: "immutable workspace ... modified".
rem Udalyaem povrezhdennye zapisi kesha i sobiraem odin raz zanovo.
if not "%RC%"=="0" if not defined APK_RETRY findstr /c:"immutable workspace" "%LOG%\apk.log" >nul && (
  set "APK_RETRY=1"
  call :gradle_heal
  goto :apk_build
)
if not "%RC%"=="0" (
  powershell -NoProfile -Command "Get-Content -Tail 30 (Join-Path $env:LOG 'apk.log')"
  echo run-lite: sborka APK ne udalas - polnyj log tmp\run\apk.log
  exit /b 1
)
exit /b 0

:gradle_stop
echo == Ostanovka Gradle i Kotlin daemon - pamyat pod emulyator
pushd "%ROOT%\mobile\android"
call gradlew.bat --stop >nul 2>&1
popd
exit /b 0

rem Tolko papki vida ~\.gradle\caches\*\transforms\<hash> iz loga; \\?\ - dlya putej dlinnee 260 simvolov.
:gradle_heal
echo == Kesh Gradle povrezhden - udalyaem povrezhdennye zapisi i sobiraem zanovo
for /f "usebackq delims=" %%W in (`powershell -NoProfile -Command "Select-String -Path (Join-Path $env:LOG 'apk.log') -Pattern 'immutable workspace ''([^'']+)''' | ForEach-Object { Split-Path $_.Matches[0].Groups[1].Value } | Where-Object { $_ -like '*\.gradle\caches\*\transforms\*' } | Sort-Object -Unique"`) do (
  echo    %%W
  rd /s /q "\\?\%%W" 2>nul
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
rem Vyvod adb soderzhit \r - proveryaem cherez findstr, a ne cherez peremennuyu.
"%ADB%" shell getprop sys.boot_completed 2>nul | findstr /b "1" >nul && goto :booted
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
for /f "tokens=1" %%A in ('call "%ADB%" devices ^| findstr /r /c:"^emulator-[0-9]*.device"') do set "DEVICE=%%A"
exit /b 0

:app
echo == Ustanovka i zapusk na %DEVICE% (r - hot reload, q - vyhod)
pushd "%ROOT%\mobile"
call flutter run -d %DEVICE% "--use-application-binary=%APK%" "--dart-define=API_BASE_URL=%API_FOR_DEVICE%"
popd
exit /b 0

rem ---------------------------------------------------------------- stop
:stop
call :kill_all
echo run-lite: Go-servisy i Rust ostanovleny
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
