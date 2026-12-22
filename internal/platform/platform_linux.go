//go:build linux

package platform

import (
	"fmt"
	"os"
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

	_, err = fmt.Fprintf(
		f,
		"[Unit]\nDescription=ne-zapret service\n\n[Service]\nExecStart=%s\nRestart=always\n\n[Install]\nWantedBy=default.target\n",
		exePath,
	)
	if err != nil {
		return err
	}
	return nil
}
