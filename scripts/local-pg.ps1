# Локальный одноразовый PostgreSQL для Windows без Docker (только тесты/разработка).
# Кластер слушает только 127.0.0.1, порт 5433 (5432 оставлен под Compose), auth=trust только для localhost.
#
#   powershell -File scripts/local-pg.ps1 init      # создать кластер (удаляет прежний тестовый кластер!)
#   powershell -File scripts/local-pg.ps1 start
#   powershell -File scripts/local-pg.ps1 reset-db  # пересоздать БД microinvest_test + миграции + seed + проверки
#   powershell -File scripts/local-pg.ps1 stop
#
# Переменные: PG_HOME (по умолчанию C:\dev\pgsql), PG_TEST_DATA (C:\dev\pgdata-test), PG_TEST_PORT (5433).
param([Parameter(Mandatory = $true)][ValidateSet('init', 'start', 'stop', 'status', 'reset-db')][string]$Command)

$ErrorActionPreference = 'Stop'
$pgHome = if ($env:PG_HOME) { $env:PG_HOME } else { 'C:\dev\pgsql' }
$data = if ($env:PG_TEST_DATA) { $env:PG_TEST_DATA } else { 'C:\dev\pgdata-test' }
$port = if ($env:PG_TEST_PORT) { $env:PG_TEST_PORT } else { '5433' }
$dbName = 'microinvest_test'
$bin = Join-Path $pgHome 'bin'
$repo = Split-Path -Parent $PSScriptRoot

function Invoke-Psql([string[]]$PsqlArgs) {
    & (Join-Path $bin 'psql.exe') -h 127.0.0.1 -p $port -U postgres -v ON_ERROR_STOP=1 -q @PsqlArgs
    if ($LASTEXITCODE -ne 0) { throw "psql failed ($LASTEXITCODE): $PsqlArgs" }
}

switch ($Command) {
    'init' {
        if ($data -notmatch 'test') { throw "Refusing to (re)initialize non-test data directory: $data" }
        if (Test-Path $data) {
            & (Join-Path $bin 'pg_ctl.exe') -D $data stop -m fast 2>$null | Out-Null
            Remove-Item -Recurse -Force $data
        }
        & (Join-Path $bin 'initdb.exe') -D $data -U postgres --auth=trust --encoding=UTF8 --locale=C | Out-Null
        Add-Content (Join-Path $data 'postgresql.conf') "`nlisten_addresses = '127.0.0.1'`nport = $port`n"
        Write-Output "initialized $data (port $port)"
    }
    'start' {
        # Start-Process: pg_ctl не должен держать stdout текущей консоли
        Start-Process -FilePath (Join-Path $bin 'pg_ctl.exe') -ArgumentList @('-D', "`"$data`"", '-l', "`"$data\server.log`"", 'start') -NoNewWindow -Wait:$false
        for ($i = 0; $i -lt 30; $i++) {
            & (Join-Path $bin 'pg_isready.exe') -h 127.0.0.1 -p $port | Out-Null
            if ($LASTEXITCODE -eq 0) { Write-Output "postgres ready on 127.0.0.1:$port"; return }
            Start-Sleep -Milliseconds 500
        }
        throw 'postgres did not become ready'
    }
    'stop' { & (Join-Path $bin 'pg_ctl.exe') -D $data stop -m fast }
    'status' { & (Join-Path $bin 'pg_isready.exe') -h 127.0.0.1 -p $port }
    'reset-db' {
        if ($dbName -notlike '*_test') { throw 'reset-db is allowed only for *_test databases' }
        Invoke-Psql @('-d', 'postgres', '-c', "DROP DATABASE IF EXISTS $dbName WITH (FORCE)", '-c', "CREATE DATABASE $dbName")
        Invoke-Psql @('-d', $dbName, '-f', (Join-Path $repo 'db\migrations\000001_init.up.sql'))
        Get-ChildItem (Join-Path $repo 'db\seeds') -Filter *.sql | Sort-Object Name | ForEach-Object { Invoke-Psql @('-d', $dbName, '-f', $_.FullName) }
        Invoke-Psql @('-d', $dbName, '-tA', '-f', (Join-Path $repo 'db\scripts\assert_seed.sql'))
        Invoke-Psql @('-d', $dbName, '-tA', '-f', (Join-Path $repo 'db\scripts\assert_constraints.sql'))
        Write-Output "TEST_DATABASE_URL=postgres://postgres@127.0.0.1:$port/${dbName}?sslmode=disable"
    }
}
