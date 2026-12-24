@echo off
cd /d "%~dp0"
echo GRGPU Genesis - keep this window open. Choose Quit in the app to stop both roles.
grgpu.exe -dir data -open
if errorlevel 1 pause
