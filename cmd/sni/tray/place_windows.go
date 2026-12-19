//go:build windows && !notray

package tray

import "unsafe"

// Where SNI's windows go: in the middle of the Super Nintendo File Manager when it is on screen, since that
// is where files are sent from, so they look like part of it.

var (
	procIsWindowVisible = user32.NewProc("IsWindowVisible")
	procIsIconic        = user32.NewProc("IsIconic")
	procGetWindowRect   = user32.NewProc("GetWindowRect")
)

const fileManagerTitle = "Super Nintendo File Manager"

// overFileManager is where the top left corner of a window of this size goes.
func overFileManager(width, height int32) (x, y int32, ok bool) {
	hwnd, _, _ := procFindWindowEx.Call(0, 0, 0, uintptr(unsafe.Pointer(utf16(fileManagerTitle))))
	if hwnd == 0 {
		return 0, 0, false
	}
	if visible, _, _ := procIsWindowVisible.Call(hwnd); visible == 0 {
		return 0, 0, false
	}
	if minimized, _, _ := procIsIconic.Call(hwnd); minimized != 0 {
		return 0, 0, false
	}
	var r winRect
	if done, _, _ := procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&r))); done == 0 {
		return 0, 0, false
	}
	return r.left + (r.right-r.left-width)/2, r.top + (r.bottom-r.top-height)/2, true
}
