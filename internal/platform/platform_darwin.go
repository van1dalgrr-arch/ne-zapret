//go:build darwin

package platform

import (
	"fmt"
	"os"
	"os/exec"
)

// SetupPF пишет правило divert чтобы весь трафик 443 перенаправлялся через proxy.go
func SetupPF() error {
	pfConf := `
	divert-to 127.0.0.1 port 8080 proto tcp from any to port 443
	`

	if err := os.WriteFile("/etc/pf.anchors/ne-zapret", []byte(pfConf), 0o644); err != nil {
		return fmt.Errorf("write pf config %w", err)
	}

	if err := exec.Command("pfctl", "-e").Run(); err != nil {
		return fmt.Errorf("pfctl -e: %w", err)
	}

	if err := exec.Command("pfctl", "-f", "/etc/pf.anchors/ne-zapret").Run(); err != nil {
		return fmt.Errorf("pfctl -f: %w", err)
	}
	return nil
}

// teardownPF очистка и удаление всех правил
func TeardownPF() error {
	if err := exec.Command("pfctl", "-F", "all").Run(); err != nil {
		return fmt.Errorf("pfctl -F: %w", err)
	}
	if err := exec.Command("pfctl", "-d").Run(); err != nil {
		return fmt.Errorf("pfctl -d: %w", err)
	}

	return nil
}

// SetAutoRun — заглушка для macOS (автозапуск через launchd, пока не реализовано)
func SetAutoRun(name string, exePath string) error {
	return nil
}

// RemoveAutoRun — заглушка для macOS
func RemoveAutoRun(name string) error {
	return nil
}
