# ne-zapret

[![CI](https://github.com/van1dalgrr-arch/ne-zapret/actions/workflows/ci.yml/badge.svg)](https://github.com/van1dalgrr-arch/ne-zapret/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

Обход DPI-блокировок (SNI-фильтрация) для YouTube, Discord, Twitch, Instagram
и других сайтов **без VPN**. Реализация на Go (TCP-прокси) + C (Linux NFQUEUE,
Windows WinDivert) в духе zapret от bol-van, но в упрощённом виде.

> ВАЖНО: это проект-референс/учебная реализация. Работоспособность зависит от
> провайдера и конфигурации. Не гарантирует 100% обхода. Используйте в соответствии
> с законом вашей страны.

## Что умеет

- `tpws-lite` — TCP-прокси `:8080`. Ловит TLS ClientHello, извлекает SNI,
  **разрезает** ClientHello на две части (обход SNI-фильтрации DPI) и проксирует
  поток на `sni:443`. Работает с обычным HTTP/HTTPS-трафиком и `CONNECT`.
- `pkg/sni` / `internal/proxy/sni.go` — разбор SNI из TLS ClientHello.
- `nfqws-lite` (Linux, NFQUEUE) и `winws-lite` (Windows, WinDivert) — C-демоны,
  которые перехватывают TCP 443 на уровне ОС и режут ClientHello для доменов
  из списка (прозрачно, без настройки прокси в приложении).

## Требования

- Go 1.21+ (для Go-части)
- macOS: Xcode CLI tools (`pfctl`, `networksetup` есть системно)
- Linux: `libnetfilter_queue-dev` (для nfqws-lite)
- Windows: MinGW-w64 (`x86_64-w64-mingw32-gcc`) + WinDivert.dll (для winws-lite)

## Сборка

```bash
make build          # Go-бинари -> dist/ (zapret-lite, tpws-lite)
make test           # тесты Go
```

C-демоны:

```bash
make build-linux    # cmd/nfqws-lite/nfqws-lite (нужен libnetfilter_queue-dev)
make build-win      # cmd/winws-lite/winws-lite.exe (нужен MinGW)
```

## Запуск

### macOS (через рабочий стол / терминал)

```bash
./scripts/start-macos.sh     # включает системный прокси и запускает tpws-lite
./scripts/stop-macos.sh      # выключает прокси и останавливает
```

Скрипт `scripts/start-macos.sh` соберёт бинарь при необходимости, включит
системный HTTP/HTTPS-прокси на `127.0.0.1:8080` и запустит `tpws-lite` в фоне.

### Windows

Скопируйте `winws-lite.exe` + `WinDivert.dll` в папку, запустите
`scripts/start-windows.bat` (от администратора). Остановка — `scripts/stop-windows.bat`.

### Linux (nfqws-lite)

```bash
sudo ./cmd/nfqws-lite/nfqws-lite configs/hosts.txt
```

Добавьте правило NFQUEUE (например, через `iptables`/`nft`) на TCP 443, чтобы
пакеты попадали в очередь. См. `cmd/nfqws-lite/README.md`.

## Конфиг

- `configs/hosts.txt` — домены, подлежащие обходу (split). Один домен на строку,
  `#` — комментарий. Поддомены покрываются (запись `youtube.com` → `www.youtube.com`).
- `configs/zapret.conf` — параметры (порты и т.п.).

## Тесты

```bash
go test ./...
```

Тесты: разбор SNI на реальном ClientHello (`testdata/client_hello_sni.bin`),
разделение ClientHello, и end-to-end `Handle` с инъекцией upstream (проверяет,
что ClientHello режется и релейтится).

## Архитектура

- `internal/proxy/proxy.go` — обработка соединения: read → parseSNI → split →
  dial upstream → релей в обе стороны. Поддерживает HTTP CONNECT.
- `internal/proxy/sni.go` / `pkg/sni/sni.go` — парсер SNI.
- `internal/proxy/split.go` — режет ClientHello пополам.
- `internal/proxy/quic.go` — экспериментальный UDP-релейтер (по умолчанию
  выключен, т.к. наивная резалка ломает HTTP/3).

## Известные ограничения

- TCP-прокси работает только для приложений, которым нужен прокси (или при
  системном прокси на macOS/Windows). Многие приложения (YouTube, Discord) используют
  QUIC/HTTP3 и/или жёсткие подключения — для них нужны C-демоны (WinDivert/NFQUEUE)
  с правильным перехватом, либо настройка приложения.
- QUIC/HTTP3 не обходится TCP-сплитом; экспериментальный UDP-релейтер не полноценный.
- IP-блокировки (а не SNI) этим способом не обходят.

## Контрибьютинг

Пожалуйста, прочитайте [CONTRIBUTING.md](CONTRIBUTING.md) перед Issue/PR.
Кратко: ветки от `main`, коммиты по конвенции, `go build/vet/test` + `bash -n`/
C-syntax зелёные, нет секретов/реальных доменов. Для крупных идей — сначала Issue.

## Стек

- **Go** (stdlib only) — TCP-прокси, SNI-парсер, CLI, конфиг/состояние.
- **C** (gcc / MinGW-w64) — Linux NFQUEUE и Windows WinDivert демоны.
- **Shell** (bash/PowerShell) — лаунчеры/остановка.
- Планируется/обсуждается: QUIC/HTTP3-обход, релей для IP-блокировок, кросс-сборка.
