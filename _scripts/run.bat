@echo off
setlocal
cd /d "%~dp0\.."
set "PATH=%ProgramFiles%\Go\bin;%PATH%"
go -C core run ./osm run %*
