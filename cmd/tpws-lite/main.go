package main

import (
	"log/slog"
	"net"

	"github.com/van1dalgrr-arch/ne-zapret/internal/proxy"
)

func main() {
	slog.Info("tpws-lite TCP+QUIC proxy starting...")

	// TCP прокси на :8080 (для ручной настройки прокси в браузере)
	go func() {
		ln, err := net.Listen("tcp", ":8080")
		if err != nil {
			slog.Error("tcp listen failed", "err", err)
			return
		}
		defer ln.Close()
		slog.Info("tcp proxy listening on :8080")
		for {
			conn, err := ln.Accept()
			if err != nil {
				slog.Error("accept failed", "err", err)
				continue
			}
			go proxy.Handle(conn)
		}
	}()

	// QUIC UDP на :443 (прозрачный перехват через WinDivert/NFQUEUE/pfctl)
	go func() {
		ql, err := proxy.NewQUICListener(443)
		if err != nil {
			slog.Error("quic listen failed", "err", err)
			return
		}
		defer ql.Close()
		slog.Info("quic udp proxy listening on :443")
		ql.Run()
	}()

	// Бесконечное ожидание
	select {}
}
