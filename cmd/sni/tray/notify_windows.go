//go:build windows && !notray

package tray

import (
	"os"
	"runtime"
	"sync"
	"syscall"
	"unsafe"
)

var (
	user32                       = syscall.NewLazyDLL("user32.dll")
	procMessageBox               = user32.NewProc("MessageBoxW")
	procFindWindowEx             = user32.NewProc("FindWindowExW")
	procGetWindowThreadProcessId = user32.NewProc("GetWindowThreadProcessId")
	procPostMessage              = user32.NewProc("PostMessageW")
	procSetWindowsHookEx         = user32.NewProc("SetWindowsHookExW")
	procUnhookWindowsHookEx      = user32.NewProc("UnhookWindowsHookEx")
	procCallNextHookEx           = user32.NewProc("CallNextHookEx")
	procSetWindowPos             = user32.NewProc("SetWindowPos")
	procGetCurrentThreadID       = syscall.NewLazyDLL("kernel32.dll").NewProc("GetCurrentThreadId")
)

const notifyCaption = "SNI"

var notifyWindow = sync.OnceValue(func() *oneWindow {
	return newOneWindow(showMessageBox, dismissMessageBox)
})

// showNotification shows a message in a window of its own, on top of the others.
func showNotification(title, msg string) {
	notifyWindow().post(note{title: title, msg: msg})
}

func showMessageBox(n note) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	text, err := syscall.UTF16PtrFromString(n.title + "\n\n" + n.msg)
	if err != nil {
		return
	}
	caption, _ := syscall.UTF16PtrFromString(notifyCaption)
	const mbIconInformation, mbTopmost = 0x40, 0x40000
	defer placeNextWindow()()
	_, _, _ = procMessageBox.Call(0, uintptr(unsafe.Pointer(text)), uintptr(unsafe.Pointer(caption)), mbIconInformation|mbTopmost)
}

var (
	messageHook   uintptr // only one message box is made at a time
	messagePlacer = sync.OnceValue(func() uintptr { return syscall.NewCallback(placeOnActivate) })
)

// placeNextWindow moves the next window this thread opens over the File Manager: a message box chooses its
// own place otherwise. Call the returned function once the window is closed. The thread must be locked.
func placeNextWindow() func() {
	const whCBT = 5
	thread, _, _ := procGetCurrentThreadID.Call()
	messageHook, _, _ = procSetWindowsHookEx.Call(whCBT, messagePlacer(), 0, thread)
	return unplaceWindow
}

func unplaceWindow() {
	if messageHook != 0 {
		_, _, _ = procUnhookWindowsHookEx.Call(messageHook)
		messageHook = 0
	}
}

func placeOnActivate(code, hwnd, lParam uintptr) uintptr {
	ret, _, _ := procCallNextHookEx.Call(messageHook, code, hwnd, lParam)
	const hcbtActivate = 5
	if code != hcbtActivate {
		return ret
	}
	var r winRect
	if done, _, _ := procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&r))); done != 0 {
		if x, y, ok := overFileManager(r.right-r.left, r.bottom-r.top); ok {
			const swpNoSize, swpNoZOrder, swpNoActivate = 0x1, 0x4, 0x10
			_, _, _ = procSetWindowPos.Call(hwnd, 0, uintptr(x), uintptr(y), 0, 0, swpNoSize|swpNoZOrder|swpNoActivate)
		}
	}
	unplaceWindow() // once: it stays where the user drags it
	return ret
}

// dismissMessageBox closes this program's message box, and nobody else's.
func dismissMessageBox() {
	class, _ := syscall.UTF16PtrFromString("#32770")
	caption, _ := syscall.UTF16PtrFromString(notifyCaption)
	var hwnd uintptr
	for {
		hwnd, _, _ = procFindWindowEx.Call(0, hwnd, uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(caption)))
		if hwnd == 0 {
			return
		}
		var pid uint32
		_, _, _ = procGetWindowThreadProcessId.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
		if int(pid) == os.Getpid() {
			const wmClose = 0x10
			_, _, _ = procPostMessage.Call(hwnd, wmClose, 0, 0)
		}
	}
}
