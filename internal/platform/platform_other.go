//go:build !windows && !linux && !darwin

package platform

// SetAutoRun — заглушка для прочих платформ
func SetAutoRun(name string, exePath string) error {
	return nil
}

// RemoveAutoRun — заглушка для прочих платформ
func RemoveAutoRun(name string) error {
	return nil
}
