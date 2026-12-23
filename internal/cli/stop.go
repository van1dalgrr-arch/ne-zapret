package cli

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
)

// StopByName останавливает процесс по имени.
func StopByName(name string) error {
	var cmd *exec.Cmd

	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("taskkill", "/F", "/IM", name)
	default:
		cmd = exec.Command("pkill", name)
	}

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("stop %s: %w", name, err)
	}

	fmt.Printf("stopped %s\n", name)
	return nil
}
