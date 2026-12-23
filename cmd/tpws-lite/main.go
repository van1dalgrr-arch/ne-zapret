package main

import (
	"log/slog"
	"net"

	"github.com/van1dalgrr-arch/ne-zapret/internal/proxy"
)

func main() {
	slog.Info("tpws-lite TCP proxy starting...")
	ln, err := net.Listen("tcp", ":8080")
	if err != nil {
		slog.Error("listen failed", "err", err)
		return
	}
	defer ln.Close()

	slog.Info("listening on :8080")

	for {
		conn, err := ln.Accept()
		if err != nil {
			slog.Error("accept failed", "err", err)
			continue
		}
		go proxy.Handle(conn)
	}
}
