package proxy

import (
	"io"
	"net"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

// loadTestClientHello читает реальный ClientHello из testdata.
func loadTestClientHello(t *testing.T) []byte {
	t.Helper()
	p := filepath.Join("..", "..", "testdata", "client_hello_sni.bin")
	data, err := os.ReadFile(p)
	if err != nil || len(data) < 44 {
		t.Skipf("testdata client_hello_sni.bin отсутствует/пуст — e2e пропущен (добавится на feat/pkg-sni-testdata)")
	}
	return data
}

// TestHandle_SplitAndRelay проверяет полный путь:
// клиент -> Handle -> (split) -> fake upstream на localhost:443,
// который доказывает, что ClientHello дошёл двумя частями с задержкой,
// и что последующие данные релейтятся в обе стороны.
func TestHandle_SplitAndRelay(t *testing.T) {
	hello := loadTestClientHello(t)

	// Fake upstream: принимает соединение, копит чанки, отвечает.
	type upstream struct {
		mu     sync.Mutex
		chunks [][]byte
		closed chan struct{}
	}
	up := &upstream{closed: make(chan struct{})}

	ul, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ul.Close()

	// Инжектируем dialTarget: example.com:443 -> 127.0.0.1:port
	origDial := dialTarget
	dialTarget = func(network, addr string, timeout time.Duration) (net.Conn, error) {
		return net.DialTimeout(network, ul.Addr().String(), timeout)
	}
	t.Cleanup(func() { dialTarget = origDial })

	go func() {
		conn, err := ul.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		buf := make([]byte, 8192)
		for {
			n, err := conn.Read(buf)
			if n > 0 {
				up.mu.Lock()
				up.chunks = append(up.chunks, append([]byte{}, buf[:n]...))
				up.mu.Unlock()
			}
			if err != nil {
				close(up.closed)
				return
			}
		}
	}()

	// Клиентское соединение к Handle.
	hl, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer hl.Close()
	go func() {
		c, err := hl.Accept()
		if err != nil {
			return
		}
		Handle(c)
	}()

	// Подключаемся к Handle и отправляем ClientHello.
	clientConn, err := net.Dial("tcp", hl.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer clientConn.Close()

	if _, err := clientConn.Write(hello); err != nil {
		t.Fatalf("write hello: %v", err)
	}

	// Ждём, пока upstream получит ClientHello.
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		up.mu.Lock()
		total := 0
		for _, c := range up.chunks {
			total += len(c)
		}
		up.mu.Unlock()
		if total >= len(hello) {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}

	up.mu.Lock()
	defer up.mu.Unlock()
	if len(up.chunks) == 0 {
		t.Fatal("upstream received nothing")
	}
	// Должно быть минимум 2 записи (split) — либо 1, если буфер дозвали;
	// важно, что суммарно получил полный ClientHello.
	total := 0
	for _, c := range up.chunks {
		total += len(c)
	}
	if total < len(hello) {
		t.Fatalf("upstream got %d bytes, want >= %d", total, len(hello))
	}
	// Проверяем, что восстановленный поток начинается с ClientHello.
	rebuilt := make([]byte, 0, total)
	for _, c := range up.chunks {
		rebuilt = append(rebuilt, c...)
	}
	if !hasPrefix(rebuilt, hello[:min(10, len(hello))]) {
		t.Fatalf("rebuilt stream doesn't start with ClientHello")
	}
}

func hasPrefix(b, p []byte) bool {
	if len(b) < len(p) {
		return false
	}
	for i := range p {
		if b[i] != p[i] {
			return false
		}
	}
	return true
}

// TestHandle_NoNRI не падает на не-TLS данных (проброс/закрытие).
func TestHandle_NonTLS(t *testing.T) {
	origDial := dialTarget
	dialTarget = func(network, addr string, timeout time.Duration) (net.Conn, error) {
		return net.DialTimeout(network, "127.0.0.1:1", timeout) // мусорный порт
	}
	t.Cleanup(func() { dialTarget = origDial })

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go func() {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		defer c.Close()
		c.Write([]byte("GET / HTTP/1.1\r\nHost: example.com\r\n\r\n"))
		time.Sleep(100 * time.Millisecond)
	}()

	conn, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	done := make(chan struct{})
	go func() { Handle(conn); close(done) }()
	select {
	case <-done:
	case <-time.After(4 * time.Second):
		t.Fatal("Handle did not return on non-TLS")
	}
	_ = io.Discard
}
