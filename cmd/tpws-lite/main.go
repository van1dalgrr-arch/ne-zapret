package main

import (
	"flag"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/van1dalgrr-arch/ne-zapret/internal/proxy"
)

func main() {
	quic := flag.Bool("quic", false, "включить экспериментальный UDP-релейтер на :443 (ломает HTTP/3)")
	flag.Parse()

	slog.Info("tpws-lite proxy starting...")

	// TCP-прокси на :8080 (для ручной настройки прокси в браузере).
	tcpLn, err := net.Listen("tcp", ":8080")
	if err != nil {
		slog.Error("tcp listen failed", "err", err)
		os.Exit(1)
	}
	defer tcpLn.Close()
	slog.Info("tcp proxy listening on :8080")

	// Экспериментальный UDP-релейтер на :443. По умолчанию ВЫКЛЮЧЕН:
	// наивная резалка UDP-443 не понимает QUIC/HTTP3 и ломает трафик.
	var quicListener *proxy.QUICListener
	if *quic {
		ql, err := proxy.NewQUICListener(443)
		if err != nil {
			slog.Error("quic listen failed", "err", err)
			os.Exit(1)
		}
		quicListener = ql
		slog.Info("quic udp proxy listening on :443 (experimental)")
		go quicListener.Run()
	}

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	tcpDone := make(chan struct{})
	go func() {
		defer close(tcpDone)
		for {
			conn, err := tcpLn.Accept()
			if err != nil {
				select {
				case <-sigChan:
					return
				default:
					if ne, ok := err.(net.Error); ok && ne.Temporary() {
						continue
					}
					slog.Error("accept failed", "err", err)
					return
				}
			}
			go proxy.Handle(conn)
		}
	}()

	slog.Info("tpws-lite started. Нажмите Ctrl+C для остановки.")

	<-sigChan
	slog.Info("остановка сервера...")

	tcpLn.Close()
	if quicListener != nil {
		quicListener.Close()
	}
	<-tcpDone

	slog.Info("tpws-lite остановлен.")
}
