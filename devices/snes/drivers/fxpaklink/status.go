package fxpaklink

import (
	"fmt"
	"sync"
)

var (
	statusMu      sync.Mutex
	statusDrivers []*Driver
)

// Status says in one line per Link what SNI knows about it, for a menu or a tooltip. It is empty when the
// Wi-Fi driver is not in use. It only reports what the last check found and never reaches out to the Link.
func Status() []string {
	statusMu.Lock()
	drivers := append([]*Driver(nil), statusDrivers...)
	statusMu.Unlock()

	var lines []string
	for _, d := range drivers {
		lines = append(lines, d.statusLines()...)
	}
	return lines
}

func registerForStatus(d *Driver) {
	statusMu.Lock()
	defer statusMu.Unlock()
	statusDrivers = append(statusDrivers, d)
}

func (d *Driver) statusLines() []string {
	hosts := d.links()
	d.mu.Lock()
	defer d.mu.Unlock()

	lines := make([]string, 0, len(hosts))
	for _, host := range hosts {
		state := d.states[host]
		switch {
		case state == nil || !state.known:
			lines = append(lines, fmt.Sprintf("Wi-Fi: %s - looking for the console...", hostName(host)))
		case state.result.found:
			line := fmt.Sprintf("Wi-Fi: %s - console found", hostName(host))
			if v := linkVersion(host); v != "" {
				line += ", Link " + v
			}
			if v := firmwareOf(host); v != "" {
				line += ", firmware " + v
			}
			lines = append(lines, line)
		default:
			lines = append(lines, fmt.Sprintf("Wi-Fi: %s - console not found", hostName(host)))
		}
	}
	return lines
}

// linkVersion is the version number of the Link software last seen at a host, or "".
func linkVersion(host string) string {
	versionsMu.Lock()
	defer versionsMu.Unlock()
	return versionNumber(versions[host])
}
