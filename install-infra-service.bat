@echo off
setlocal
set BIN=%~dp0grgpu.exe
set CFG=%~dp0infra.json
sc create GRGPUInfra binPath= "\"%BIN%\" infra -config \"%CFG%\" -service" start= auto
sc description GRGPUInfra "GRGPU Infrastructure Node"
echo Created GRGPUInfra. Start it with: sc start GRGPUInfra
echo Remove it with: sc stop GRGPUInfra ^& sc delete GRGPUInfra
