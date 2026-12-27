// quic.go — QUIC-подобный UDP-прокси на порту 443.
// Обходит замедление TCP (throttling), выглядит как обычный HTTPS/QUIC трафик.
// Пакеты шлём с паддингом, чтобы провайдер не опознал протокол по размеру.
package proxy

import (
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"log/slog"
	"net"
	"time"
)

// QUICListener принимает UDP пакеты на 443 и релеит их на целевые хосты.
type QUICListener struct {
	conn     *net.UDPConn
	sessions map[string]*QUICSession
	done     chan struct{}
}

// QUICSession — одна «соединение» (источник → назначение).
type QUICSession struct {
	srcAddr  *net.UDPAddr
	dstAddr  string
	dstConn  net.Conn
	lastSeen time.Time
}

var padSizes = []int{64, 128, 256, 512, 1024}

// NewQUICListener создаёт UDP listener на порту 443.
func NewQUICListener(port int) (*QUICListener, error) {
	addr, err := net.ResolveUDPAddr("udp", fmt.Sprintf(":%d", port))
	if err != nil {
		return nil, err
	}
	conn, err := net.ListenUDP("udp", addr)
	if err != nil {
		return nil, err
	}
	return &QUICListener{
		conn:     conn,
		sessions: make(map[string]*QUICSession),
		done:     make(chan struct{}),
	}, nil
}

// Run запускает основной цикл приёма пакетов. Выходит, когда соединение закрыто.
func (ql *QUICListener) Run() {
	buf := make([]byte, 65535)
	for {
		_ = ql.conn.SetReadDeadline(time.Now().Add(500 * time.Millisecond))
		n, srcAddr, err := ql.conn.ReadFromUDP(buf)
		if err != nil {
			if ne, ok := err.(net.Error); ok && ne.Timeout() {
				continue // проверяем, не закрыт ли conn
			}
			// реальная ошибка (например, закрытие) — выходим
			select {
			case <-ql.done:
				return
			default:
				slog.Error("udp read error", "err", err)
				return
			}
		}
		go ql.handlePacket(srcAddr, buf[:n])
	}
}

// handlePacket обрабатывает один UDP пакет.
func (ql *QUICListener) handlePacket(srcAddr *net.UDPAddr, data []byte) {
	key := srcAddr.String()

	// Ищем существующую сессию
	session := ql.sessions[key]

	// Первый пакет — enthält destination (используем простой формат: 2 байта длина + хост)
	if session == nil {
		if len(data) < 3 {
			return
		}
		dstLen := int(binary.BigEndian.Uint16(data[:2]))
		dstHost := string(data[2 : 2+dstLen])

		dstConn, err := net.DialTimeout("tcp", dstHost+":443", 5*time.Second)
		if err != nil {
			slog.Error("quic dial error", "host", dstHost, "err", err)
			return
		}

		session = &QUICSession{
			srcAddr:  srcAddr,
			dstAddr:  dstHost + ":443",
			dstConn:  dstConn,
			lastSeen: time.Now(),
		}
		ql.sessions[key] = session

		slog.Info("quic session opened", "dst", session.dstAddr)

		// Отправляем подтверждение клиенту с паддингом
		ack := append([]byte{0x01}, make([]byte, 128)...)
		ql.conn.WriteTo(ack, srcAddr)

		// Перенаправляем оставшиеся данные на destination
		payload := data[2+dstLen:]
		if len(payload) > 0 {
			session.dstConn.Write(applyPadding(payload))
		}

		// Запускаем обратную передачу (dst → client)
		go ql.forwardToClient(session)
	} else {
		// Продолжение сессии — пересылаем на destination
		session.lastSeen = time.Now()
		padded := applyPadding(data)
		session.dstConn.Write(padded)
	}
}

// forwardToClient пересылает данные от destination к клиенту.
func (ql *QUICListener) forwardToClient(session *QUICSession) {
	buf := make([]byte, 65535)
	for {
		n, err := session.dstConn.Read(buf)
		if err != nil {
			slog.Error("dst read error", "dst", session.dstAddr, "err", err)
			session.dstConn.Close()
			delete(ql.sessions, session.srcAddr.String())
			return
		}

		// Отправляем клиенту с паддингом
		padded := applyPadding(buf[:n])
		ql.conn.WriteTo(padded, session.srcAddr)
	}
}

// applyPadding добавляет случайный паддинг к пакету.
func applyPadding(data []byte) []byte {
	padLen := padSizes[len(data)%len(padSizes)]
	result := make([]byte, len(data)+padLen)
	copy(result, data)
	// Заполняем паддинг случайными байтами
	if _, err := rand.Read(result[len(data):]); err != nil {
		slog.Error("rand read error", "err", err)
		for i := len(data); i < len(result); i++ {
			result[i] = 0
		}
	}
	return result
}

// Close закрывает listener и останавливает Run.
func (ql *QUICListener) Close() error {
	select {
	case <-ql.done:
		return nil
	default:
		close(ql.done)
	}
	return ql.conn.Close()
}
