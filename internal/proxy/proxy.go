package proxy

import (
	"io"
	"log/slog"
	"net"
	"strings"
	"time"
)

const (
	// maxRead — сколько читаем за один Read при разборе ClientHello.
	maxRead = 16 * 1024
	// readTimeout — таймаут на получение первого пакета/ClientHello.
	readTimeout = 10 * time.Second
	// dialTimeout — таймаут на установку соединения с исходным хостом.
	dialTimeout = 10 * time.Second
)

// dialTarget устанавливает соединение с хостом:портом. Переопределяется в
// тестах для инъекции фейкового upstream по умолчанию net.DialTimeout.
var dialTarget = func(network, addr string, timeout time.Duration) (net.Conn, error) {
	return net.DialTimeout(network, addr, timeout)
}

// isClientHello проверяет, что это начало TLS ClientHello (запись handshake).
func isClientHello(b []byte) bool {
	return len(b) >= 6 && b[0] == 0x16 && b[5] == 0x01
}

// Handle принимает клиентское соединение, разбирает SNI из TLS ClientHello,
// разделяет ClientHello на две части (обход SNI-фильтрации DPI) и проксирует
// поток на исходный хост:443.
func Handle(conn net.Conn) {
	defer conn.Close()

	conn.SetReadDeadline(time.Now().Add(readTimeout))

	// Читаем первый пакет, ожидая полного ClientHello (или максимум буфера).
	data := readFirstPacket(conn)
	if len(data) == 0 {
		return
	}

	hostPort := ""

	// Поддержка HTTP CONNECT (HTTPS через прокси).
	if strings.HasPrefix(string(data[:min(len(data), 7)]), "CONNECT") {
		line := strings.SplitN(string(data), "\r\n", 2)[0]
		parts := strings.SplitN(line, " ", 3)
		if len(parts) >= 2 {
			hostPort = parts[1]
		}
		if _, err := conn.Write([]byte("HTTP/1.1 200 Connection Established\r\n\r\n")); err != nil {
			slog.Error("write 200", "err", err)
			return
		}
		// после CONNECT читаем TLS ClientHello
		data = readFirstPacket(conn)
		if len(data) == 0 {
			return
		}
	}

	sni := parseSNI(data)
	if sni == "" && hostPort != "" {
		hostPort = strings.Trim(hostPort, "[]")
		if i := strings.LastIndex(hostPort, ":"); i > 0 {
			sni = hostPort[:i]
		}
	}
	if sni == "" {
		slog.Warn("NO_SNI — пропускаем")
		// не можем сплитить — пробрасываем как есть в исходный хост
		relayDirect(conn, hostPort)
		return
	}

	slog.Info("SNI", "domain", sni)

	parts := splitClientHello(data)
	// Если ClientHello не влезает в буфер или не TLS — пробрасываем напрямую.
	if len(parts) != 2 || !isClientHello(data) {
		relayDirect(conn, hostPort)
		return
	}

	target, err := dialTarget("tcp", net.JoinHostPort(sni, "443"), dialTimeout)
	if err != nil {
		slog.Error("DIAL_ERROR", "err", err, "target", sni)
		relayDirect(conn, hostPort)
		return
	}
	defer target.Close()
	target.SetDeadline(time.Time{})

	// Отправляем часть 1, короткую паузу, часть 2 — чтобы DPI
	// не собрал ClientHello целиком в один пакет.
	if _, err := target.Write(parts[0]); err != nil {
		slog.Error("WRITE_PART1", "err", err)
		return
	}
	time.Sleep(80 * time.Millisecond)
	if _, err := target.Write(parts[1]); err != nil {
		slog.Error("WRITE_PART2", "err", err)
		return
	}

	slog.Info("FORWARDING", "domain", sni)

	errChan := make(chan error, 2)
	go func() { _, err := io.Copy(target, conn); errChan <- err }()
	go func() { _, err := io.Copy(conn, target); errChan <- err }()
	<-errChan
}

// readFirstPacket читает данные до получения ClientHello целиком.
// Читает, пока не наберёт полную первую TLS-запись или не закончатся данные/дедлайн.
// Возвращает всё, что прочитано (возможно, с "хвостом" после записи).
func readFirstPacket(conn net.Conn) []byte {
	buf := make([]byte, 0, maxRead)
	tmp := make([]byte, 4096)
	for i := 0; i < 32; i++ {
		conn.SetReadDeadline(time.Now().Add(2 * time.Second))
		n, err := conn.Read(tmp)
		if n > 0 {
			buf = append(buf, tmp[:n]...)
		}
		// Если набрали полную первую TLS-запись — можно останавливаться.
		if completeTLSPacket(buf) {
			break
		}
		if err != nil {
			if err == io.EOF {
				break
			}
			// таймаут — берём что есть
			break
		}
	}
	return buf
}

// completeTLSPacket проверяет, содержит ли буфер полную первую TLS-запись.
func completeTLSPacket(b []byte) bool {
	if len(b) < 5 {
		return false
	}
	// TLS record: content_type(1) version(2) length(2)
	recLen := int(b[3])<<8 | int(b[4])
	if recLen > 16*1024 {
		return false
	}
	total := 5 + recLen
	// Для handshake(0x16) нужен полный первый пакет записи; для CONNECT — всё, что пришло.
	if b[0] == 0x16 && len(b) >= total {
		return true
	}
	// Для non-TLS (например, уже прочитанный CONNECT) — одно чтение достаточно.
	return b[0] != 0x16
}

// relayDirect пробрасывает поток напрямую на указанный host:port (или локально).
// Если hostPort пуст — просто копирует в обе стороны между conn и "никем",
// что невозможно; в этом случае просто закрываем.
// В реальном режиме relaying напрямую требует знания адреса — здесь мы
// пробрасываем локально (например, для не-TLS трафика), но без адреса
// upstream это невозможно, поэтому просто закрываем соединение.
func relayDirect(conn net.Conn, hostPort string) {
	if hostPort == "" {
		return
	}
	// Прямой прокси без сплита: устанавливаем соединение и копируем.
	hostPort = strings.Trim(hostPort, "[]")
	upstream, err := net.DialTimeout("tcp", hostPort, dialTimeout)
	if err != nil {
		slog.Error("RELAY_DIRECT_DIAL", "err", err, "target", hostPort)
		return
	}
	defer upstream.Close()
	errChan := make(chan error, 2)
	go func() { _, err := io.Copy(upstream, conn); errChan <- err }()
	go func() { _, err := io.Copy(conn, upstream); errChan <- err }()
	<-errChan
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
