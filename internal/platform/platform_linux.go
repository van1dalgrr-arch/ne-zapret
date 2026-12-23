//go:build linux

package platform

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

func InstallService(name, exePath string) error {
	home, _ := os.UserHomeDir()
	dir := filepath.Join(home, ".config", "systemd", "user")
	os.MkdirAll(dir, 0o755)

	unitFile := filepath.Join(dir, name+".service")
	f, err := os.Create(unitFile)
	if err != nil {
		return err
	}
	defer f.Close()

	_, err = fmt.Fprintf(f,
		"[Unit]\nDescription=ne-zapret service\n\n[Service]\nExecStart=%s\nRestart=always\n\n[Install]\nWantedBy=default.target\n",
		exePath)
	if err != nil {
		return err
	}

	exec.Command("systemctl", "--user", "daemon-reload").Run()
	exec.Command("systemctl", "--user", "enable", name).Run()
	return nil
}

func SetAutoRun(name string, exePath string) error {
	return InstallService(name, exePath)
}

func RemoveAutoRun(name string) error {
	exec.Command("systemctl", "--user", "disable", name).Run()
	return nil
}
