@echo off
setlocal
cd /d "%~dp0"
if not exist "grgpu.exe" exit /b 1
"%~dp0grgpu.exe" -dir "%LOCALAPPDATA%\GRGPU-alpha6d-Lab" -open
if errorlevel 1 pause
