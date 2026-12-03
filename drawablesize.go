package mobilegles

import (
	"runtime"
	"unsafe"
)

// ProbeFullClear paints the ENTIRE claimed surface (viewport w x h, scissor and
// stencil off) a distinctive colour, then reads one pixel near the top row and
// one near the bottom. If a 520x620 window's back buffer is really 520x380, the
// clear fills only the bottom 380 rows and the read at y=610 is outside it. This
// separates "the surface is smaller than the window" from "the surface is fine
// and the fragments are being rejected", which no existing instrument could tell
// apart because every one of them reads through the same glReadPixels.
func ProbeFullClear(w, h int32) (top, bottom uint32, ok bool) {
	if glClearColor == nil || glClear == nil || glReadPixels == nil {
		return 0, 0, false
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	glDisable(GL_SCISSOR_TEST)
	glDisable(0x0B90) // GL_STENCIL_TEST
	setViewport(0, 0, w, h)
	glClearColor(1, 0, 1, 1) // magenta
	glClear(GL_COLOR_BUFFER_BIT)
	var t, b [4]uint8
	glReadPixels(0, h-10, 1, 1, 0x1908, GL_UNSIGNED_BYTE, unsafe.Pointer(&t[0]))
	glReadPixels(0, 10, 1, 1, 0x1908, GL_UNSIGNED_BYTE, unsafe.Pointer(&b[0]))
	top = uint32(t[0])<<16 | uint32(t[1])<<8 | uint32(t[2])
	bottom = uint32(b[0])<<16 | uint32(b[1])<<8 | uint32(b[2])
	return top, bottom, true
}
