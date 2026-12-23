package cli

import (
	"fmt"
	"os"
	"os/exec"
)

// Start запускает TCP-прокси в фоновом режиме.
func Start(exePath string) error {
	cmd := exec.Command(exePath)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start process: %w", err)
	}

	fmt.Printf("started PID %d\n", cmd.Process.Pid)
	return nil
}

// Stop останавливает процесс по PID.
func Stop(pid int) error {
	proc, err := os.FindProcess(pid)
	if err != nil {
		return fmt.Errorf("find process: %w", err)
	}

	if err := proc.Kill(); err != nil {
		return fmt.Errorf("kill process: %w", err)
	}

	return nil
}
