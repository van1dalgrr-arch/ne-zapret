package main

import (
	"flag"
	"log/slog"
)

func main() {
	cmd := flag.String("cmd", "", "команда: install/start/stop/status/update/proxy")
	flag.Parse()

	switch *cmd {
	case "install":
		// TODO: install
	case "start":
		// TODO: start
	case "stop":
		// TODO: stop
	case "status":
		slog.Info("not running")
	case "update":
		// TODO: update
	case "proxy":
		// TODO: proxy
	default:
		slog.Info("usage: zapret-lite -cmd <install|start|stop|status|update|proxy>")
	}
}
