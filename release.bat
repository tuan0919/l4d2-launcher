@echo off
rem Phat hanh ban moi len GitHub. So phien ban lay tu ban dau tien trong internal\app\changelog.json.
rem   release.bat          chi build va kiem tra
rem   release.bat publish  build roi dang len GitHub cho moi nguoi tai
rem So phien ban: major.feature.minor. Tinh nang moi tang so giua, sua nho tang so cuoi.
rem Chi tang major khi chu du an yeu cau.
setlocal
set "VER="
cd /d "%~dp0"
set "REPO=tuan0919/l4d2-launcher"

for /f %%v in ('go run ./cmd/version') do set "VER=%%v"
if not defined VER (echo Khong doc duoc phien ban trong changelog.json & exit /b 1)
echo Phien ban: %VER%

go run github.com/tc-hib/go-winres@v0.3.3 make --arch amd64 || exit /b 1
call "%~dp0build.bat" || exit /b 1
if /i not "%~1"=="publish" exit /b 0

where gh >nul 2>nul || (echo Chua cai GitHub CLI: https://cli.github.com & exit /b 1)
gh release view "v%VER%" -R %REPO% >nul 2>nul && (echo Ban v%VER% da co tren GitHub. Hay them ban moi vao changelog.json & exit /b 1)
gh release create "v%VER%" "dist\L4D2Launcher.exe" "internal\app\changelog.json" -R %REPO% --title "v%VER%" --notes "Xem changelog.json" --latest || exit /b 1
echo Da dang v%VER%.
