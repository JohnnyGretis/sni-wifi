//go:build windows && !notray

package tray

import (
	"runtime"
	"unsafe"
)

// canAskBeforeReset tells the menu to offer the reset items.
const canAskBeforeReset = true

// confirmQuestion asks yes or no, with "no" as the answer a stray Enter gives. The window is not titled like
// the message windows, which close one another.
func confirmQuestion(question string) bool {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	const mbYesNo, mbIconQuestion, mbDefButton2, mbTopmost, mbSetForeground = 0x4, 0x20, 0x100, 0x40000, 0x10000
	answer, _, _ := procMessageBox.Call(0,
		uintptr(unsafe.Pointer(utf16(question))), uintptr(unsafe.Pointer(utf16(notifyCaption+" - Reset"))),
		mbYesNo|mbIconQuestion|mbDefButton2|mbTopmost|mbSetForeground)
	const idYes = 6
	return answer == idYes
}
