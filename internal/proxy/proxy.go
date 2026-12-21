package proxy

import (
	"io"
	"net"
	"time"
)

func handle(conn net.Conn) {
	buf := make([]byte, 4096)

	n, err := io.ReadFull(conn, buf)
	if err != nil && err != io.ErrUnexpectedEOF && err != io.EOF {
		conn.Close()
		return
	}
	data := buf[:n]
	// извлечение SNI из client hello
	_ = parseSNI(data)

	parts := splitClientHello(data)

	if _, err := conn.Write(parts[0]); err != nil {
		conn.Close()
		return
	}
	// задержка между частями ради обхода dpi
	time.Sleep(100 * time.Millisecond)

	if len(parts) > 1 {
		conn.Write(parts[1])
	}
	conn.Close()
}
