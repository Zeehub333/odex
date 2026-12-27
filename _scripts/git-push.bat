@echo off
setlocal
cd /d "%~dp0.."

git rev-parse --is-inside-work-tree >nul 2>&1
if errorlevel 1 (
  echo Git repository not found.
  exit /b 1
)

git remote get-url origin >nul 2>&1
if errorlevel 1 (
  echo Git remote "origin" is not configured.
  exit /b 1
)

set "COMMIT_MESSAGE=%~1"
if "%COMMIT_MESSAGE%"=="" set "COMMIT_MESSAGE=chore: update project files"

git add -A

git diff --cached --quiet
if not errorlevel 1 (
  echo No staged changes.
) else (
  git commit -m "%COMMIT_MESSAGE%"
  if errorlevel 1 (
    echo Commit failed.
    exit /b 1
  )
)

for /f "delims=" %%B in ('git branch --show-current') do set "BRANCH=%%B"
if "%BRANCH%"=="" (
  echo Detached HEAD is not supported.
  exit /b 1
)

echo Pushing %BRANCH%...
git push -u origin "%BRANCH%"
if errorlevel 1 (
  echo Push failed.
  exit /b 1
)
echo Push completed.
