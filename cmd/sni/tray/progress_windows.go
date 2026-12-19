//go:build windows && !notray

package tray

import (
	"runtime"
	"sync"
	"syscall"
	"unsafe"

	"sni/services/transfers"
	"sni/util"
)

// The window that follows the files on their way to the card. It draws itself, so that it looks the same
// whatever version of the common controls Windows gives the program.

var (
	gdi32 = syscall.NewLazyDLL("gdi32.dll")

	procRegisterClassEx  = user32.NewProc("RegisterClassExW")
	procCreateWindowEx   = user32.NewProc("CreateWindowExW")
	procDefWindowProc    = user32.NewProc("DefWindowProcW")
	procDestroyWindow    = user32.NewProc("DestroyWindow")
	procShowWindow       = user32.NewProc("ShowWindow")
	procGetMessage       = user32.NewProc("GetMessageW")
	procTranslateMessage = user32.NewProc("TranslateMessage")
	procDispatchMessage  = user32.NewProc("DispatchMessageW")
	procPostQuitMessage  = user32.NewProc("PostQuitMessage")
	procSetTimer         = user32.NewProc("SetTimer")
	procInvalidateRect   = user32.NewProc("InvalidateRect")
	procBeginPaint       = user32.NewProc("BeginPaint")
	procEndPaint         = user32.NewProc("EndPaint")
	procFillRect         = user32.NewProc("FillRect")
	procDrawText         = user32.NewProc("DrawTextW")
	procGetClientRect    = user32.NewProc("GetClientRect")
	procAdjustWindowRect = user32.NewProc("AdjustWindowRectEx")
	procSystemParameters = user32.NewProc("SystemParametersInfoW")
	procGetDpiForSystem  = user32.NewProc("GetDpiForSystem")
	procLoadCursor       = user32.NewProc("LoadCursorW")

	procCreateSolidBrush   = gdi32.NewProc("CreateSolidBrush")
	procCreateFontIndirect = gdi32.NewProc("CreateFontIndirectW")
	procSelectObject       = gdi32.NewProc("SelectObject")
	procDeleteObject       = gdi32.NewProc("DeleteObject")
	procSetBkMode          = gdi32.NewProc("SetBkMode")
	procSetTextColor       = gdi32.NewProc("SetTextColor")

	kernel32            = syscall.NewLazyDLL("kernel32.dll")
	procGetModuleHandle = kernel32.NewProc("GetModuleHandleW")
)

type winRect struct{ left, top, right, bottom int32 }

type winMsg struct {
	hwnd    uintptr
	message uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	x, y    int32
}

type winPaint struct {
	hdc       uintptr
	erase     int32
	paint     winRect
	restore   int32
	incUpdate int32
	reserved  [32]byte
}

type winClass struct {
	size, style                        uint32
	wndProc                            uintptr
	clsExtra, wndExtra                 int32
	instance, icon, cursor, background uintptr
	menuName, className                *uint16
	iconSm                             uintptr
}

type logFont struct {
	height, width, escapement, orientation, weight int32
	italic, underline, strikeOut, charSet          byte
	outPrecision, clipPrecision, quality, pitch    byte
	faceName                                       [32]uint16
}

type nonClientMetrics struct {
	size                                   uint32
	borderWidth, scrollWidth, scrollHeight int32
	captionWidth, captionHeight            int32
	captionFont                            logFont
	smCaptionWidth, smCaptionHeight        int32
	smCaptionFont                          logFont
	menuWidth, menuHeight                  int32
	menuFont, statusFont, messageFont      logFont
	paddedBorderWidth                      int32
}

const progressClass = "SNIProgress"

var progressWindow struct {
	mu       sync.Mutex
	latest   transfers.Progress
	open     bool // a window is up, or being made
	hidden   bool // closed by hand: not opened again until there is nothing left to follow
	drawn    transfers.Progress
	font     uintptr
	dpi      int32
	register sync.Once
}

// ShowProgress follows the files being sent in a window. It returns at once.
func ShowProgress(p transfers.Progress) {
	if !running.Load() {
		return
	}
	setProgress(p)
}

func setProgress(p transfers.Progress) {
	w := &progressWindow
	w.mu.Lock()
	defer w.mu.Unlock()
	w.latest = p
	if !p.Showing {
		w.hidden = false
		return
	}
	if !w.open && !w.hidden {
		w.open = true
		go runProgressWindow()
	}
}

func utf16(s string) *uint16 {
	p, err := syscall.UTF16PtrFromString(s)
	if err != nil {
		p, _ = syscall.UTF16PtrFromString("?")
	}
	return p
}

// scaled turns a size meant for a plain screen into one for this screen.
func scaled(v int32) int32 { return v * progressWindow.dpi / 96 }

func runProgressWindow() {
	defer util.Recover()
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	w := &progressWindow
	instance, _, _ := procGetModuleHandle.Call(0)
	w.register.Do(func() {
		w.dpi = 96
		if procGetDpiForSystem.Find() == nil {
			if dpi, _, _ := procGetDpiForSystem.Call(); dpi != 0 {
				w.dpi = int32(dpi)
			}
		}
		// the font Windows uses for its own messages:
		var m nonClientMetrics
		m.size = uint32(unsafe.Sizeof(m))
		const spiGetNonClientMetrics = 0x29
		if ok, _, _ := procSystemParameters.Call(spiGetNonClientMetrics, uintptr(m.size), uintptr(unsafe.Pointer(&m)), 0); ok != 0 {
			w.font, _, _ = procCreateFontIndirect.Call(uintptr(unsafe.Pointer(&m.messageFont)))
		}
		const idcArrow = 32512
		cursor, _, _ := procLoadCursor.Call(0, idcArrow)
		class := winClass{
			wndProc:   syscall.NewCallback(progressProc),
			instance:  instance,
			cursor:    cursor,
			className: utf16(progressClass),
		}
		class.size = uint32(unsafe.Sizeof(class))
		_, _, _ = procRegisterClassEx.Call(uintptr(unsafe.Pointer(&class)))
	})

	const (
		wsCaption, wsSysMenu, wsMinimizeBox = 0x00C00000, 0x00080000, 0x00020000
		wsExTopmost                         = 0x8
		style                               = wsCaption | wsSysMenu | wsMinimizeBox
		swShowNoActivate                    = 4
		cwUseDefault                        = 0x80000000
	)
	r := winRect{right: scaled(380), bottom: scaled(96)}
	_, _, _ = procAdjustWindowRect.Call(uintptr(unsafe.Pointer(&r)), style, 0, wsExTopmost)
	x, y := uintptr(cwUseDefault), uintptr(cwUseDefault)
	if left, top, ok := overFileManager(r.right-r.left, r.bottom-r.top); ok {
		x, y = uintptr(left), uintptr(top)
	}
	hwnd, _, _ := procCreateWindowEx.Call(wsExTopmost,
		uintptr(unsafe.Pointer(utf16(progressClass))), uintptr(unsafe.Pointer(utf16(notifyCaption))),
		style, x, y, uintptr(r.right-r.left), uintptr(r.bottom-r.top),
		0, 0, instance, 0)
	if hwnd == 0 {
		w.mu.Lock()
		w.open = false
		w.mu.Unlock()
		return
	}
	// shown without taking the keyboard away from whatever is being used:
	_, _, _ = procShowWindow.Call(hwnd, swShowNoActivate)
	_, _, _ = procSetTimer.Call(hwnd, 1, 100, 0)

	var msg winMsg
	for {
		ret, _, _ := procGetMessage.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(ret) <= 0 {
			break
		}
		_, _, _ = procTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		_, _, _ = procDispatchMessage.Call(uintptr(unsafe.Pointer(&msg)))
	}

	w.mu.Lock()
	defer w.mu.Unlock()
	w.open = false
	// something new started just as the window was closing:
	if w.latest.Showing && !w.hidden {
		w.open = true
		go runProgressWindow()
	}
}

func progressProc(hwnd, message, wParam, lParam uintptr) uintptr {
	const wmDestroy, wmPaint, wmClose, wmTimer = 0x2, 0xF, 0x10, 0x113
	w := &progressWindow

	switch message {
	case wmTimer:
		w.mu.Lock()
		p, changed := w.latest, w.latest != w.drawn
		w.mu.Unlock()
		if !p.Showing {
			_, _, _ = procDestroyWindow.Call(hwnd)
		} else if changed {
			_, _, _ = procInvalidateRect.Call(hwnd, 0, 1)
		}
		return 0
	case wmClose:
		w.mu.Lock()
		w.hidden = w.latest.Showing
		w.mu.Unlock()
		_, _, _ = procDestroyWindow.Call(hwnd)
		return 0
	case wmDestroy:
		_, _, _ = procPostQuitMessage.Call(0)
		return 0
	case wmPaint:
		paintProgress(hwnd)
		return 0
	}
	ret, _, _ := procDefWindowProc.Call(hwnd, message, wParam, lParam)
	return ret
}

func paintProgress(hwnd uintptr) {
	w := &progressWindow
	w.mu.Lock()
	p := w.latest
	w.drawn = p
	w.mu.Unlock()

	var ps winPaint
	hdc, _, _ := procBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
	if hdc == 0 {
		return
	}
	defer procEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))

	fill := func(r winRect, color uintptr) {
		brush, _, _ := procCreateSolidBrush.Call(color)
		_, _, _ = procFillRect.Call(hdc, uintptr(unsafe.Pointer(&r)), brush)
		_, _, _ = procDeleteObject.Call(brush)
	}
	text := func(s string, r winRect, format uintptr) {
		u, err := syscall.UTF16FromString(s)
		if err != nil {
			return
		}
		_, _, _ = procDrawText.Call(hdc, uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)-1), uintptr(unsafe.Pointer(&r)), format)
	}

	var client winRect
	_, _, _ = procGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&client)))
	const white, black, grey, green = 0xFFFFFF, 0x000000, 0xE6E6E6, 0x25B006 // blue, green, red
	fill(client, white)

	if w.font != 0 {
		previous, _, _ := procSelectObject.Call(hdc, w.font)
		defer procSelectObject.Call(hdc, previous)
	}
	const transparent = 1
	_, _, _ = procSetBkMode.Call(hdc, transparent)
	_, _, _ = procSetTextColor.Call(hdc, black)

	const (
		dtRight, dtCenter, dtSingleLine, dtNoPrefix, dtPathEllipsis = 0x2, 0x1, 0x20, 0x800, 0x4000
	)
	margin := scaled(20)
	line := winRect{left: margin, top: scaled(18), right: client.right - margin, bottom: scaled(40)}
	text(progressText(p), line, dtSingleLine|dtNoPrefix|dtPathEllipsis)

	bar := winRect{left: margin, top: scaled(48), right: client.right - margin, bottom: scaled(64)}
	fill(bar, grey)
	done := bar
	done.right = bar.left + (bar.right-bar.left)*int32(p.Percent)/100
	fill(done, green)

	below := winRect{left: margin, top: scaled(70), right: client.right - margin, bottom: scaled(90)}
	text(progressPercent(p), below, dtSingleLine|dtNoPrefix|dtRight)
}
