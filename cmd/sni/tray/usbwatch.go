package tray

import (
	"sync"
	"time"

	"github.com/alttpo/snes-devices/devices"
)

// usbLostAfter is how long an FX Pak Pro must stay away before people are told, so that a port which only
// blinks says nothing.
const usbLostAfter = 5 * time.Second

// usbWatch follows whether an FX Pak Pro is plugged in over USB, and has something to say when one that was
// there stays away, then when it is back.
type usbWatch struct {
	mu        sync.Mutex
	seen      bool
	goneSince time.Time
	lostShown bool
}

// update takes what was detected just now, and returns the message to show, if any.
func (w *usbWatch) update(descs []devices.DeviceDescriptor, now time.Time) (title, msg string) {
	present := false
	for _, d := range descs {
		if d.Kind == "fxpakpro" {
			present = true
			break
		}
	}

	w.mu.Lock()
	defer w.mu.Unlock()
	if present {
		w.seen, w.goneSince = true, time.Time{}
		if w.lostShown {
			w.lostShown = false
			return "Console found again", "SNI sees the console on USB again."
		}
		return "", ""
	}
	if !w.seen || w.lostShown {
		return "", ""
	}
	if w.goneSince.IsZero() {
		w.goneSince = now
	}
	if now.Sub(w.goneSince) < usbLostAfter {
		return "", ""
	}
	w.lostShown = true
	return "Console lost over USB", "SNI no longer sees the console. Check that the console is on and that the USB cable is plugged in."
}
