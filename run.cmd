@echo off
rem MicroInvest Edu - zapusk na Windows bez Docker. Obertka nad run.sh (nuzhen Git for Windows).
rem   run.cmd            - stend + emulyator + prilozhenie (mozhno zapustit dvojnym shelchkom)
rem   run.cmd phone      - stend + prilozhenie na realnom Android-telefone po USB (bez emulyatora)
rem   run.cmd lite       - ekonomnyj rezhim (~1.5 GB): sborka APK, zatem malenkij emulyator microinvest_lite
rem   run.cmd backend   - tolko Go API + Rust, http://127.0.0.1:8080
rem   run.cmd ui-test    - avtomaticheskij UI-scenarij na emulyatore + skrinshoty
rem   run.cmd stop       - ostanovit stend i emulyator
rem   run.cmd status
setlocal
chcp 65001 >nul

rem Git Bash, a ne WSL (C:\Windows\System32\bash.exe).
set "GITBASH="
if exist "%ProgramFiles%\Git\bin\bash.exe" set "GITBASH=%ProgramFiles%\Git\bin\bash.exe"
if not defined GITBASH if exist "%LocalAppData%\Programs\Git\bin\bash.exe" set "GITBASH=%LocalAppData%\Programs\Git\bin\bash.exe"
if not defined GITBASH (
  for /f "delims=" %%G in ('where git 2^>nul') do if not defined GITBASH if exist "%%~dpG..\bin\bash.exe" set "GITBASH=%%~dpG..\bin\bash.exe"
)
if not defined GITBASH (
  echo run.cmd: Git Bash ne najden. Ustanovite: winget install Git.Git
  pause
  exit /b 1
)

cd /d "%~dp0"
"%GITBASH%" "%~dp0run.sh" %*
set "CODE=%ERRORLEVEL%"

rem Pri zapuske dvojnym shelchkom okno ne zakryvaetsya srazu - vidno oshibku.
if "%~1"=="" echo %CMDCMDLINE% | "%SystemRoot%\System32\find.exe" /i "%~nx0" >nul && pause
exit /b %CODE%
