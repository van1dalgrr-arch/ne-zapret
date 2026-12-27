//go:build windows

package platform

import (
	"fmt"
	"syscall"
	"unsafe"
)

const (
	hkeyCurrentUser = 0x80000001
	runKey          = `Software\Microsoft\Windows\CurrentVersion\Run`
	regSz           = 1      // REG_SZ
	keySetValue     = 0x0002 // KEY_SET_VALUE
)

// advapi32-функции через LazyDLL (stdlib, без x/sys).
var (
	advapi32            = syscall.NewLazyDLL("advapi32.dll")
	procRegOpenKeyExW   = advapi32.NewProc("RegOpenKeyExW")
	procRegSetValueExW  = advapi32.NewProc("RegSetValueExW")
	procRegDeleteValueW = advapi32.NewProc("RegDeleteValueW")
	procRegCloseKey     = advapi32.NewProc("RegCloseKey")
)

// regOpen открывает ключ и возвращает его handle (или ошибку).
func regOpen(subKey string) (syscall.Handle, error) {
	var h syscall.Handle
	path, err := syscall.UTF16PtrFromString(`HKEY_CURRENT_USER\` + subKey)
	if err != nil {
		return 0, err
	}
	r, _, err := procRegOpenKeyExW.Call(
		hkeyCurrentUser,
		uintptr(unsafe.Pointer(path)),
		0,
		keySetValue,
		uintptr(unsafe.Pointer(&h)),
	)
	if r != 0 {
		return 0, fmt.Errorf("RegOpenKeyEx: %w", err)
	}
	return h, nil
}

// regCloseKey закрывает handle.
func regCloseKey(h syscall.Handle) {
	_, _, _ = procRegCloseKey.Call(uintptr(h))
}

// setRegStr пишет строковое значение (REG_SZ).
func setRegStr(h syscall.Handle, name, value string) error {
	namePtr, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return err
	}
	valPtr, err := syscall.UTF16PtrFromString(value)
	if err != nil {
		return err
	}
	// REG_SZ: data = UTF-16 строка + терминатор, cbSize = байты
	data := unsafe.Pointer(valPtr)
	cbSize := uintptr((len(value) + 1) * 2) // +1 на '\0'
	r, _, err := procRegSetValueExW.Call(
		uintptr(h),
		uintptr(unsafe.Pointer(namePtr)),
		0,
		regSz,
		uintptr(data),
		cbSize,
	)
	if r != 0 {
		return fmt.Errorf("RegSetValueEx: %w", err)
	}
	return nil
}

// delRegStr удаляет строковое значение.
func delRegStr(h syscall.Handle, name string) error {
	namePtr, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return err
	}
	r, _, err := procRegDeleteValueW.Call(uintptr(h), uintptr(unsafe.Pointer(namePtr)))
	if r != 0 {
		return fmt.Errorf("RegDeleteValue: %w", err)
	}
	return nil
}

// SetAutoRun добавляет запись в HKCU\Run для автозапуска.
func SetAutoRun(name string, exePath string) error {
	h, err := regOpen(runKey)
	if err != nil {
		return err
	}
	defer regCloseKey(h)
	return setRegStr(h, name, exePath)
}

// RemoveAutoRun удаляет запись из HKCU\Run.
func RemoveAutoRun(name string) error {
	h, err := regOpen(runKey)
	if err != nil {
		return err
	}
	defer regCloseKey(h)
	return delRegStr(h, name)
}
