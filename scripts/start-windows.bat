@echo off
:: ne-zapret-start.bat — один скрипт для полного запуска на Windows
:: Собирает winws-lite.exe и запускает WinDivert демон

setlocal enabledelayedexpansion

set SCRIPT_DIR=%~dp0
set EXE=%SCRIPT_DIR%..\dist\winws-lite.exe
set SRC=%SCRIPT_DIR%..\cmd\winws-lite\windivert.c

echo.
echo ========================================
echo    ne-zapret — DPI-bypass для Windows
echo ========================================
echo.

echo Сборка winws-lite.exe...
if not exist "%EXE%" (
    x86_64-w64-mingw32-gcc -O2 -Wall -Wextra -o "%EXE%" "%SRC%" -lws2_32
    if %ERRORLEVEL% neq 0 (
        echo ОШИБКА сборки! Установи MinGW gcc.
        pause
        exit /b 1
    )
    echo Готово.
) else (
    echo Уже есть.
)

echo.
echo Запуск winws-lite.exe...
echo (требуются права администратора для WinDivert)
echo.
"%EXE%"
if %ERRORLEVEL% neq 0 (
    echo.
    echo ОШИБКА запуска! Запусти от имени администратора.
    pause
    exit /b 1
)

echo.
echo ne-zapret запущен.
pause
