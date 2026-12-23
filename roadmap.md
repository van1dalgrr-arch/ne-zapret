# Roadmap — ne-zapret

## Статус проекта

### Сделано (Go)

- `internal/proxy/sni.go` — parseSNI (разбор TLS ClientHello, поиск SNI 0x0000)
- `internal/proxy/split.go` — splitClientHello (делит ClientHello на 2 части)
- `internal/proxy/proxy.go` — Handle (read → parseSNI → split → write с задержкой)
- `cmd/tpws-lite/main.go` — TCP-прокси на :8080
- `cmd/zapret-lite/main.go` — CLI оркестратор (install/start/stop/status/update/proxy)
- `internal/cli/*.go` — команды install/start/stop/status/proxy/update
- `internal/platform/*.go` — platform-specific (windows/linux/darwin/other)
- `internal/log/log.go` — slog default logger
- `internal/config/config.go` — заглушка
- `internal/state/state.go` — заглушка

### Сделано (C)

- `cmd/nfqws-lite/nfq.c` — Linux NFQUEUE демон (SNI блокировка)
- `cmd/nfqws-lite/tls.c` — C версия tls_find_sni
- `cmd/winws-lite/windivert.c` — Windows WinDivert демон (SNI блокировка, split)

### Сделано (инфра)

- `Makefile` (root), `go.mod`, `.gitignore`, CI
- `cmd/nfqws-lite/Makefile` — сборка nfqws-lite
- `cmd/winws-lite/Makefile` — сборка winws-lite
- `.sh`/`.bat` скрипты в `scripts/`
- Ветка `main` на GitHub

### Тесты

- `internal/proxy/sni_test.go` — тесты parseSNI (написаны Kilo, нужно проверить)
- `internal/proxy/split_test.go` — тесты splitClientHello

### Что НЕ реализовано (TODO)

1. `internal/cli/status.go` — пустой
2. `internal/cli/proxy.go` — пустой
3. `internal/config/config.go` — заглушка
4. `internal/state/state.go` — заглушка
5. `internal/platform/platform_windows.go` — SetAutoRun/RemoveAutoRun (только реестр, без CreateProcess)
6. `internal/platform/platform_linux.go` — InstallService (без exec)
7. `cmd/tpws-lite/main.go` — handle вызывает proxy.Handle, но нет двунаправленной пересылки (уже в proxy.go)
8. `.sh`/`.bat` скрипты для запуска tpws-lite и winws/nfqws
9. Сборка `.exe` для Windows
10. macOS системный перехват (pfctl + divert socket)

### Текущая проблема

- `TestParseSNI` падает (expected example.com, got "")
- parseSNI переписан, но тест всё равно не проходит — нужна отладка

### Правила работы (строго соблюдать!)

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

### Технические ограничения

- Go 1.22+, только stdlib (net, os, encoding/json, flag, log/slog, io, net/http)
- C: gcc (Linux) / x86_64-w64-mingw32-gcc (Windows)
- Windows: //go:build windows, только stdlib + syscall
- Комментарии на русском
- Коммиты на GitHub через ветки, максимум 250-400 новых строк на коммит
