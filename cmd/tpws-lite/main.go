package main

import (
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/van1dalgrr-arch/ne-zapret/internal/proxy"
)

func main() {
	slog.Info("tpws-lite TCP+QUIC proxy starting...")

	// TCP прокси на :8080 (для ручной настройки прокси в браузере)
	tcpLn, err := net.Listen("tcp", ":8080")
	if err != nil {
		slog.Error("tcp listen failed", "err", err)
		return
	}
	defer tcpLn.Close()
	slog.Info("tcp proxy listening on :8080")

	// QUIC UDP на :443 (прозрачный перехват через WinDivert/NFQUEUE/pfctl)
	ql, err := proxy.NewQUICListener(443)
	if err != nil {
		slog.Error("quic listen failed", "err", err)
		return
	}
	defer ql.Close()
	slog.Info("quic udp proxy listening on :443")

	// Канал для сигналов остановки
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Запускаем приём TCP соединений в горутине
	tcpDone := make(chan struct{})
	go func() {
		defer close(tcpDone)
		for {
			conn, err := tcpLn.Accept()
			if err != nil {
				slog.Error("accept failed", "err", err)
				return
			}
			go proxy.Handle(conn)
		}
	}()

	// Запускаем QUIC в горутине
	quicDone := make(chan struct{})
	go func() {
		defer close(quicDone)
		ql.Run()
	}()

	slog.Info("tpws-lite started. Нажмите Ctrl+C для остановки.")

	// Ждём сигнал остановки
	<-sigChan
	slog.Info("остановка сервера...")

	// Закрываем listeners (это приведёт к ошибке в Accept/ReadFromUDP)
	tcpLn.Close()
	ql.Close()

	// Ждём завершения горутин
	<-tcpDone
	<-quicDone

	slog.Info("tpws-lite остановлен.")
}
