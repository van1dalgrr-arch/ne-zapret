package proxy

import (
	"io"
	"log/slog"
	"net"
	"time"
)

func Handle(conn net.Conn) {
	defer conn.Close()

	buf := make([]byte, 4096)
	n, err := conn.Read(buf)
	if err != nil && err != io.EOF {
		slog.Error("read error", "err", err)
		return
	}
	data := buf[:n]

	sni := parseSNI(data)
	if sni == "" {
		slog.Error("no SNI found")
		return
	}
	slog.Info("SNI found", "domain", sni)

	target, err := net.Dial("tcp", sni+":443")
	if err != nil {
		slog.Error("dial error", "err", err)
		return
	}
	defer target.Close()

	parts := splitClientHello(data)
	target.Write(parts[0])
	time.Sleep(100 * time.Millisecond)
	if len(parts) > 1 {
		target.Write(parts[1])
	}

	slog.Info("forwarding data")

	go io.Copy(target, conn)
	io.Copy(conn, target)
}
