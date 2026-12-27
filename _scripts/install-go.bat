@echo off
setlocal

where go >nul 2>&1
if %errorlevel%==0 (
  go version
  echo Go is already installed
  exit /b 0
)

where winget >nul 2>&1
if errorlevel 1 (
  echo winget is required to install Go.
  exit /b 1
)

winget install --exact --id GoLang.Go --accept-package-agreements --accept-source-agreements
if errorlevel 1 (
  echo Failed to install Go.
  exit /b 1
)

set "PATH=%LocalAppData%\Microsoft\WinGet\Links;%PATH%"
set "PATH=%ProgramFiles%\Go\bin;%PATH%"
where go >nul 2>&1
if errorlevel 1 (
  echo Go was installed but is not yet available in this shell. Restart the terminal.
  exit /b 2
)

go version
