@echo off
setlocal
cd /d "%~dp0\.."

where go >nul 2>&1
if errorlevel 1 (
  echo Go is required.
  exit /b 1
)

set "BIN_DIR=%TEMP%\odex-setup-build"
if exist "%BIN_DIR%" rmdir /s /q "%BIN_DIR%"
mkdir "%BIN_DIR%"

pushd core
go build -ldflags "-s -w" -o "%BIN_DIR%\osm.exe" ./osm
set "BUILD_ERROR=%errorlevel%"
popd
if not "%BUILD_ERROR%"=="0" (
  echo Failed to build osm.exe.
  exit /b %BUILD_ERROR%
)

copy /y "%BIN_DIR%\osm.exe" "%~dp0..\osm.exe" >nul

set "ISCC="
where ISCC.exe >nul 2>&1
if not errorlevel 1 set "ISCC=ISCC.exe"
if "%ISCC%"=="" if exist "%ProgramFiles(x86)%\Inno Setup 6\ISCC.exe" set "ISCC=%ProgramFiles(x86)%\Inno Setup 6\ISCC.exe"
if "%ISCC%"=="" if exist "%ProgramFiles%\Inno Setup 6\ISCC.exe" set "ISCC=%ProgramFiles%\Inno Setup 6\ISCC.exe"
if "%ISCC%"=="" if exist "%LOCALAPPDATA%\Programs\Inno Setup 6\ISCC.exe" set "ISCC=%LOCALAPPDATA%\Programs\Inno Setup 6\ISCC.exe"
if "%ISCC%"=="" (
  echo Inno Setup 6 is required.
  where winget >nul 2>&1
  if not errorlevel 1 (
    winget install --exact --id JRSoftware.InnoSetup --accept-package-agreements --accept-source-agreements
    set "ISCC=%ProgramFiles(x86)%\Inno Setup 6\ISCC.exe"
  )
  if not exist "%ISCC%" (
    echo Inno Setup compiler was not found after installation.
    exit /b 2
  )
  exit /b 2
)

"%ISCC%" /DSourcePath="%~dp0" "%~dp0osm-setup.iss"
if errorlevel 1 exit /b %errorlevel%

echo Inno Setup installer built:
echo %~dp0dist\osm-setup.exe
copy /y "%~dp0dist\osm-setup.exe" "%~dp0..\osm-inno-setup.exe" >nul
