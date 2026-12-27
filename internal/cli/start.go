package cli

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/van1dalgrr-arch/ne-zapret/internal/state"
)

// StatePath возвращает путь файла состояния PID (публично для CLI).
func StatePath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "ne-zapret", "pid"), nil
}

// statePath возвращает путь файла состояния PID.
func statePath() (string, error) {
	return StatePath()
}

// Start запускает TCP-прокси в фоновом (detached) режиме и сохраняет PID.
func Start(exePath string) error {
	cmd := exec.Command(exePath)
	// Отвязываем stdio, чтобы дочерний процесс пережил завершение CLI.
	devnull, err := os.OpenFile(os.DevNull, os.O_RDWR, 0)
	if err != nil {
		return fmt.Errorf("open devnull: %w", err)
	}
	defer devnull.Close()
	cmd.Stdin = devnull
	cmd.Stdout = devnull
	cmd.Stderr = devnull

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start process: %w", err)
	}
	pid := cmd.Process.Pid
	// Не ждём ребёнка: оставляем его как демон (Release, чтобы Go не waited-ил).
	_ = cmd.Process.Release()

	path, err := statePath()
	if err == nil {
		_ = state.Save(path, &state.State{PID: pid, Running: true})
	}

	fmt.Printf("started PID %d\n", pid)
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

	// очищаем PID в состоянии (если он этот)
	if path, err := statePath(); err == nil {
		if s, err := state.Load(path); err == nil && s.PID == pid {
			_ = state.Save(path, &state.State{})
		}
	}

	return nil
}
