@echo off
setlocal
cd /d "%~dp0\.."

where go >nul 2>&1
if errorlevel 1 (
  echo Go is required.
  exit /b 1
)

set "OUTPUT=%~dp0osm-setup.exe"
pushd "%~dp0..\core"
go build -ldflags "-s -w" -o "%OUTPUT%" ./cmd/osm-setup
set "BUILD_ERROR=%errorlevel%"
popd
if not "%BUILD_ERROR%"=="0" (
  echo Failed to build osm-setup.exe.
  exit /b %BUILD_ERROR%
)

copy /y "%OUTPUT%" "%~dp0..\osm-setup.exe" >nul
echo Built %OUTPUT%
