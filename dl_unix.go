//go:build !windows

package mobilegles

import "github.com/ebitengine/purego"

func dlSymbol(handle uintptr, name string) uintptr {
	p, err := purego.Dlsym(handle, name)
	if err != nil {
		return 0
	}
	return p
}
