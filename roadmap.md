# Roadmap — ne-zapret

## Статус (актуально)

### Реализовано и протестировано (Go)
- `internal/proxy/sni.go` — parseSNI (разбор TLS ClientHello, SNI 0x0000) ✅ тесты
- `internal/proxy/split.go` — splitClientHello (режет на 2 части) ✅ тесты
- `internal/proxy/proxy.go` — Handle: read → parseSNI → split → dial → relay,
  + HTTP CONNECT + graceful-таймауты + инъекция upstream для тестов ✅ e2e тест
- `internal/proxy/quic.go` — UDP-релейтер (экспериментальный, по умолчанию выкл.)
- `cmd/tpws-lite/main.go` — TCP :8080 (+ опц. QUIC :443 через `-quic`), graceful shutdown ✅
- `cmd/zapret-lite/main.go` — CLI оркестратор ✅
- `internal/cli/*.go` — install/start/stop/status/proxy/update ✅
- `internal/config/config.go`, `internal/state/state.go`, `internal/platform/*.go` ✅
- `pkg/sni/sni.go` — публичный парсер SNI ✅ тест на testdata
- `internal/proxy/proxy_test.go` — e2e: проверка split + relay ✅

### Реализовано (C)
- `cmd/nfqws-lite/nfq.c` + `tls.c` — Linux NFQUEUE (сборка проверена синтаксисом)
- `cmd/winws-lite/windivert.c` + `tls.c` + `windivert.h` — Windows WinDivert (split);
  фикс `g_wd_.Send` → `g_wd.Send`; убран дублирующийся tls_find_sni (теперь в tls.c)

### Инфра
- `Makefile` (root + C), `go.mod`, `.gitignore`, `.github/workflows/ci.yml` (заполнить)
- `scripts/start-macos.sh`, `stop-macos.sh`, `start-windows.bat`, `stop-windows.bat`
- `README.md`, `roadmap.md` — актуальные
- `configs/hosts.txt` — пример списка доменов для обхода

### Данные
- `testdata/client_hello_sni.bin` (72 байта, SNI example.com), `expected_sni.txt`

## Что осталось (приоритет)

### P1 — Сделать C-демоны реально рабочими
- nfqws-lite: нужен `libnetfilter_queue-dev`; проверить правило iptables/nft;
  сейчас логика "блокировка" → заменить на split/repair для bypass (см. ниже).
- winws-lite: нужен MinGW + WinDivert.dll; проверить split на реальном трафике.
- Уточнить семантику: hosts.txt = список для OBХОДА (split), не блокировка.

### P2 — Надёжность прокси
- QUIC/HTTP3: либо полноценный, либо явно выключать (сейчас по умолчанию выкл.).
- Релей для IP-блокировок (сервер за границей).

### P3 — CI/упаковка
- Заполнить `.github/workflows/ci.yml` (go build/test, gcc -fsyntax-only для C).
- Скрипты сборки .exe (MinGW) и установки.

## Правила
- Только stdlib для Go. C: gcc / MinGW. Комментарии на русском.
- Перед коммитом: `go build ./... && go test ./...` и синтаксис C.

## Git
https://github.com/van1dalgrr-arch/ne-zapret (ветка `main`)
