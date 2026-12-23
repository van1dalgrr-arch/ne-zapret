#!/bin/bash
# ne-zapret-macos.sh — ланчер для macOS
# Запускает tpws-lite и настраивает системный прокси

set -e

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
PROXY_BIN="$SCRIPT_DIR/dist/tpws-lite"
PROXY_PORT=8080
PROXY_HOST="127.0.0.1"

# Определяем активный сетевой интерфейс
IFACE=$(networksetup -listallnetworkservices | grep -v '*' | head -1)

if [ -z "$IFACE" ]; then
    echo "Не найден сетевой интерфейс"
    exit 1
fi

# Включаем системный прокси
sudo networksetup -setwebproxy "$IFACE" "$PROXY_HOST" "$PROXY_PORT"
sudo networksetup -setsecurewebproxy "$IFACE" "$PROXY_HOST" "$PROXY_PORT"
sudo networksetup -setwebproxystate "$IFACE" on
sudo networksetup -setsecurewebproxystate "$IFACE" on

echo "Системный прокси включён ($IFACE -> $PROXY_HOST:$PROXY_PORT)"

# Запускаем tpws-lite в фоне
"$PROXY_BIN" &
PROXY_PID=$!
echo "tpws-lite запущен (PID $PROXY_PID)"

# Ждём сигнала завершения
echo "Нажмите Ctrl+C для остановки..."
trap "sudo networksetup -setwebproxystate \"$IFACE\" off; sudo networksetup -setsecurewebproxystate \"$IFACE\" off; kill $PROXY_PID 2>/dev/null; echo 'Остановлено'; exit" INT TERM

wait $PROXY_PID
