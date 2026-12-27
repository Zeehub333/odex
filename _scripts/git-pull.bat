@echo off
setlocal
cd /d "%~dp0.."

echo Pulling origin/main...
git fetch origin
git pull --ff-only origin main
if errorlevel 1 (
  echo Pull failed.
  exit /b 1
)
echo Pull completed.
