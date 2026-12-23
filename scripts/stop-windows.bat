@echo off
REM ne-zapret-stop.bat — остановка ne-zapret на Windows

taskkill /F /IM winws-lite.exe 2>nul
if %ERRORLEVEL% equ 0 (
    echo winws-lite остановлен
) else (
    echo winws-lite не запущен
)
pause
