//go:build windows

package mobilegles

import "syscall"

func dlSymbol(handle uintptr, name string) uintptr {
	p, err := syscall.GetProcAddress(syscall.Handle(handle), name)
	if err != nil {
		return 0
	}
	return uintptr(p)
}
