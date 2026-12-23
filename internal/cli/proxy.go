package cli

import (
	"fmt"
	"os/exec"
)

func Proxy(exePath string) error {
	cmd := exec.Command(exePath)
	cmd.Stdout = nil
	cmd.Stderr = nil

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start proxy: %w", err)
	}
	fmt.Printf("proxy started PID %d\n", cmd.Process.Pid)
	return nil
}
