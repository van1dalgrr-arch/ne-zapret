package cli

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/van1dalgrr-arch/ne-zapret/internal/platform"
)

// Install устанавливает приложение: копирует бинарь и настраивает автозапуск.
func Install(exePath string) error {
	destDir, err := os.UserConfigDir()
	if err != nil {
		return fmt.Errorf("get config dir: %w", err)
	}

	appDir := filepath.Join(destDir, "ne-zapret")
	if err := os.MkdirAll(appDir, 0755); err != nil {
		return fmt.Errorf("create app dir: %w", err)
	}

	destExe := filepath.Join(appDir, filepath.Base(exePath))

	// Копируем бинарь
	data, err := os.ReadFile(exePath)
	if err != nil {
		return fmt.Errorf("read exe: %w", err)
	}
	if err := os.WriteFile(destExe, data, 0755); err != nil {
		return fmt.Errorf("write exe: %w", err)
	}

	// Настраиваем автозапуск через платформенный код
	if err := platform.SetAutoRun("ne-zapret", destExe); err != nil {
		return fmt.Errorf("set autorun: %w", err)
	}

	fmt.Printf("installed to %s\n", destExe)
	return nil
}

// Uninstall удаляет приложение и автозапуск.
func Uninstall(name string) error {
	if err := platform.RemoveAutoRun(name); err != nil {
		return fmt.Errorf("remove autorun: %w", err)
	}
	return nil
}
