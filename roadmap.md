# Roadmap — ne-zapret

## Статус проекта

### Реализовано (Go)
- `internal/proxy/sni.go` — parseSNI (разбор TLS ClientHello, поиск SNI 0x0000) ✅
- `internal/proxy/split.go` — splitClientHello (делит ClientHello на 2 части) ✅
- `internal/proxy/proxy.go` — Handle (read → parseSNI → split → write с задержкой + HTTP CONNECT) ✅
- `internal/proxy/quic.go` — UDP 443 с паддингом пакетов (обход замедления TCP) ✅
- `cmd/tpws-lite/main.go` — TCP-прокси :8080 + QUIC UDP :443 ✅
- `cmd/zapret-lite/main.go` — CLI оркестратор (install/start/stop/status/update/proxy) ✅
- `internal/cli/*.go` — команды install/start/stop/status/proxy/update ✅
- `internal/config/config.go` — JSON конфиг (Load/Save) ✅
- `internal/state/state.go` — JSON состояние (Load/Save) ✅
- `internal/platform/*.go` — platform-specific (windows/linux/darwin/other) ✅
- `internal/log/log.go` — slog default logger ✅
- `pkg/sni/sni.go` — заглушка (реализация в internal/proxy)

### Реализовано (C)
- `cmd/nfqws-lite/nfq.c` — Linux NFQUEUE démon (SNI блокировка) ✅
- `cmd/nfqws-lite/tls.c` — C версия tls_find_sni ✅
- `cmd/winws-lite/windivert.c` — Windows WinDivert démon (SNI блокировка, split) ✅

### Реализовано (инфра)
- `Makefile` (root), `go.mod`, `.gitignore`, CI ✅
- `cmd/nfqws-lite/Makefile` — сборка nfqws-lite ✅
- `cmd/winws-lite/Makefile` — сборка winws-lite ✅
- `scripts/start-macos.sh` — ланчер с анимацией, авто-сборка, системный прокси ✅
- `scripts/stop-macos.sh` — остановка + выключение прокси ✅
- `scripts/start-windows.bat` — авто-сборка + запуск winws-lite.exe ✅
- `scripts/stop-windows.bat` — остановка winws-lite.exe ✅
- Ветка `main` на GitHub ✅

### Тесты
- `internal/proxy/sni_test.go` — тесты parseSNI ✅ (проходят)
- `internal/proxy/split_test.go` — тесты splitClientHello ✅ (проходят)

## Что нужно доделать завтра (по приоритету)

### Приоритет 1 — Улучшить прокси (сделать настоящий обход)

**`internal/proxy/proxy.go`** — текущая реализация работает, но нужны доработки:
- Добавить graceful shutdown (обработка SIGINT/SIGTERM)
- Улучшить обработку ошибок чтения/записи
- Добавить таймауты на соединения

**`internal/proxy/quic.go`** — QUIC UDP 443:
- Улучшить `applyPadding` — добавить случайные байты вместо нулей (через crypto/rand или math/rand)
- Добавить обработку пустых пакетов и обрыва соединений
- Добавить лимит времени жизни сессии (таймаут неактивности)

### Приоритет 2 — Системный перехват для macOS (pfctl)

**`internal/platform/platform_darwin.go`** — добавить:
- Функцию `SetupPF()` — настройка pfctl для перенаправления трафика 443 в divert сокет
- Функция `TeardownPF()` — отмена перенаправления

**Скрипт `scripts/start-macos.sh`** — уже делает это через `networksetup`, но можно добавить pfctl для полного прозрачного перехвата без настроек в браузере.

### Приоритет 3 — Релей-сервер для IP-блокировок

Без релея не обойти IP-блокировку (YouTube по IP, ChatGPT). Нужно:
- Сервер за границей, который принимает трафик и пересылает на цель
- В `quic.go` — поддержка подключения к релею вместо прямого подключения

### Приоритет 4 — Сборка .exe

- `make build-windows` — сборка winws-lite.exe для Windows

## Где код, который тебе нужно написать

**Файл 1 — `internal/proxy/proxy.go`**
Добавить graceful shutdown и таймауты. Текущий код работает, но нужно:
- Обработка ошибок `conn.SetReadDeadline` / `conn.SetWriteDeadline`
- Обработка сигналов остановки (os/signal)

**Файл 2 — `internal/proxy/quic.go`**
Улучшить `applyPadding` — вместо нулей добавить случайные байты:
```go
import "math/rand"
result[i] = byte(rand.Intn(256))
```

**Файл 3 — `cmd/tpws-lite/main.go`**
Добавить обработку SIGINT для корректной остановки:
```go
import "os/signal"
sigChan := make(chan os.Signal, 1)
signal.Notify(sigChan, os.Interrupt)
<-sigChan
```

## Правила работы (строго соблюдать!)

1. Один шаг = один ответ. Ждёшь «ок» / «дальше» / «продолжай».
2. НЕ создаёшь файлы без явной команды «создай файл X».
3. НЕ редактируешь файлы без просьбы.
4. НЕ запускаешь сборку/тесты/коммиты без просьбы.
5. НЕ переписываешь существующий код «для улучшения».
6. Только stdlib! Никаких сторонних зависимостей.
7. Максимум 80 строк кода за ответ.
8. Перед кодом — 1–2 строки «что делаю».
9. После кода — 1 строка «что дальше».
10. Если видишь ошибку — указываешь, но НЕ исправляешь без просьбы.
11. Если задача неясна — задаёшь 1 вопрос, не пишешь код.
12. Kilo обязан выполнять все ради достижения цели проекта.

## Технические ограничения
- Go 1.27.1+, только stdlib (net, os, encoding/json, flag, log/slog, io, net/http)
- C: gcc (Linux) / x86_64-w64-mingw32-gcc (Windows)
- Windows: //go:build windows, только stdlib + syscall
- Комментарии на русском
- Коммиты на GitHub через ветки, максимум 250-400 новых строк на коммит

## Git статус
Всё закоммичено и_pushнуто в `main`:
https://github.com/van1dalgrr-arch/ne-zapret
Последний коммит: `7b6f79b` — QUIC UDP proxy on port 443
