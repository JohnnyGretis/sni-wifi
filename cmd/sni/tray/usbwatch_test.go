package tray

import (
	"testing"
	"time"

	"github.com/alttpo/snes-devices/devices"
)

func TestUSBWatch(t *testing.T) {
	on := []devices.DeviceDescriptor{{Kind: "fxpakpro"}}
	other := []devices.DeviceDescriptor{{Kind: "retroarch"}}
	start := time.Now()

	var w usbWatch
	step := func(second int, descs []devices.DeviceDescriptor, want string) {
		t.Helper()
		if got, _ := w.update(descs, start.Add(time.Duration(second)*time.Second)); got != want {
			t.Fatalf("at %d s: %q, want %q", second, got, want)
		}
	}

	// a console that was never there is not lost
	step(0, nil, "")
	step(60, nil, "")

	// finding it the first time is not news
	step(62, on, "")

	// a port that blinks says nothing, and the wait starts over
	step(64, nil, "")
	step(66, nil, "")
	step(68, on, "")
	step(70, nil, "")
	step(74, nil, "")

	// gone long enough: said once. Another kind of device does not count as the console.
	step(75, other, "Console lost over USB")
	step(77, nil, "")
	step(300, nil, "")

	// and back: said once
	step(302, on, "Console found again")
	step(304, on, "")

	// it can happen again
	step(306, nil, "")
	step(312, nil, "Console lost over USB")
}
