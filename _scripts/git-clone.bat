@echo off
setlocal

set "REPO_URL=https://github.com/Zeehub333/odex.git"
if not "%~1"=="" set "REPO_URL=%~1"
set "TARGET_DIR=%~2"
if "%TARGET_DIR%"=="" set "TARGET_DIR=%CD%\odex"

if exist "%TARGET_DIR%" (
  echo Target already exists: %TARGET_DIR%
  exit /b 1
)

echo Cloning %REPO_URL%...
git clone "%REPO_URL%" "%TARGET_DIR%"
if errorlevel 1 (
  echo Clone failed.
  exit /b 1
)
echo Clone completed: %TARGET_DIR%
