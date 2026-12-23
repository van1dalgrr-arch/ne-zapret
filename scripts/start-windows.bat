@echo off
REM ne-zapret-start.bat — запуск ne-zapret на Windows
REM Запускает winws-lite.exe (WinDivert перехватывает трафик автоматически)

setlocal

set SCRIPT_DIR=%~dp0
set EXE=%SCRIPT_DIR%dist\winws-lite.exe

if not exist "%EXE%" (
    echo winws-lite.exe не найден в %SCRIPT_DIR%dist\
    echo Собери сначала: x86_64-w64-mingw32-gcc -O2 -Wall -Wextra -o winws-lite.exe windivert.c -lws2_32
    pause
    exit /b 1
)

echo Запуск ne-zapret...
"%EXE%" %*
if %ERRORLEVEL% neq 0 (
    echo Ошибка запуска. Нужны права администратора.
    pause
    exit /b 1
)
echo ne-zapret запущен
pause
