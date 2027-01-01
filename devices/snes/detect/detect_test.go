package detect

import (
	"bytes"
	"errors"
	"log"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alttpo/snes-devices/devices"
)

// fakeDriver counts its searches, and how many of them run at the same time.
type fakeDriver struct {
	devices.Driver // nothing else is called
	search         func() ([]devices.DeviceDescriptor, error)

	searches, now, most atomic.Int32
}

func (f *fakeDriver) Detect() ([]devices.DeviceDescriptor, error) {
	f.searches.Add(1)
	if now := f.now.Add(1); now > f.most.Load() {
		f.most.Store(now)
	}
	defer f.now.Add(-1)
	return f.search()
}

func (f *fakeDriver) named(name string) devices.NamedDriver {
	return devices.NamedDriver{Name: name, Driver: f}
}

func one(name string) []devices.DeviceDescriptor {
	return []devices.DeviceDescriptor{{DisplayName: name}}
}

func TestOneSearchAtATimeForEachDriver(t *testing.T) {
	f := &fakeDriver{search: func() ([]devices.DeviceDescriptor, error) {
		time.Sleep(5 * time.Millisecond)
		return one("console"), nil
	}}
	stop := time.Now().Add(300 * time.Millisecond)
	var asked atomic.Int32
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for time.Now().Before(stop) {
				asked.Add(1)
				got, err := Devices(f.named("shared"))
				if err != nil || len(got) != 1 || got[0].DisplayName != "console" {
					t.Errorf("got %v, %v", got, err)
					return
				}
				got[0].DisplayName = "changed by one caller" // the others must not see it
			}
		}()
	}
	wg.Wait()
	if f.most.Load() != 1 {
		t.Errorf("%d searches at the same time", f.most.Load())
	}
	if f.searches.Load() >= asked.Load() {
		t.Errorf("%d searches for %d callers: none was shared", f.searches.Load(), asked.Load())
	}
}

func TestSearchThatNeverEndsHidesOnlyItsOwnDevices(t *testing.T) {
	var out bytes.Buffer
	log.SetOutput(&out)
	before := patience
	patience = 100 * time.Millisecond
	t.Cleanup(func() { log.SetOutput(os.Stderr); patience = before })

	release := make(chan struct{})
	stuck := &fakeDriver{search: func() ([]devices.DeviceDescriptor, error) { <-release; return one("late"), nil }}
	other := &fakeDriver{search: func() ([]devices.DeviceDescriptor, error) { return one("console"), nil }}

	// only the first list waits for it
	for i, limit := range []time.Duration{2 * time.Second, 50 * time.Millisecond, 50 * time.Millisecond} {
		start := time.Now()
		if got, err := Devices(stuck.named("stuck")); !errors.Is(err, ErrLate) || len(got) != 0 || time.Since(start) > limit {
			t.Errorf("list %d: %v, %v after %v", i+1, got, err, time.Since(start))
		}
		if got, err := Devices(other.named("other")); err != nil || len(got) != 1 {
			t.Errorf("list %d, the other driver: %v, %v", i+1, got, err)
		}
	}
	if stuck.searches.Load() != 1 {
		t.Errorf("%d searches pile up", stuck.searches.Load())
	}
	if got := strings.Count(out.String(), "has not ended"); got != 1 {
		t.Errorf("the log says it %d times:\n%s", got, out.String())
	}

	// once it ends, everything is as before
	close(release)
	for deadline := time.Now().Add(2 * time.Second); ; time.Sleep(time.Millisecond) {
		got, err := Devices(stuck.named("stuck"))
		if err == nil && len(got) == 1 && got[0].DisplayName == "late" {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("still %v, %v", got, err)
		}
	}
}

func TestErrorsAndPanicsAreReported(t *testing.T) {
	log.SetOutput(&bytes.Buffer{})
	t.Cleanup(func() { log.SetOutput(os.Stderr) })

	broken := errors.New("broken")
	for _, c := range []struct {
		search func() ([]devices.DeviceDescriptor, error)
		want   string
	}{
		{func() ([]devices.DeviceDescriptor, error) { return nil, broken }, "broken"},
		{func() ([]devices.DeviceDescriptor, error) { panic("oops") }, "faulty: oops"},
		{func() ([]devices.DeviceDescriptor, error) { return one("console"), nil }, ""},
	} {
		f := &fakeDriver{search: c.search}
		got, err := Devices(f.named("faulty"))
		switch {
		case c.want == "" && (err != nil || len(got) != 1):
			t.Errorf("after the failures: %v, %v", got, err)
		case c.want != "" && (err == nil || err.Error() != c.want || got != nil):
			t.Errorf("got %v, %v; want the error %q", got, err, c.want)
		}
	}
}
