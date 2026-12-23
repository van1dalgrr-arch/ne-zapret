#!/bin/bash
# ne-zapret-stop-macos.sh — остановка ne-zapret на macOS

# Определяем активный сетевой интерфейс
IFACE=$(networksetup -listallnetworkservices | grep -v '*' | head -1)

# Выключаем системный прокси
sudo networksetup -setwebproxystate "$IFACE" off
sudo networksetup -setsecurewebproxystate "$IFACE" off

# Убиваем tpws-lite
pkill -f tpws-lite 2>/dev/null

echo "ne-zapret остановлен"
