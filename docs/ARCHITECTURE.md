# Архитектура ne-zapret

## Компоненты

1. `cmd/zapret-lite` — CLI-оркестратор (install/start/stop/status/update/proxy).
2. `cmd/tpws-lite` — TCP-прокси (`:8080`), реализация в Go (`internal/proxy`).
3. `cmd/nfqws-lite` — Linux NFQUEUE-демон (C), прозрачный перехват TCP 443.
4. `cmd/winws-lite` — Windows WinDivert-демон (C), прозрачный перехват TCP 443.

## Путь данных (Go-прокси)

клиент → `:8080` → `proxy.Handle`:
  read → parseSNI (ClientHello) → split (2 части) → dial `sni:443` →
  write part1, sleep, write part2 → relay обе стороны.

## Прозрачный перехват (C)

- Linux: NFQUEUE (`iptables -t mangle ... -j NFQUEUE`). Демон читает пакеты,
  находит SNI в первом пакете ClientHello, применяет правило.
- Windows: WinDivert (filter `outbound and tcp and tcp.DstPort == 443`).
  Демон перехватывает пакеты, режет ClientHello и отправляет обратно с задержкой.

## Конфиг/данные

- `configs/hosts.txt` — домены для обхода.
- `testdata/` — тестовые ClientHello.
