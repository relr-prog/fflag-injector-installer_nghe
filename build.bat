@echo off
title FFlag Injector Installer
echo [1/4] Requesting admin...
:: Check admin
net session >nul 2>&1
if %errorlevel% neq 0 (
    echo Requesting admin privileges...
    powershell -Command "Start-Process '%~f0' -Verb RunAs"
    exit /b
)

echo [2/4] Downloading dependencies...
go mod download

echo [3/4] Building FFlag Injector...
go build -o fflag-injector.exe

if %errorlevel% neq 0 (
    echo Build failed! Check your Go setup.
    pause
    exit /b
)

echo [4/4] Installation complete!
echo Executable: fflag-injector.exe
echo.
echo Press any key to run the injector...
pause >nul
start fflag-injector.exe