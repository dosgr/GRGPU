@echo off
cd /d "%~dp0"
grgpu.exe -dir data quit
if errorlevel 1 pause
