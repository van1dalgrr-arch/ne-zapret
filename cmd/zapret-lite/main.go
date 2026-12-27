package main

import (
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/van1dalgrr-arch/ne-zapret/internal/cli"
	"github.com/van1dalgrr-arch/ne-zapret/internal/state"
)

func main() {
	cmd := flag.String("cmd", "", "команда: install/start/stop/status/update/proxy")
	hostsURL := flag.String("hosts-url", "", "URL для update (по умолчанию default)")
	hostsPath := flag.String("hosts-path", "", "путь hosts для update (по умолчанию config dir)")
	pidFlag := flag.Int("pid", 0, "PID для stop/status (иначе берётся из состояния)")
	flag.Parse()

	// exePath — этот бинарь (для install), proxyExePath — tpws-lite (start/proxy)
	exePath, _ := os.Executable()
	proxyExePath := func() string {
		base := filepath.Dir(exePath)
		p := filepath.Join(base, "tpws-lite")
		if _, err := os.Stat(p); err == nil {
			return p
		}
		// fallback: имя в PATH
		if lp, err := exec.LookPath("tpws-lite"); err == nil {
			return lp
		}
		return ""
	}

	// resolvePID возвращает PID из флага или из состояния.
	resolvePID := func(flagged int) (int, error) {
		if flagged != 0 {
			return flagged, nil
		}
		path, err := cli.StatePath()
		if err != nil {
			return 0, err
		}
		s, err := state.Load(path)
		if err != nil {
			return 0, err
		}
		if !s.Running || s.PID == 0 {
			return 0, fmt.Errorf("не запущен (нет PID в состоянии)")
		}
		return s.PID, nil
	}

	switch *cmd {
	case "install":
		if exePath == "" {
			slog.Error("exePath пуст")
			os.Exit(1)
		}
		if err := cli.Install(exePath); err != nil {
			slog.Error("install", "err", err)
			os.Exit(1)
		}
	case "start":
		p := proxyExePath()
		if p == "" {
			slog.Error("tpws-lite не найден рядом с zapret-lite")
			os.Exit(1)
		}
		if err := cli.Start(p); err != nil {
			slog.Error("start", "err", err)
			os.Exit(1)
		}
	case "stop":
		pid, err := resolvePID(*pidFlag)
		if err != nil {
			slog.Error("stop", "err", err)
			os.Exit(1)
		}
		if err := cli.Stop(pid); err != nil {
			slog.Error("stop", "err", err)
			os.Exit(1)
		}
		fmt.Printf("stopped PID %d\n", pid)
	case "status":
		pid, err := resolvePID(*pidFlag)
		if err != nil {
			slog.Info("not running")
			os.Exit(1)
		}
		if err := cli.Status(pid); err != nil {
			slog.Info("not running", "err", err)
			os.Exit(1)
		}
	case "update":
		if err := cli.Update(*hostsURL, *hostsPath); err != nil {
			slog.Error("update", "err", err)
			os.Exit(1)
		}
	case "proxy":
		p := proxyExePath()
		if p == "" {
			slog.Error("tpws-lite не найден рядом с zapret-lite")
			os.Exit(1)
		}
		if err := cli.Proxy(p); err != nil {
			slog.Error("proxy", "err", err)
			os.Exit(1)
		}
	case "uninstall":
		if err := cli.Uninstall("ne-zapret"); err != nil {
			slog.Error("uninstall", "err", err)
			os.Exit(1)
		}
	default:
		fmt.Printf("usage: zapret-lite -cmd <install|start|stop|status|update|proxy|uninstall>")
		if *cmd == "" {
			fmt.Println()
			os.Exit(2)
		}
		os.Exit(2)
	}
}
