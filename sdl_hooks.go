package mobilegles

import sdl "github.com/sixnineone/meui-sdl"

// The window layer lives in meui-sdl. The GL renderer installs its state and
// context hooks once, before a window is created.
func init() {
	sdl.InvalidateGLStateCache = InvalidateGLStateCache
	sdl.ApplyBaseContextState = applyBaseContextState
	sdl.FlushBatches = flushBatches
	sdl.GLFinish = func() {
		if glFinish != nil {
			glFinish()
		}
	}
	sdl.GLGetIntegerv = func(pname uint32, data uintptr) {
		if glGetIntegerv != nil {
			glGetIntegerv(pname, data)
		}
	}
	sdl.LoadGL3Functions = loadGL3Functions
	sdl.LoadGLFunctions = func() { _ = loadGLFunctions() }
	sdl.SetScreenSize = SetScreenSize
}

// Compatibility helpers for the renderer's existing call sites.
func GetGL3ProcAddress(name string) uintptr { return sdl.GetGL3ProcAddress(name) }
func sdlError() string                      { return sdl.Error() }
