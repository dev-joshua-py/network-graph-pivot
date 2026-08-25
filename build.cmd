@echo off
rem Build script for network-graph-pivot (single binary -> build\ngp.exe)
cd /d "%~dp0"
if not exist build mkdir build
go build -trimpath -ldflags "-s -w" -o build\ngp.exe .
if errorlevel 1 exit /b 1
echo wrote build\ngp.exe