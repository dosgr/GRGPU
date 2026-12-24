@echo off
cd /d "%~dp0"
echo GRGPU Genesis - Start two temporary local CPU peers and render two images?
echo No Internet, no payments. Results are saved under data.
choice /C YN /M "Run now"
if errorlevel 2 exit /b
grgpu.exe -dir data demo
pause
