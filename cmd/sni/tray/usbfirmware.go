package tray

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/alttpo/snes-devices/devices"
	"github.com/alttpo/snes-devices/protos/sni"
	"sni/util"
)

const (
	firmwareRetry = 10 * time.Second // the cart may still be starting up
	firmwareTries = 3
)

// usbFirmware asks each FX Pak Pro on USB for its firmware version, once per time it is plugged in.
type usbFirmware struct {
	read func(devices.DeviceDescriptor) (string, error)

	mu    sync.Mutex
	ports map[string]*firmwarePort
}

type firmwarePort struct {
	version string
	reading bool
	tries   int
	retryAt time.Time
}

// update takes what was detected just now: it forgets the consoles that are gone, and asks the new ones.
func (f *usbFirmware) update(descs []devices.DeviceDescriptor, now time.Time) {
	f.mu.Lock()
	defer f.mu.Unlock()

	present := make(map[string]*firmwarePort)
	for _, d := range descs {
		if d.Kind != "fxpakpro" {
			continue
		}
		p := f.ports[d.Uri.Path]
		if p == nil {
			p = &firmwarePort{}
		}
		present[d.Uri.Path] = p

		if p.version != "" || p.reading || p.tries >= firmwareTries || now.Before(p.retryAt) {
			continue
		}
		p.reading = true
		p.tries++
		p.retryAt = now.Add(firmwareRetry)
		go f.ask(d, p)
	}
	f.ports = present
}

func (f *usbFirmware) ask(d devices.DeviceDescriptor, p *firmwarePort) {
	defer util.Recover()

	version, err := f.read(d)
	version = strings.TrimSpace(version)

	f.mu.Lock()
	defer f.mu.Unlock()
	p.reading = false
	port, _, _ := strings.Cut(d.DisplayName, " (")
	switch {
	case err != nil:
		log.Printf("tray: could not read the firmware version of the FX Pak Pro on %s: %v\n", port, err)
	case version != "":
		p.version = version
		log.Printf("tray: the FX Pak Pro on %s has firmware %s\n", port, version)
	}
}

// version is the firmware version read from a console, or "" while it is not known.
func (f *usbFirmware) version(d devices.DeviceDescriptor) string {
	f.mu.Lock()
	defer f.mu.Unlock()
	if p := f.ports[d.Uri.Path]; p != nil {
		return p.version
	}
	return ""
}

// readFirmware asks through the same connection the applications use. They name a console by the text of its
// address, so the address goes through text here too: otherwise the port would be opened a second time.
func readFirmware(d devices.DeviceDescriptor) (string, error) {
	uri, err := url.Parse(d.Uri.String())
	if err != nil {
		return "", err
	}
	driver, ok := devices.DriverByName("fxpakpro")
	if !ok {
		return "", errors.New("the USB driver is not enabled")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	values, err := driver.Device(uri).FetchFields(ctx, sni.Field_DeviceVersion)
	if err != nil {
		return "", err
	}
	if len(values) == 0 {
		return "", fmt.Errorf("no answer")
	}
	return values[0], nil
}
