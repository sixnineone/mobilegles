//go:build !windows

package mobilegles

import (
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

const (
	glxWidth  = 0x801D // GLX_WIDTH
	glxHeight = 0x801E // GLX_HEIGHT
)

var (
	glxOnce sync.Once
	glxOK   bool

	glXGetCurrentDisplay  func() uintptr
	glXGetCurrentDrawable func() uintptr
	glXQueryDrawable      func(dpy, draw uintptr, attr int32, value unsafe.Pointer) int32
)

// loadGLX binds the three GLX symbols lazily. libGL is already open (SDL uses
// it for the context); its GLX entry points are what a GLX context was created
// through. A symbol that is missing leaves glxOK false and the probe reports
// "unavailable" rather than a zero size, so an absent instrument cannot be read
// as a measurement.
func loadGLX() bool {
	glxOnce.Do(func() {
		if libGL == 0 {
			return
		}
		dpySym, errDpy := purego.Dlsym(libGL, "glXGetCurrentDisplay")
		drwSym, errDrw := purego.Dlsym(libGL, "glXGetCurrentDrawable")
		qrySym, errQry := purego.Dlsym(libGL, "glXQueryDrawable")
		if errDpy != nil || errDrw != nil || errQry != nil {
			return
		}
		if dpySym == 0 || drwSym == 0 || qrySym == 0 {
			return
		}
		purego.RegisterFunc(&glXGetCurrentDisplay, dpySym)
		purego.RegisterFunc(&glXGetCurrentDrawable, drwSym)
		purego.RegisterFunc(&glXQueryDrawable, qrySym)
		glxOK = true
	})
	return glxOK
}

// GLXDrawableSize reports the size of the GLX drawable current on this thread,
// as the X server sees it. ok is false when the probe is unavailable (no GLX
// symbol, no current context, or the server refuses the query) - never silently
// (0,0,true).
func GLXDrawableSize() (int32, int32, bool) {
	if !loadGLX() {
		return 0, 0, false
	}
	dpy := glXGetCurrentDisplay()
	draw := glXGetCurrentDrawable()
	if dpy == 0 || draw == 0 {
		return 0, 0, false
	}
	var w, h uint32
	if glXQueryDrawable(dpy, draw, glxWidth, unsafe.Pointer(&w)) == 0 {
		return 0, 0, false
	}
	if glXQueryDrawable(dpy, draw, glxHeight, unsafe.Pointer(&h)) == 0 {
		return 0, 0, false
	}
	return int32(w), int32(h), true
}
