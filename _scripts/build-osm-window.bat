@echo off
setlocal
cd /d "%~dp0\.."

where go >nul 2>&1
if errorlevel 1 (
  echo Go is required.
  exit /b 1
)

pushd core
go mod tidy
go build -ldflags "-s -w -H windowsgui" -o "%~dp0osm-window.exe" ./cmd/osm-window
set "BUILD_ERROR=%errorlevel%"
popd
if not "%BUILD_ERROR%"=="0" (
  echo Failed to build osm-window.exe.
  exit /b %BUILD_ERROR%
)
copy /y "%~dp0osm-window.exe" "%~dp0..\osm-window.exe" >nul
echo Built osm-window.exe
