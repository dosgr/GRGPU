@echo off
setlocal
cd /d "%~dp0"
if not exist "%~dp0grgpu.exe" (
  echo grgpu.exe was not found next to START.bat.
  echo Extract the whole package before starting GRGPU.
  pause
  exit /b 1
)
echo Starting GRGPU dashboard...
"%~dp0grgpu.exe" -open
if errorlevel 1 (
  echo GRGPU stopped with an error.
  pause
)
