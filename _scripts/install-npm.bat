@echo off
setlocal

call where node >nul 2>&1
if not errorlevel 1 (
  call where npm >nul 2>&1
  if not errorlevel 1 (
    node --version
    npm --version
    echo Node.js and npm are already installed
    exit /b 0
  )
)

where winget >nul 2>&1
if errorlevel 1 (
  echo winget is required to install Node.js and npm.
  exit /b 1
)

winget install --exact --id OpenJS.NodeJS.LTS --accept-package-agreements --accept-source-agreements
if errorlevel 1 (
  echo Failed to install Node.js and npm.
  exit /b 1
)

set "PATH=%ProgramFiles%\nodejs;%PATH%"
call where node >nul 2>&1
if errorlevel 1 (
  echo Node.js was installed but is not yet available in this shell. Restart the terminal.
  exit /b 2
)
call where npm >nul 2>&1
if errorlevel 1 (
  echo npm was not found after installing Node.js.
  exit /b 2
)

node --version
npm --version
