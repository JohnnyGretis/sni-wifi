// Package detect asks the drivers which devices are there, with one search at a time for each driver.
//
// Several parts of SNI look for devices at the same moment: the menu, every two seconds, and each application that
// asks for the list. The drivers are not all made for that: two searches for RetroArch that start together can leave
// one of them waiting for ever with the others behind it, and SNI then lists nothing at all until it is restarted.
package detect

import (
	"errors"
	"fmt"
	"log"
	"runtime/debug"
	"slices"
	"sync"
	"time"

	"github.com/alttpo/snes-devices/devices"
)

// ErrLate says that a search has not ended in time. The driver may have devices all the same: the ones of the other
// drivers are worth listing without them.
var ErrLate = errors.New("the search for devices takes too long")

// patience is how long a search may take before nobody waits for it any more. It goes on by itself. The longest one is
// the first search of the Wi-Fi driver: 2 s and a bit when there is no console.
var patience = 3 * time.Second

type search struct {
	started time.Time
	done    chan struct{} // closed when the search ends
	found   []devices.DeviceDescriptor
	err     error
	late    sync.Once
}

var (
	mu      sync.Mutex
	running = make(map[string]*search) // by name of the driver
)

// Devices returns what a driver finds. Callers that come while a search is running share its result.
func Devices(named devices.NamedDriver) ([]devices.DeviceDescriptor, error) {
	mu.Lock()
	s := running[named.Name]
	if s == nil {
		s = &search{started: time.Now(), done: make(chan struct{})}
		running[named.Name] = s
		go s.run(named)
	}
	mu.Unlock()

	late := time.NewTimer(patience - time.Since(s.started))
	defer late.Stop()
	select {
	case <-s.done:
		return slices.Clone(s.found), s.err
	case <-late.C:
		s.late.Do(func() {
			log.Printf("detect: the search for '%s' devices has not ended after %v: the others are listed without it\n", named.Name, patience)
		})
		return nil, ErrLate
	}
}

func (s *search) run(named devices.NamedDriver) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("detect: '%s' recovered from panic: %v\n%s\n", named.Name, r, debug.Stack())
			s.found, s.err = nil, fmt.Errorf("%s: %v", named.Name, r)
		}
		mu.Lock()
		delete(running, named.Name)
		mu.Unlock()
		close(s.done)
	}()
	s.found, s.err = named.Driver.Detect()
}
