package grpcimpl

import (
	"context"
	"net/url"
	"testing"
	"time"

	"github.com/alttpo/snes-devices/devices"
	"github.com/alttpo/snes-devices/protos/sni"
)

type fakeDriver struct {
	devices.Driver // nothing else is called
	kind           string
	detect         func() ([]devices.DeviceDescriptor, error)
}

func (f fakeDriver) Kind() string                                { return f.kind }
func (f fakeDriver) Detect() ([]devices.DeviceDescriptor, error) { return f.detect() }

func TestADriverThatHangsDoesNotHideTheOthers(t *testing.T) {
	release := make(chan struct{})
	defer close(release)
	devices.Register("hangs", fakeDriver{kind: "a", detect: func() ([]devices.DeviceDescriptor, error) { <-release; return nil, nil }})
	devices.Register("works", fakeDriver{kind: "b", detect: func() ([]devices.DeviceDescriptor, error) {
		return []devices.DeviceDescriptor{{Uri: url.URL{Scheme: "works", Host: "console"}, Kind: "b"}}, nil
	}})

	// the first list gives the search a few seconds, the next ones do not
	for i, limit := range []time.Duration{10 * time.Second, 500 * time.Millisecond} {
		start := time.Now()
		got, err := (&DevicesService{}).ListDevices(context.Background(), &sni.DevicesRequest{})
		if err != nil || len(got.GetDevices()) != 1 || got.Devices[0].Uri != "works://console" || time.Since(start) > limit {
			t.Errorf("list %d: %v, %v after %v", i+1, got, err, time.Since(start))
		}
	}
}
