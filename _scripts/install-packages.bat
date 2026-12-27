@echo off
setlocal
cd /d "%~dp0\.."
set "PATH=%ProgramFiles%\Go\bin;%PATH%"
call npm install --prefix shell
go -C core mod tidy
go -C core run ./osm update
echo REX packages installed
