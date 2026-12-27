@echo off
setlocal
cd /d "%~dp0.."

set "COMMIT_MESSAGE=%~1"
if "%COMMIT_MESSAGE%"=="" set "COMMIT_MESSAGE=chore: update project files"

git diff --quiet
git diff --cached --quiet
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

echo Pushing main...
git push -u origin main
if errorlevel 1 (
  echo Push failed.
  exit /b 1
)
echo Push completed.
