@echo off
setlocal EnableDelayedExpansion
REM ============================================================
REM  RiftFit - copy freshly built API binaries to the homeserver
REM
REM  Usage:  deploy_api.bat [db ^| riot ^| both]     (default: both)
REM
REM  Before running this, start the matching watcher on the server:
REM      ./new_service_file_db.sh      and/or   ./new_service_file_riot.sh
REM  The watcher sees the new file land, does chmod +x and restarts the
REM  systemd service. This script only copies the file(s) across and then
REM  prints each service's status.
REM
REM  Binaries must be built for Linux, e.g. in PowerShell:
REM      $env:GOOS="linux"; $env:GOARCH="amd64"; go build -o rift_fitness_tracker_backend_database_api
REM ============================================================

REM ---- Configuration -----------------------------------------
set "SERVER_USER=justg"
set "SERVER_HOST=homeserver"
set "REMOTE_DIR=/home/justg/projects/rift_fitness_tracker/backend/api"
REM Folder holding the built binaries (default: the folder this .bat is in)
set "BUILD_DIR=%~dp0"
set "DB_BIN=rift_fitness_tracker_backend_database_api"
set "RIOT_BIN=rift_fitness_tracker_backend_riot_api"
REM ------------------------------------------------------------

set "TARGET=%~1"
if "%TARGET%"=="" set "TARGET=both"

set "FILES="
set "SERVICES="
if /I "%TARGET%"=="db"   call :add "%DB_BIN%"
if /I "%TARGET%"=="riot" call :add "%RIOT_BIN%"
if /I "%TARGET%"=="both" (
    call :add "%DB_BIN%"
    call :add "%RIOT_BIN%"
)
if not defined FILES (
    echo Unknown option "%TARGET%". Use: db, riot or both.
    exit /b 1
)
if defined MISSING exit /b 1

where scp >nul 2>nul || (
    echo scp not found. Install the Windows "OpenSSH Client" optional feature.
    exit /b 1
)

echo Copying to %SERVER_USER%@%SERVER_HOST%:%REMOTE_DIR% ...
scp %FILES% %SERVER_USER%@%SERVER_HOST%:%REMOTE_DIR%/
if errorlevel 1 (
    echo.
    echo Copy FAILED. Is Tailscale up and can you "ssh %SERVER_USER%@%SERVER_HOST%"?
    exit /b 1
)
echo Copy done.

REM Give the watcher a moment to chmod and restart, then show status
echo Waiting for the service restart...
timeout /t 5 /nobreak >nul
ssh %SERVER_USER%@%SERVER_HOST% "for s in%SERVICES%; do printf '%%s: ' $s; systemctl is-active $s; done"

echo.
echo Deploy finished.
exit /b 0

:add
if not exist "%BUILD_DIR%%~1" (
    echo Missing "%BUILD_DIR%%~1" - build it first.
    set "MISSING=1"
    goto :eof
)
set "FILES=!FILES! "%BUILD_DIR%%~1""
set "SERVICES=!SERVICES! %~1.service"
goto :eof
