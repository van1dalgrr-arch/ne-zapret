#!/bin/bash
# ne-zapret-macos.sh — один скрипт для полного запуска на macOS
# Собирает бинарь, настраивает системный прокси, запускает в фоне

set -e

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
PROXY_BIN="$SCRIPT_DIR/../dist/tpws-lite"
PROXY_PORT=8080
PROXY_HOST="127.0.0.1"

# Анимация запуска
spin() {
    local pid=$1
    local delay=0.1
    local spinstr='|/-\'
    while [ "$(ps a | awk '{print $1}' | grep $pid)" ]; do
        local temp=${spinstr#?}
        printf " [%c]  ne-zapret запускается..." "$spinstr"
        spinstr=$temp${spinstr%"$temp"}
        printf "\b\b\b\b\b\b\b\b\b\b\b\b\b\b\b\b\b\b\b\b\b\b\b"
        sleep $delay
    done
    printf "    \r"
}

echo ""
echo "========================================"
echo "   ne-zapret — DPI-bypass для macOS"
echo "========================================"
echo ""

echo -n "Сборка tpws-lite..."
if [ ! -f "$PROXY_BIN" ]; then
    cd "$SCRIPT_DIR/.."
    go build -o "$PROXY_BIN" ./cmd/tpws-lite/
    echo " ГОТОВО"
else
    echo " УЖЕ ЕСТЬ"
fi

echo -n "Проверка прав администратора..."
if command -v sudo >/dev/null 2>&1; then
    echo " OK"
else
    echo " ОШИБКА: sudo не найден"
    exit 1
fi

# Определяем активный сетевой интерфейс
IFACE=$(networksetup -listallnetworkservices | grep -v '\*' | head -1)
echo -n "Сетевой интерфейс: $IFACE..."

# Включаем системный прокси
echo -n "Настройка системного прокси..."
sudo networksetup -setwebproxy "$IFACE" "$PROXY_HOST" "$PROXY_PORT" >/dev/null 2>&1
sudo networksetup -setsecurewebproxy "$IFACE" "$PROXY_HOST" "$PROXY_PORT" >/dev/null 2>&1
sudo networksetup -setwebproxystate "$IFACE" on >/dev/null 2>&1
sudo networksetup -setsecurewebproxystate "$IFACE" on >/dev/null 2>&1
echo " ГОТОВО"

echo -n "Запуск tpws-lite в фоне..."
"$PROXY_BIN" &
PROXY_PID=$!
echo " PID=$PROXY_PID"

echo ""
echo -n "Проверка работы..."
sleep 1
if kill -0 $PROXY_PID 2>/dev/null; then
    echo " РАБОТАЕТ"
else
    echo " ОШИБКА: процесс не запустился"
    exit 1
fi

echo ""
echo "========================================"
echo "   ne-zapret АКТИВЕН!"
echo "   Прокси: $PROXY_HOST:$PROXY_PORT"
echo "   Интерфейс: $IFACE"
echo "   Чтобы остановить: ./scripts/stop-macos.sh"
echo "========================================"
echo ""

# Ждём в фоне, пока не прервут
trap "echo ''; echo -n 'Остановка прокси...'; sudo networksetup -setwebproxystate \"$IFACE\" off >/dev/null 2>&1; sudo networksetup -setsecurewebproxystate \"$IFACE\" off >/dev/null 2>&1; kill $PROXY_PID 2>/dev/null; echo ' ГОТОВО'; echo 'ne-zapret остановлен'; exit" INT TERM

wait $PROXY_PID
