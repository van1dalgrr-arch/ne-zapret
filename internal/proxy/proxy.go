package proxy

import (
	"io"
	"log/slog"
	"net"
	"strings"
	"time"
)

func Handle(conn net.Conn) {
	defer conn.Close()

	buf := make([]byte, 4096)

	// Устанавливаем дедлайн на чтение перед первым Read
	conn.SetReadDeadline(time.Now().Add(30 * time.Second))

	// Читаем первые байты — может быть HTTP CONNECT или raw TLS ClientHello
	n, err := conn.Read(buf)
	if err != nil && err != io.EOF {
		slog.Error("read error", "err", err)
		return
	}
	data := buf[:n]

	hostPort := ""

	// Проверяем, HTTP CONNECT ли это (браузер через HTTPS-прокси)
	if len(data) > 7 && strings.HasPrefix(string(data[:7]), "CONNECT") {
		// Парсим host:port из "CONNECT youtube.com:443 HTTP/1.1"
		line := strings.SplitN(string(data), "\r\n", 2)[0]
		parts := strings.SplitN(line, " ", 3)
		if len(parts) >= 2 {
			hostPort = parts[1]
		}

		// Отправляем 200 OK браузеру
		conn.Write([]byte("HTTP/1.1 200 Connection Established\r\n\r\n"))

		// Читаем ClientHello от браузера после CONNECT
		n, err = conn.Read(buf)
		if err != nil && err != io.EOF {
			slog.Error("read after CONNECT error", "err", err)
			return
		}
		data = buf[:n]
		slog.Info("CONNECT established", "host", hostPort)
	}

	// Парсим SNI из ClientHello
	sni := parseSNI(data)
	if sni == "" {
		// Fallback: берём хост из CONNECT
		if hostPort != "" {
			sni = strings.Split(hostPort, ":")[0]
		}
	}
	if sni == "" {
		slog.Error("no SNI found")
		return
	}
	slog.Info("SNI found", "domain", sni)

	// Подключаемся к целевому серверу
	target, err := net.Dial("tcp", sni+":443")
	if err != nil {
		slog.Error("dial error", "err", err)
		return
	}
	target.SetReadDeadline(time.Now().Add(30 * time.Second))
	target.SetWriteDeadline(time.Now().Add(30 * time.Second))
	defer target.Close()

	// Отправляем ClientHello с задержкой (split для обхода DPI)
	parts := splitClientHello(data)
	target.Write(parts[0])
	time.Sleep(100 * time.Millisecond)
	if len(parts) > 1 {
		target.Write(parts[1])
	}

	slog.Info("forwarding data")

	// Двунаправленная пересылка с обработкой ошибок
	errChan := make(chan error, 1)
	go func() {
		_, err := io.Copy(target, conn)
		if err != nil {
			slog.Error("copy target<-conn error", "err", err)
		}
		errChan <- err
	}()
	go func() {
		_, err := io.Copy(conn, target)
		if err != nil {
			slog.Error("copy conn<-target error", "err", err)
		}
		errChan <- err
	}()
	<-errChan
}
