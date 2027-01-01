@echo off
rem Tao dist\L4D2Launcher.exe. Can Go 1.26 tro len (https://go.dev/dl/).
setlocal
cd /d "%~dp0"

where go >nul 2>nul || (echo Chua cai Go. Tai tai https://go.dev/dl/ & exit /b 1)

if exist "..\scripts\setup_sourcemod.sh" (
  copy /y "..\scripts\*.sh" "internal\app\payload\scripts\" >nul || exit /b 1
)

go vet ./... || exit /b 1
go test ./... || exit /b 1
if not exist dist mkdir dist
go build -trimpath -ldflags "-H windowsgui -s -w" -o "dist\L4D2Launcher.exe" . || exit /b 1
echo.
echo Xong: %CD%\dist\L4D2Launcher.exe
