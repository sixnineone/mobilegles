//go:build windows

package mobilegles

// Windows uses SDL_GL_GetProcAddress for every entry point; there is no EGL or
// libGLES to preload. The renderer loads GL after SDL creates the context.
func doInit() error { return nil }
