package cli

import (
	"fmt"
	"os"
	"syscall"
)

func Status(pid int) error {
	proc, err := os.FindProcess(pid)
	if err != nil {
		return fmt.Errorf("find procces: %w", err)
	}

	err = proc.Signal(syscall.Signal(0))
	if err != nil {
		return fmt.Errorf("not running: %w", err)
	}

	fmt.Printf("PID %d is running\n", pid)
	return nil
}
