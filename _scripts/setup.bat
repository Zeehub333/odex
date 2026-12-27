@echo off
setlocal
cd /d "%~dp0\.."
set "PATH=%ProgramFiles%\Go\bin;%PATH%"
set "NO_PATH=0"
set "DRY_RUN=0"
for %%A in (%*) do (
  if /I "%%~A"=="--no-path" set "NO_PATH=1"
  if /I "%%~A"=="--dry-run" set "DRY_RUN=1"
)
if "%DRY_RUN%"=="1" (
  echo DRY-RUN: OSM would be built at %LOCALAPPDATA%\odex\bin\osm.exe
  echo DRY-RUN: User PATH would include %LOCALAPPDATA%\odex\bin
  exit /b 0
)
call "%~dp0install-go.bat"
if errorlevel 1 exit /b %errorlevel%
call "%~dp0install-npm.bat"
if errorlevel 1 exit /b %errorlevel%
if not exist ".rex" mkdir ".rex"
go -C core mod tidy
call npm install --prefix shell
call npm install --prefix packages\uisdk
call npm run build --prefix packages\uisdk
set "OSM_BIN_DIR=%LOCALAPPDATA%\odex\bin"
if not exist "%OSM_BIN_DIR%" mkdir "%OSM_BIN_DIR%"
go -C core build -o "%OSM_BIN_DIR%\osm.exe" ./osm
if errorlevel 1 exit /b %errorlevel%

if "%NO_PATH%"=="0" (
  powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0setup.ps1"
  set "PATH=%OSM_BIN_DIR%;%PATH%"
  set "PATH=%OSM_BIN_DIR%;%PATH%"
)

if "%NO_PATH%"=="1" (
  echo OSM prepared at %OSM_BIN_DIR%\osm.exe
  exit /b 0
)

where osm.exe >nul 2>&1
if errorlevel 1 (
  echo OSM-E022: OSM is built but a new terminal may be required.
  exit /b 1
)
osm.exe --version
echo REX setup completed
