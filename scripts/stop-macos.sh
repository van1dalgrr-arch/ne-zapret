#!/bin/bash
# ne-zapret-stop-macos.sh — остановка ne-zapret на macOS

set -e

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"

echo ""
echo "========================================"
echo "   ne-zapret — остановка на macOS"
echo "========================================"
echo ""

echo -n "Определение сетевого интерфейса..."
IFACE=$(networksetup -listallnetworkservices | grep -v '\*' | head -1)
echo " $IFACE"

echo -n "Выключение системного прокси..."
sudo networksetup -setwebproxystate "$IFACE" off >/dev/null 2>&1
sudo networksetup -setsecurewebproxystate "$IFACE" off >/dev/null 2>&1
echo " ГОТОВО"

echo -n "Остановка tpws-lite..."
pkill -f tpws-lite >/dev/null 2>&1
sleep 0.5
echo " ГОТОВО"

echo ""
echo "========================================"
echo "   ne-zapret ОСТАНОВЛЕН"
echo "========================================"
echo ""
