//go:build darwin

package platform

// SetAutoRun — заглушка для macOS (автозапуск через launchd, пока не реализовано)
func SetAutoRun(name string, exePath string) error {
	return nil
}

// RemoveAutoRun — заглушка для macOS
func RemoveAutoRun(name string) error {
	return nil
}
