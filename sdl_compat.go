package mobilegles

import (
	"unsafe"

	sdl "github.com/sixnineone/meui-sdl"
)

// Compatibility aliases while the GL backend switches to meui-sdl.
type (
	Window      = sdl.Window
	Event       = sdl.Event
	EventType   = sdl.EventType
	Keycode     = sdl.Keycode
	KeyMod      = sdl.KeyMod
	Touch       = sdl.Touch
	EventQueue  = sdl.EventQueue
	EventSource = sdl.EventSource
)

const (
	ButtonLeft              = sdl.ButtonLeft
	ButtonMiddle            = sdl.ButtonMiddle
	ButtonRight             = sdl.ButtonRight
	EventNone               = sdl.EventNone
	Key0                    = sdl.Key0
	Key1                    = sdl.Key1
	Key2                    = sdl.Key2
	Key3                    = sdl.Key3
	Key4                    = sdl.Key4
	Key5                    = sdl.Key5
	Key6                    = sdl.Key6
	Key7                    = sdl.Key7
	Key8                    = sdl.Key8
	Key9                    = sdl.Key9
	KeyA                    = sdl.KeyA
	KeyApostrophe           = sdl.KeyApostrophe
	KeyB                    = sdl.KeyB
	KeyBackslash            = sdl.KeyBackslash
	KeyBackspace            = sdl.KeyBackspace
	KeyC                    = sdl.KeyC
	KeyCloseBracket         = sdl.KeyCloseBracket
	KeyComma                = sdl.KeyComma
	KeyD                    = sdl.KeyD
	KeyDelete               = sdl.KeyDelete
	KeyDown                 = sdl.KeyDown
	KeyE                    = sdl.KeyE
	KeyEnd                  = sdl.KeyEnd
	KeyEnter                = sdl.KeyEnter
	KeyEqual                = sdl.KeyEqual
	KeyEscape               = sdl.KeyEscape
	KeyF                    = sdl.KeyF
	KeyF1                   = sdl.KeyF1
	KeyF10                  = sdl.KeyF10
	KeyF11                  = sdl.KeyF11
	KeyF12                  = sdl.KeyF12
	KeyF2                   = sdl.KeyF2
	KeyF3                   = sdl.KeyF3
	KeyF4                   = sdl.KeyF4
	KeyF5                   = sdl.KeyF5
	KeyF6                   = sdl.KeyF6
	KeyF7                   = sdl.KeyF7
	KeyF8                   = sdl.KeyF8
	KeyF9                   = sdl.KeyF9
	KeyG                    = sdl.KeyG
	KeyGrave                = sdl.KeyGrave
	KeyH                    = sdl.KeyH
	KeyHome                 = sdl.KeyHome
	KeyI                    = sdl.KeyI
	KeyInsert               = sdl.KeyInsert
	KeyJ                    = sdl.KeyJ
	KeyK                    = sdl.KeyK
	KeyL                    = sdl.KeyL
	KeyLeft                 = sdl.KeyLeft
	KeyLeftAlt              = sdl.KeyLeftAlt
	KeyLeftCtrl             = sdl.KeyLeftCtrl
	KeyLeftMeta             = sdl.KeyLeftMeta
	KeyLeftShift            = sdl.KeyLeftShift
	KeyM                    = sdl.KeyM
	KeyMinus                = sdl.KeyMinus
	KeyN                    = sdl.KeyN
	KeyO                    = sdl.KeyO
	KeyOpenBracket          = sdl.KeyOpenBracket
	KeyP                    = sdl.KeyP
	KeyPageDown             = sdl.KeyPageDown
	KeyPageUp               = sdl.KeyPageUp
	KeyPause                = sdl.KeyPause
	KeyPeriod               = sdl.KeyPeriod
	KeyQ                    = sdl.KeyQ
	KeyR                    = sdl.KeyR
	KeyRight                = sdl.KeyRight
	KeyRightAlt             = sdl.KeyRightAlt
	KeyRightCtrl            = sdl.KeyRightCtrl
	KeyRightMeta            = sdl.KeyRightMeta
	KeyRightShift           = sdl.KeyRightShift
	KeyS                    = sdl.KeyS
	KeySemicolon            = sdl.KeySemicolon
	KeySlash                = sdl.KeySlash
	KeySpace                = sdl.KeySpace
	KeyT                    = sdl.KeyT
	KeyTab                  = sdl.KeyTab
	KeyU                    = sdl.KeyU
	KeyUnknown              = sdl.KeyUnknown
	KeyUp                   = sdl.KeyUp
	KeyV                    = sdl.KeyV
	KeyW                    = sdl.KeyW
	KeyX                    = sdl.KeyX
	KeyY                    = sdl.KeyY
	KeyZ                    = sdl.KeyZ
	Keypad0                 = sdl.Keypad0
	Keypad1                 = sdl.Keypad1
	Keypad2                 = sdl.Keypad2
	Keypad3                 = sdl.Keypad3
	Keypad4                 = sdl.Keypad4
	Keypad5                 = sdl.Keypad5
	Keypad6                 = sdl.Keypad6
	Keypad7                 = sdl.Keypad7
	Keypad8                 = sdl.Keypad8
	Keypad9                 = sdl.Keypad9
	KeypadAsterisk          = sdl.KeypadAsterisk
	KeypadComma             = sdl.KeypadComma
	KeypadDot               = sdl.KeypadDot
	KeypadEnter             = sdl.KeypadEnter
	KeypadEquals            = sdl.KeypadEquals
	KeypadMinus             = sdl.KeypadMinus
	KeypadPercent           = sdl.KeypadPercent
	KeypadPlus              = sdl.KeypadPlus
	KeypadSlash             = sdl.KeypadSlash
	ModAlt                  = sdl.ModAlt
	ModCaps                 = sdl.ModCaps
	ModCtrl                 = sdl.ModCtrl
	ModMeta                 = sdl.ModMeta
	ModNone                 = sdl.ModNone
	ModNum                  = sdl.ModNum
	ModScroll               = sdl.ModScroll
	ModShift                = sdl.ModShift
	EventAppLowMemory       = sdl.EventAppLowMemory
	EventAppPause           = sdl.EventAppPause
	EventAppResume          = sdl.EventAppResume
	EventAppTerminating     = sdl.EventAppTerminating
	EventBack               = sdl.EventBack
	EventFileDrop           = sdl.EventFileDrop
	EventFocusGained        = sdl.EventFocusGained
	EventFocusLost          = sdl.EventFocusLost
	EventJoystickAxis       = sdl.EventJoystickAxis
	EventJoystickButtonDown = sdl.EventJoystickButtonDown
	EventJoystickButtonUp   = sdl.EventJoystickButtonUp
	EventJoystickHat        = sdl.EventJoystickHat
	EventKeyDown            = sdl.EventKeyDown
	EventKeyUp              = sdl.EventKeyUp
	EventMouseDown          = sdl.EventMouseDown
	EventMouseMove          = sdl.EventMouseMove
	EventMouseUp            = sdl.EventMouseUp
	EventMouseWheel         = sdl.EventMouseWheel
	EventOrientationChanged = sdl.EventOrientationChanged
	EventQuit               = sdl.EventQuit
	EventResize             = sdl.EventResize
	EventTextEditing        = sdl.EventTextEditing
	EventTextInput          = sdl.EventTextInput
	EventTouchCancel        = sdl.EventTouchCancel
	EventTouchDown          = sdl.EventTouchDown
	EventTouchMove          = sdl.EventTouchMove
	EventTouchUp            = sdl.EventTouchUp
)

func InitWindow(w, h int32) *Window { return sdl.InitWindow(w, h) }
func InitWindowError() error        { return sdl.InitWindowError() }
func GetMainWindow() *Window        { return sdl.GetMainWindow() }
func OpenWindowNamed(title string, w, h int32) (*Window, error) {
	return sdl.OpenWindowNamed(title, w, h)
}
func OpenWindowNamedInline(title string, w, h int32) (*Window, error) {
	return sdl.OpenWindowNamedInline(title, w, h)
}
func Shutdown()                                   { sdl.Shutdown() }
func ProcessEvents(w *Window)                     { sdl.ProcessEvents(w) }
func ProcessEventsAndDispatch(w *Window)          { sdl.ProcessEventsAndDispatch(w) }
func PumpAll()                                    { sdl.PumpAll() }
func SwapWindow()                                 { sdl.SwapWindow() }
func SetSwapInterval0()                           { sdl.SetSwapInterval0() }
func SetClipboardText(s string)                   { sdl.SetClipboardText(s) }
func GetClipboardText() string                    { return sdl.GetClipboardText() }
func SetCursorByName(s string)                    { sdl.SetCursorByName(s) }
func KnownCursorNames() []string                  { return sdl.KnownCursorNames() }
func WindowPos(w *Window) (int32, int32)          { return sdl.WindowPos(w) }
func WindowSize(w *Window) (int32, int32)         { return sdl.WindowSize(w) }
func WindowMaximized(w *Window) bool              { return sdl.WindowMaximized(w) }
func EffectiveSize(w *Window) (int32, int32)      { return sdl.EffectiveSize(w) }
func ResizeWindow(w *Window, width, height int32) { sdl.ResizeWindow(w, width, height) }
func MoveSDLWinBy(w *Window, x, y int32)          { sdl.MoveSDLWinBy(w, x, y) }
func MoveResizeSDLWin(w *Window, x, y, width, height int32) bool {
	return sdl.MoveResizeSDLWin(w, x, y, width, height)
}
func SetWindowSizeSDLWin(w *Window, width, height int32) bool {
	return sdl.SetWindowSizeSDLWin(w, width, height)
}
func SetFullscreen(w *Window, fullscreen bool)                  { sdl.SetFullscreen(w, fullscreen) }
func SetWindowHitHandler(w *Window, fn func(x, y int32) uint32) { sdl.SetWindowHitHandler(w, fn) }
func NoteResizeAck(w *Window, width, height int32)              { sdl.NoteResizeAck(w, width, height) }
func SizeProbe(w *Window)                                       { sdl.SizeProbe(w) }
func GlobalMousePos() (float32, float32)                        { return sdl.GlobalMousePos() }
func MouseLeftDown() bool                                       { return sdl.MouseLeftDown() }
func SetSensorHandler(fn func(uint32, [6]float32))              { sdl.SetSensorHandler(fn) }
func SetAppEventHandler(fn func(Event))                         { sdl.SetAppEventHandler(fn) }
func AppEventWatchAvailable() bool                              { return sdl.AppEventWatchAvailable() }
func AppEventWatchInstalled() bool                              { return sdl.AppEventWatchInstalled() }
func VideoDriver() string                                       { return sdl.VideoDriver() }
func EdgeZone(x, y, w, h float32) uint32                        { return sdl.EdgeZone(x, y, w, h) }
func RunHeadlessDemo(w *Window)                                 { sdl.RunHeadlessDemo(w) }

func ResetSizeProbe() { sdl.ResetSizeProbe() }

const (
	EdgeBot                                 = sdl.EdgeBot
	EdgeLeft                                = sdl.EdgeLeft
	EdgeNone                                = sdl.EdgeNone
	EdgeRight                               = sdl.EdgeRight
	EdgeTop                                 = sdl.EdgeTop
	SDL3_EVENT_APP_DID_BACKGROUND           = sdl.SDL3_EVENT_APP_DID_BACKGROUND
	SDL3_EVENT_APP_DID_FOREGROUND           = sdl.SDL3_EVENT_APP_DID_FOREGROUND
	SDL3_EVENT_APP_LOW_MEMORY               = sdl.SDL3_EVENT_APP_LOW_MEMORY
	SDL3_EVENT_APP_TERMINATING              = sdl.SDL3_EVENT_APP_TERMINATING
	SDL3_EVENT_APP_WILL_BACKGROUND          = sdl.SDL3_EVENT_APP_WILL_BACKGROUND
	SDL3_EVENT_APP_WILL_FOREGROUND          = sdl.SDL3_EVENT_APP_WILL_FOREGROUND
	SDL3_EVENT_DISPLAY_ORIENTATION          = sdl.SDL3_EVENT_DISPLAY_ORIENTATION
	SDL3_EVENT_DROP_BEGIN                   = sdl.SDL3_EVENT_DROP_BEGIN
	SDL3_EVENT_DROP_COMPLETE                = sdl.SDL3_EVENT_DROP_COMPLETE
	SDL3_EVENT_DROP_FILE                    = sdl.SDL3_EVENT_DROP_FILE
	SDL3_EVENT_DROP_POSITION                = sdl.SDL3_EVENT_DROP_POSITION
	SDL3_EVENT_DROP_TEXT                    = sdl.SDL3_EVENT_DROP_TEXT
	SDL3_EVENT_FINGER_CANCELED              = sdl.SDL3_EVENT_FINGER_CANCELED
	SDL3_EVENT_FINGER_DOWN                  = sdl.SDL3_EVENT_FINGER_DOWN
	SDL3_EVENT_FINGER_MOTION                = sdl.SDL3_EVENT_FINGER_MOTION
	SDL3_EVENT_FINGER_UP                    = sdl.SDL3_EVENT_FINGER_UP
	SDL3_EVENT_JOYSTICK_AXIS                = sdl.SDL3_EVENT_JOYSTICK_AXIS
	SDL3_EVENT_JOYSTICK_BALL                = sdl.SDL3_EVENT_JOYSTICK_BALL
	SDL3_EVENT_JOYSTICK_BUTTON_DOWN         = sdl.SDL3_EVENT_JOYSTICK_BUTTON_DOWN
	SDL3_EVENT_JOYSTICK_BUTTON_UP           = sdl.SDL3_EVENT_JOYSTICK_BUTTON_UP
	SDL3_EVENT_JOYSTICK_HAT                 = sdl.SDL3_EVENT_JOYSTICK_HAT
	SDL3_EVENT_KEYBOARD_ADDED               = sdl.SDL3_EVENT_KEYBOARD_ADDED
	SDL3_EVENT_KEYBOARD_REMOVED             = sdl.SDL3_EVENT_KEYBOARD_REMOVED
	SDL3_EVENT_KEYMAP_CHANGED               = sdl.SDL3_EVENT_KEYMAP_CHANGED
	SDL3_EVENT_KEY_DOWN                     = sdl.SDL3_EVENT_KEY_DOWN
	SDL3_EVENT_KEY_UP                       = sdl.SDL3_EVENT_KEY_UP
	SDL3_EVENT_MOUSE_ADDED                  = sdl.SDL3_EVENT_MOUSE_ADDED
	SDL3_EVENT_MOUSE_BUTTON_DOWN            = sdl.SDL3_EVENT_MOUSE_BUTTON_DOWN
	SDL3_EVENT_MOUSE_BUTTON_UP              = sdl.SDL3_EVENT_MOUSE_BUTTON_UP
	SDL3_EVENT_MOUSE_MOTION                 = sdl.SDL3_EVENT_MOUSE_MOTION
	SDL3_EVENT_MOUSE_REMOVED                = sdl.SDL3_EVENT_MOUSE_REMOVED
	SDL3_EVENT_MOUSE_WHEEL                  = sdl.SDL3_EVENT_MOUSE_WHEEL
	SDL3_EVENT_QUIT                         = sdl.SDL3_EVENT_QUIT
	SDL3_EVENT_SCREEN_KEYBOARD_HIDDEN       = sdl.SDL3_EVENT_SCREEN_KEYBOARD_HIDDEN
	SDL3_EVENT_SCREEN_KEYBOARD_SHOWN        = sdl.SDL3_EVENT_SCREEN_KEYBOARD_SHOWN
	SDL3_EVENT_SENSOR_UPDATE                = sdl.SDL3_EVENT_SENSOR_UPDATE
	SDL3_EVENT_TEXT_EDITING                 = sdl.SDL3_EVENT_TEXT_EDITING
	SDL3_EVENT_TEXT_EDITING_CANDIDATES      = sdl.SDL3_EVENT_TEXT_EDITING_CANDIDATES
	SDL3_EVENT_TEXT_INPUT                   = sdl.SDL3_EVENT_TEXT_INPUT
	SDL3_EVENT_WINDOW_CLOSE_REQUESTED       = sdl.SDL3_EVENT_WINDOW_CLOSE_REQUESTED
	SDL3_EVENT_WINDOW_DESTROYED             = sdl.SDL3_EVENT_WINDOW_DESTROYED
	SDL3_EVENT_WINDOW_DISPLAY_CHANGED       = sdl.SDL3_EVENT_WINDOW_DISPLAY_CHANGED
	SDL3_EVENT_WINDOW_DISPLAY_SCALE_CHANGED = sdl.SDL3_EVENT_WINDOW_DISPLAY_SCALE_CHANGED
	SDL3_EVENT_WINDOW_ENTER_FULLSCREEN      = sdl.SDL3_EVENT_WINDOW_ENTER_FULLSCREEN
	SDL3_EVENT_WINDOW_EXPOSED               = sdl.SDL3_EVENT_WINDOW_EXPOSED
	SDL3_EVENT_WINDOW_FOCUS_GAINED          = sdl.SDL3_EVENT_WINDOW_FOCUS_GAINED
	SDL3_EVENT_WINDOW_FOCUS_LOST            = sdl.SDL3_EVENT_WINDOW_FOCUS_LOST
	SDL3_EVENT_WINDOW_HDR_STATE_CHANGED     = sdl.SDL3_EVENT_WINDOW_HDR_STATE_CHANGED
	SDL3_EVENT_WINDOW_HIDDEN                = sdl.SDL3_EVENT_WINDOW_HIDDEN
	SDL3_EVENT_WINDOW_HIT_TEST              = sdl.SDL3_EVENT_WINDOW_HIT_TEST
	SDL3_EVENT_WINDOW_ICCPROF_CHANGED       = sdl.SDL3_EVENT_WINDOW_ICCPROF_CHANGED
	SDL3_EVENT_WINDOW_LEAVE_FULLSCREEN      = sdl.SDL3_EVENT_WINDOW_LEAVE_FULLSCREEN
	SDL3_EVENT_WINDOW_MAXIMIZED             = sdl.SDL3_EVENT_WINDOW_MAXIMIZED
	SDL3_EVENT_WINDOW_METAL_VIEW_RESIZED    = sdl.SDL3_EVENT_WINDOW_METAL_VIEW_RESIZED
	SDL3_EVENT_WINDOW_MINIMIZED             = sdl.SDL3_EVENT_WINDOW_MINIMIZED
	SDL3_EVENT_WINDOW_MOUSE_ENTER           = sdl.SDL3_EVENT_WINDOW_MOUSE_ENTER
	SDL3_EVENT_WINDOW_MOUSE_LEAVE           = sdl.SDL3_EVENT_WINDOW_MOUSE_LEAVE
	SDL3_EVENT_WINDOW_MOVED                 = sdl.SDL3_EVENT_WINDOW_MOVED
	SDL3_EVENT_WINDOW_OCCLUDED              = sdl.SDL3_EVENT_WINDOW_OCCLUDED
	SDL3_EVENT_WINDOW_PIXEL_SIZE_CHANGED    = sdl.SDL3_EVENT_WINDOW_PIXEL_SIZE_CHANGED
	SDL3_EVENT_WINDOW_RESIZED               = sdl.SDL3_EVENT_WINDOW_RESIZED
	SDL3_EVENT_WINDOW_RESTORED              = sdl.SDL3_EVENT_WINDOW_RESTORED
	SDL3_EVENT_WINDOW_SAFE_AREA_CHANGED     = sdl.SDL3_EVENT_WINDOW_SAFE_AREA_CHANGED
	SDL3_EVENT_WINDOW_SHOWN                 = sdl.SDL3_EVENT_WINDOW_SHOWN
	SDL3_GL_CONTEXT_MAJOR_VERSION           = sdl.SDL3_GL_CONTEXT_MAJOR_VERSION
	SDL3_GL_CONTEXT_MINOR_VERSION           = sdl.SDL3_GL_CONTEXT_MINOR_VERSION
	SDL3_GL_CONTEXT_PROFILE_ES              = sdl.SDL3_GL_CONTEXT_PROFILE_ES
	SDL3_GL_CONTEXT_PROFILE_MASK            = sdl.SDL3_GL_CONTEXT_PROFILE_MASK
	SDL3_GL_MULTISAMPLEBUFFERS              = sdl.SDL3_GL_MULTISAMPLEBUFFERS
	SDL3_GL_MULTISAMPLESAMPLES              = sdl.SDL3_GL_MULTISAMPLESAMPLES
	SDL3_GL_SHARE_WITH_CURRENT_CONTEXT      = sdl.SDL3_GL_SHARE_WITH_CURRENT_CONTEXT
	SDL3_INIT_VIDEO                         = sdl.SDL3_INIT_VIDEO
	SDL3_KMOD_CAPS                          = sdl.SDL3_KMOD_CAPS
	SDL3_KMOD_LALT                          = sdl.SDL3_KMOD_LALT
	SDL3_KMOD_LCTRL                         = sdl.SDL3_KMOD_LCTRL
	SDL3_KMOD_LGUI                          = sdl.SDL3_KMOD_LGUI
	SDL3_KMOD_LSHIFT                        = sdl.SDL3_KMOD_LSHIFT
	SDL3_KMOD_NUM                           = sdl.SDL3_KMOD_NUM
	SDL3_KMOD_RALT                          = sdl.SDL3_KMOD_RALT
	SDL3_KMOD_RCTRL                         = sdl.SDL3_KMOD_RCTRL
	SDL3_KMOD_RGUI                          = sdl.SDL3_KMOD_RGUI
	SDL3_KMOD_RSHIFT                        = sdl.SDL3_KMOD_RSHIFT
	SDL3_KMOD_SCROLL                        = sdl.SDL3_KMOD_SCROLL
	SDL3_SCANCODE_0                         = sdl.SDL3_SCANCODE_0
	SDL3_SCANCODE_1                         = sdl.SDL3_SCANCODE_1
	SDL3_SCANCODE_2                         = sdl.SDL3_SCANCODE_2
	SDL3_SCANCODE_3                         = sdl.SDL3_SCANCODE_3
	SDL3_SCANCODE_4                         = sdl.SDL3_SCANCODE_4
	SDL3_SCANCODE_5                         = sdl.SDL3_SCANCODE_5
	SDL3_SCANCODE_6                         = sdl.SDL3_SCANCODE_6
	SDL3_SCANCODE_7                         = sdl.SDL3_SCANCODE_7
	SDL3_SCANCODE_8                         = sdl.SDL3_SCANCODE_8
	SDL3_SCANCODE_9                         = sdl.SDL3_SCANCODE_9
	SDL3_SCANCODE_A                         = sdl.SDL3_SCANCODE_A
	SDL3_SCANCODE_APOSTROPHE                = sdl.SDL3_SCANCODE_APOSTROPHE
	SDL3_SCANCODE_B                         = sdl.SDL3_SCANCODE_B
	SDL3_SCANCODE_BACKSLASH                 = sdl.SDL3_SCANCODE_BACKSLASH
	SDL3_SCANCODE_BACKSPACE                 = sdl.SDL3_SCANCODE_BACKSPACE
	SDL3_SCANCODE_C                         = sdl.SDL3_SCANCODE_C
	SDL3_SCANCODE_COMMA                     = sdl.SDL3_SCANCODE_COMMA
	SDL3_SCANCODE_D                         = sdl.SDL3_SCANCODE_D
	SDL3_SCANCODE_DELETE                    = sdl.SDL3_SCANCODE_DELETE
	SDL3_SCANCODE_DOWN                      = sdl.SDL3_SCANCODE_DOWN
	SDL3_SCANCODE_E                         = sdl.SDL3_SCANCODE_E
	SDL3_SCANCODE_END                       = sdl.SDL3_SCANCODE_END
	SDL3_SCANCODE_EQUAL                     = sdl.SDL3_SCANCODE_EQUAL
	SDL3_SCANCODE_ESCAPE                    = sdl.SDL3_SCANCODE_ESCAPE
	SDL3_SCANCODE_F                         = sdl.SDL3_SCANCODE_F
	SDL3_SCANCODE_F1                        = sdl.SDL3_SCANCODE_F1
	SDL3_SCANCODE_F10                       = sdl.SDL3_SCANCODE_F10
	SDL3_SCANCODE_F11                       = sdl.SDL3_SCANCODE_F11
	SDL3_SCANCODE_F12                       = sdl.SDL3_SCANCODE_F12
	SDL3_SCANCODE_F2                        = sdl.SDL3_SCANCODE_F2
	SDL3_SCANCODE_F3                        = sdl.SDL3_SCANCODE_F3
	SDL3_SCANCODE_F4                        = sdl.SDL3_SCANCODE_F4
	SDL3_SCANCODE_F5                        = sdl.SDL3_SCANCODE_F5
	SDL3_SCANCODE_F6                        = sdl.SDL3_SCANCODE_F6
	SDL3_SCANCODE_F7                        = sdl.SDL3_SCANCODE_F7
	SDL3_SCANCODE_F8                        = sdl.SDL3_SCANCODE_F8
	SDL3_SCANCODE_F9                        = sdl.SDL3_SCANCODE_F9
	SDL3_SCANCODE_G                         = sdl.SDL3_SCANCODE_G
	SDL3_SCANCODE_GRAVE                     = sdl.SDL3_SCANCODE_GRAVE
	SDL3_SCANCODE_H                         = sdl.SDL3_SCANCODE_H
	SDL3_SCANCODE_HOME                      = sdl.SDL3_SCANCODE_HOME
	SDL3_SCANCODE_I                         = sdl.SDL3_SCANCODE_I
	SDL3_SCANCODE_INSERT                    = sdl.SDL3_SCANCODE_INSERT
	SDL3_SCANCODE_J                         = sdl.SDL3_SCANCODE_J
	SDL3_SCANCODE_K                         = sdl.SDL3_SCANCODE_K
	SDL3_SCANCODE_KP_0                      = sdl.SDL3_SCANCODE_KP_0
	SDL3_SCANCODE_KP_1                      = sdl.SDL3_SCANCODE_KP_1
	SDL3_SCANCODE_KP_2                      = sdl.SDL3_SCANCODE_KP_2
	SDL3_SCANCODE_KP_3                      = sdl.SDL3_SCANCODE_KP_3
	SDL3_SCANCODE_KP_4                      = sdl.SDL3_SCANCODE_KP_4
	SDL3_SCANCODE_KP_5                      = sdl.SDL3_SCANCODE_KP_5
	SDL3_SCANCODE_KP_6                      = sdl.SDL3_SCANCODE_KP_6
	SDL3_SCANCODE_KP_7                      = sdl.SDL3_SCANCODE_KP_7
	SDL3_SCANCODE_KP_8                      = sdl.SDL3_SCANCODE_KP_8
	SDL3_SCANCODE_KP_9                      = sdl.SDL3_SCANCODE_KP_9
	SDL3_SCANCODE_KP_COMMA                  = sdl.SDL3_SCANCODE_KP_COMMA
	SDL3_SCANCODE_KP_DIVIDE                 = sdl.SDL3_SCANCODE_KP_DIVIDE
	SDL3_SCANCODE_KP_ENTER                  = sdl.SDL3_SCANCODE_KP_ENTER
	SDL3_SCANCODE_KP_EQUALS                 = sdl.SDL3_SCANCODE_KP_EQUALS
	SDL3_SCANCODE_KP_MINUS                  = sdl.SDL3_SCANCODE_KP_MINUS
	SDL3_SCANCODE_KP_MULTIPLY               = sdl.SDL3_SCANCODE_KP_MULTIPLY
	SDL3_SCANCODE_KP_PERIOD                 = sdl.SDL3_SCANCODE_KP_PERIOD
	SDL3_SCANCODE_KP_PLUS                   = sdl.SDL3_SCANCODE_KP_PLUS
	SDL3_SCANCODE_L                         = sdl.SDL3_SCANCODE_L
	SDL3_SCANCODE_LALT                      = sdl.SDL3_SCANCODE_LALT
	SDL3_SCANCODE_LCTRL                     = sdl.SDL3_SCANCODE_LCTRL
	SDL3_SCANCODE_LEFT                      = sdl.SDL3_SCANCODE_LEFT
	SDL3_SCANCODE_LEFTBRACKET               = sdl.SDL3_SCANCODE_LEFTBRACKET
	SDL3_SCANCODE_LGUI                      = sdl.SDL3_SCANCODE_LGUI
	SDL3_SCANCODE_LSHIFT                    = sdl.SDL3_SCANCODE_LSHIFT
	SDL3_SCANCODE_M                         = sdl.SDL3_SCANCODE_M
	SDL3_SCANCODE_MINUS                     = sdl.SDL3_SCANCODE_MINUS
	SDL3_SCANCODE_N                         = sdl.SDL3_SCANCODE_N
	SDL3_SCANCODE_O                         = sdl.SDL3_SCANCODE_O
	SDL3_SCANCODE_P                         = sdl.SDL3_SCANCODE_P
	SDL3_SCANCODE_PAGEDOWN                  = sdl.SDL3_SCANCODE_PAGEDOWN
	SDL3_SCANCODE_PAGEUP                    = sdl.SDL3_SCANCODE_PAGEUP
	SDL3_SCANCODE_PAUSE                     = sdl.SDL3_SCANCODE_PAUSE
	SDL3_SCANCODE_PERIOD                    = sdl.SDL3_SCANCODE_PERIOD
	SDL3_SCANCODE_Q                         = sdl.SDL3_SCANCODE_Q
	SDL3_SCANCODE_R                         = sdl.SDL3_SCANCODE_R
	SDL3_SCANCODE_RALT                      = sdl.SDL3_SCANCODE_RALT
	SDL3_SCANCODE_RCTRL                     = sdl.SDL3_SCANCODE_RCTRL
	SDL3_SCANCODE_RETURN                    = sdl.SDL3_SCANCODE_RETURN
	SDL3_SCANCODE_RGUI                      = sdl.SDL3_SCANCODE_RGUI
	SDL3_SCANCODE_RIGHT                     = sdl.SDL3_SCANCODE_RIGHT
	SDL3_SCANCODE_RIGHTBRACKET              = sdl.SDL3_SCANCODE_RIGHTBRACKET
	SDL3_SCANCODE_RSHIFT                    = sdl.SDL3_SCANCODE_RSHIFT
	SDL3_SCANCODE_S                         = sdl.SDL3_SCANCODE_S
	SDL3_SCANCODE_SEMICOLON                 = sdl.SDL3_SCANCODE_SEMICOLON
	SDL3_SCANCODE_SLASH                     = sdl.SDL3_SCANCODE_SLASH
	SDL3_SCANCODE_SPACE                     = sdl.SDL3_SCANCODE_SPACE
	SDL3_SCANCODE_T                         = sdl.SDL3_SCANCODE_T
	SDL3_SCANCODE_TAB                       = sdl.SDL3_SCANCODE_TAB
	SDL3_SCANCODE_U                         = sdl.SDL3_SCANCODE_U
	SDL3_SCANCODE_UP                        = sdl.SDL3_SCANCODE_UP
	SDL3_SCANCODE_V                         = sdl.SDL3_SCANCODE_V
	SDL3_SCANCODE_W                         = sdl.SDL3_SCANCODE_W
	SDL3_SCANCODE_X                         = sdl.SDL3_SCANCODE_X
	SDL3_SCANCODE_Y                         = sdl.SDL3_SCANCODE_Y
	SDL3_SCANCODE_Z                         = sdl.SDL3_SCANCODE_Z
	SDL3_WINDOW_BORDERLESS                  = sdl.SDL3_WINDOW_BORDERLESS
	SDL3_WINDOW_FULLSCREEN                  = sdl.SDL3_WINDOW_FULLSCREEN
	SDL3_WINDOW_HIDDEN                      = sdl.SDL3_WINDOW_HIDDEN
	SDL3_WINDOW_OCCLUDED                    = sdl.SDL3_WINDOW_OCCLUDED
	SDL3_WINDOW_OPENGL                      = sdl.SDL3_WINDOW_OPENGL
	SDL3_WINDOW_RESIZABLE                   = sdl.SDL3_WINDOW_RESIZABLE
	SDL3_WINDOW_TRANSPARENT                 = sdl.SDL3_WINDOW_TRANSPARENT
	SDL_GL_CONTEXT_MAJOR_VERSION            = sdl.SDL_GL_CONTEXT_MAJOR_VERSION
	SDL_GL_CONTEXT_MINOR_VERSION            = sdl.SDL_GL_CONTEXT_MINOR_VERSION
	SDL_GL_CONTEXT_PROFILE_ES               = sdl.SDL_GL_CONTEXT_PROFILE_ES
	SDL_GL_CONTEXT_PROFILE_MASK             = sdl.SDL_GL_CONTEXT_PROFILE_MASK
	SDL_HITTEST_DRAGGABLE                   = sdl.SDL_HITTEST_DRAGGABLE
	SDL_HITTEST_NORMAL                      = sdl.SDL_HITTEST_NORMAL
	SDL_HITTEST_RESIZE_LEFT                 = sdl.SDL_HITTEST_RESIZE_LEFT
	SDL_HITTEST_RESIZE_TOPLEFT              = sdl.SDL_HITTEST_RESIZE_TOPLEFT
	SDL_INIT_VIDEO                          = sdl.SDL_INIT_VIDEO
	SDL_KEYDOWN                             = sdl.SDL_KEYDOWN
	SDL_KEYUP                               = sdl.SDL_KEYUP
	SDL_MOUSEBUTTONDOWN                     = sdl.SDL_MOUSEBUTTONDOWN
	SDL_MOUSEBUTTONUP                       = sdl.SDL_MOUSEBUTTONUP
	SDL_MOUSEMOTION                         = sdl.SDL_MOUSEMOTION
	SDL_QUIT                                = sdl.SDL_QUIT
	SDL_WINDOWEVENT                         = sdl.SDL_WINDOWEVENT
	SDL_WINDOW_OPENGL                       = sdl.SDL_WINDOW_OPENGL
	SDL_WINDOW_SHOWN                        = sdl.SDL_WINDOW_SHOWN
)

func PrimarySDLWindowPointer() unsafe.Pointer { return sdl.PrimarySDLWindowPointer() }
