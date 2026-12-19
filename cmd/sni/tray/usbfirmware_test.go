package tray

import (
	"errors"
	"net/url"
	"testing"
	"time"

	"github.com/alttpo/snes-devices/devices"
)

func TestUSBFirmware(t *testing.T) {
	com8 := devices.DeviceDescriptor{Kind: "fxpakpro", DisplayName: "COM8 (1209:5A22)", Uri: url.URL{Path: "COM8"}}
	on := []devices.DeviceDescriptor{com8}

	answers := make(chan error, 10)
	asked := make(chan struct{}, 10)
	f := usbFirmware{read: func(devices.DeviceDescriptor) (string, error) {
		asked <- struct{}{}
		return "1.11.0", <-answers
	}}
	settle := func() {
		t.Helper()
		for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(time.Millisecond) {
			f.mu.Lock()
			p := f.ports["COM8"]
			busy := p != nil && p.reading
			f.mu.Unlock()
			if !busy {
				return
			}
			if time.Now().After(deadline) {
				t.Fatal("the reading never ended")
			}
		}
	}
	count := func(want int) {
		t.Helper()
		settle()
		if len(asked) != want {
			t.Fatalf("asked %d times, want %d", len(asked), want)
		}
	}
	start := time.Now()

	// the first try fails, the console is asked again a bit later, not at once
	answers <- errors.New("still starting")
	f.update(on, start)
	count(1)
	f.update(on, start.Add(2*time.Second))
	count(1)
	answers <- nil
	f.update(on, start.Add(firmwareRetry))
	count(2)
	if got := f.version(com8); got != "1.11.0" {
		t.Fatalf("version %q", got)
	}

	// known: not asked again
	f.update(on, start.Add(time.Hour))
	count(2)

	// plugged in again, maybe after an update: asked again
	f.update(nil, start.Add(time.Hour))
	if got := f.version(com8); got != "" {
		t.Fatalf("version %q of a console that is gone", got)
	}
	answers <- nil
	f.update(on, start.Add(time.Hour))
	count(3)

	// a console that never answers is left alone after a few tries
	f.update(nil, start)
	for i := 0; i < 10; i++ {
		if i < firmwareTries {
			answers <- errors.New("busy")
		}
		f.update(on, start.Add(time.Duration(2+i)*time.Hour))
		settle()
	}
	count(3 + firmwareTries)
}
