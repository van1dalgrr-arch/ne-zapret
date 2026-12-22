//go:build windows

package platform

import (
	"syscall"
	"unsafe"
)

const (
	hkeyCurrentUser = 0x80000001
	runKey          = `Software\Microsoft\Windows\CurrentVersion\Run`
	regSz           = 1
	keySetValue     = 0x0002
)

func regOpen(subKey string) (syscall.Handle, error) {
	var h syscall.Handle
	err := syscall.RegOpenKeyEx(hkeyCurrentUser, syscall.StringToUTF16Ptr(subKey), 0, keySetValue, &h)
	if err != nil {
		return 0, err
	}
	return h, nil
}

func setRegStr(h syscall.Handle, name, value string) error {
	val := syscall.StringToUTF16Ptr(value)
	return syscall.RegSetValueEx(h, syscall.StringToUTF16Ptr(name), 0, regSz, val, uintptr(len(val)*2))
}

func delRegStr(h syscall.Handle, name string) error {
	return syscall.RegDeleteValue(h, syscall.StringToUTF16Ptr(name))
}

// SetAutoRun добавляет запись в HKCU\Run для автозапуска.
func SetAutoRun(name string, exePath string) error {
	h, err := regOpen(runKey)
	if err != nil {
		return err
	}
	defer syscall.RegCloseKey(h)
	return setRegStr(h, name, exePath)
}

// RemoveAutoRun удаляет запись из HKCU\Run.
func RemoveAutoRun(name string) error {
	h, err := regOpen(runKey)
	if err != nil {
		return err
	}
	defer syscall.RegCloseKey(h)
	return delRegStr(h, name)
}
