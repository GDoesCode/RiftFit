@echo off
setlocal EnableDelayedExpansion
REM ============================================================
REM  RiftFit - build the Go APIs for Linux and copy them to the homeserver
REM
REM  Usage:  deploy_api.bat [db ^| riot ^| both]     (default: both)
REM
REM  Before running this, start the matching watcher on the server:
REM      ./new_service_file_db.sh      and/or   ./new_service_file_riot.sh
REM  The watcher sees the new file land, does chmod +x and restarts the
REM  systemd service. This script builds, copies and prints the status.
REM
REM  Needs Go (https://go.dev/dl) and the Windows "OpenSSH Client" feature.
REM ============================================================

REM ---- Configuration -----------------------------------------
set "SERVER_USER=justg"
set "SERVER_HOST=homeserver"
set "REMOTE_DIR=/home/justg/projects/rift_fit/backend/api"
set "DB_BIN=rift_fit_backend_database_api"
set "RIOT_BIN=rift_fit_backend_riot_api"
REM ------------------------------------------------------------

set "ROOT=%~dp0"
set "BUILD_DIR=%ROOT%build"

set "TARGET=%~1"
if "%TARGET%"=="" set "TARGET=both"
if /I not "%TARGET%"=="db" if /I not "%TARGET%"=="riot" if /I not "%TARGET%"=="both" (
    echo Unknown option "%TARGET%". Use: db, riot or both.
    exit /b 1
)

where go >nul 2>nul || (
    echo go not found. Install Go from https://go.dev/dl and open a new terminal.
    exit /b 1
)
where scp >nul 2>nul || (
    echo scp not found. Install the Windows "OpenSSH Client" optional feature.
    exit /b 1
)

REM Cross-compile for the Linux server. CGO off gives a static binary that
REM doesn't depend on the server's C libraries.
set "GOOS=linux"
set "GOARCH=amd64"
set "CGO_ENABLED=0"
if not exist "%BUILD_DIR%" mkdir "%BUILD_DIR%"

set "FILES="
set "SERVICES="
if /I not "%TARGET%"=="riot" call :build database_api "%DB_BIN%" || exit /b 1
if /I not "%TARGET%"=="db"   call :build riot_api     "%RIOT_BIN%" || exit /b 1

echo.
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

REM :build <source folder> <binary name>
:build
echo Building %~2 from %~1 ...
pushd "%ROOT%%~1"
go build -trimpath -o "%BUILD_DIR%\%~2" .
set "ERR=!errorlevel!"
popd
if not "!ERR!"=="0" (
    echo Build of %~2 FAILED.
    exit /b 1
)
set "FILES=!FILES! "%BUILD_DIR%\%~2""
set "SERVICES=!SERVICES! %~2.service"
exit /b 0
