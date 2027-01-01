// Package fxpaklink is an SNI driver for an FX Pak Pro or SD2SNES reached over the local network through a
// Wi-Fi link that serves the usb2snes websocket protocol, such as the ESP32-S3 sd2snes+ Link
// (https://sd2snes.ludufre.com/link/).
package fxpaklink

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/alttpo/snes-devices/devices"
	"github.com/alttpo/snes-devices/protos/sni"
	"sni/cmd/sni/config"
)

const (
	driverName = "fxpaklink"

	// DefaultHosts is the name a sd2snes+ Link has until its owner changes it. As the setting, which SNI writes in
	// everybody's settings file, it means that nobody chose a Link: whatever Links there are will do.
	DefaultHosts = "sd2snes.local:23074"
	defaultPort  = "23074"
)

var (
	// where the driver's own lookup of the name does not work, that of the system may take several seconds the
	// first time (over 4 s measured on Windows), so a probe is given much longer than Detect is willing to wait
	// for it.
	probeTimeout = 10 * time.Second
	// how long Detect waits for a probe, from the start of that probe: the very first one of a host, one of a
	// link that was there the last time, and one of a link that was not. A link that is there answers within a
	// fraction of a second. A probe that takes longer carries on, and its result is reported by a later Detect.
	firstWait   = 2 * time.Second
	refreshWait = 700 * time.Millisecond
	absentWait  = 400 * time.Millisecond
	// how long a detection result is reused. Applications ask for the device list often, and a link that is
	// absent costs a connection attempt each time. A console that is starting, or a Link that is busy, says
	// it has no cartridge for a moment: an application that asks then finds nothing, so look again soon.
	foundTTL   = 2 * time.Second
	missingTTL = 3 * time.Second
)

var driverCapabilities = []sni.DeviceCapability{
	sni.DeviceCapability_ReadMemory,
	sni.DeviceCapability_WriteMemory,
	sni.DeviceCapability_ResetSystem,
	sni.DeviceCapability_ResetToMenu,
	sni.DeviceCapability_FetchFields,
	sni.DeviceCapability_ReadDirectory,
	sni.DeviceCapability_MakeDirectory,
	sni.DeviceCapability_RemoveFile,
	sni.DeviceCapability_RenameFile,
	sni.DeviceCapability_PutFile,
	sni.DeviceCapability_GetFile,
	sni.DeviceCapability_BootFile,
}

type probeResult struct {
	found   bool
	expires time.Time
	err     string
}

type hostState struct {
	known   bool
	result  probeResult
	running chan struct{} // closed when the probe in progress ends, nil when there is none
	started time.Time     // when the last probe started

	// lostGen counts changes of presence, so a wait to report a lost console is abandoned when it comes back.
	lostGen   int
	lostShown bool // whether people were told the console is lost
}

type Driver struct {
	container devices.DeviceContainer
	hosts     []string    // the Links of the settings
	search    *linkSearch // finds the Links when the settings do not choose any, nil otherwise

	// mu guards the detection state, which several services may ask for at once.
	mu     sync.Mutex
	states map[string]*hostState

	// opened holds the device of each host. The container checks for an open device and opens one in two
	// steps, so applications that start together can each have one opened; they must still get the same
	// device, or the ones the container forgets keep a connection to the Link open for good.
	openedMu sync.Mutex
	opened   map[string]*Device
}

func newDriver(hosts []string) *Driver {
	d := &Driver{hosts: hosts, states: make(map[string]*hostState), opened: make(map[string]*Device)}
	d.container = devices.NewDeviceDriverContainer(d.openDevice)
	return d
}

func (d *Driver) DisplayOrder() int { return 1 }

func (d *Driver) DisplayName() string { return "FX Pak Pro / SD2SNES (Wi-Fi)" }

func (d *Driver) DisplayDescription() string {
	return "Connect to an FX Pak Pro or SD2SNES through a Wi-Fi link"
}

func (d *Driver) Kind() string { return driverName }

func (d *Driver) HasCapabilities(capabilities ...sni.DeviceCapability) (bool, error) {
	return devices.CheckCapabilities(capabilities, driverCapabilities)
}

// Detect reports the Links that currently answer and have a cartridge: those of the settings, or else those that the
// network knows.
func (d *Driver) Detect() ([]devices.DeviceDescriptor, error) {
	if d.search == nil {
		return d.present(d.hosts), nil
	}
	d.search.refresh()
	if known := d.search.hosts(); len(known) > 0 {
		return d.present(known), nil
	}

	// No Link said where it is. It may be about to, or the network may not let the driver ask: the system then knows
	// how to reach the usual name. Try both at once.
	usual := make(chan []devices.DeviceDescriptor, 1)
	go func() { usual <- d.present(d.hosts) }()
	d.search.settle()
	if found := d.present(d.search.hosts()); len(found) > 0 {
		return found, nil
	}
	found := <-usual
	if len(found) == 0 {
		// the first answer of a Link may have been lost, and the next one have come in the meantime
		return d.present(d.search.hosts()), nil
	}
	if addr, ok := rememberedAddress(d.hosts[0]); ok {
		d.search.note(d.hosts[0], addr)
	}
	return found, nil
}

// links lists the Links to talk about: those of the settings, or those found on the network once there are any.
func (d *Driver) links() []string {
	if d.search != nil {
		if found := d.search.hosts(); len(found) > 0 {
			return found
		}
	}
	return d.hosts
}

// present reports those of the hosts that currently answer and have a cartridge.
func (d *Driver) present(hosts []string) []devices.DeviceDescriptor {
	results := make([]probeResult, len(hosts))
	var wg sync.WaitGroup
	for i, host := range hosts {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results[i] = d.check(host)
		}()
	}
	wg.Wait()

	devs := make([]devices.DeviceDescriptor, 0, len(hosts))
	for i, host := range hosts {
		if !results[i].found {
			continue
		}
		if d.search != nil {
			d.search.answered(host)
		}
		devs = append(devs, devices.DeviceDescriptor{
			Uri:                 url.URL{Scheme: driverName, Host: host},
			DisplayName:         fmt.Sprintf("FX Pak Pro Wi-Fi (%s)", host),
			Kind:                driverName,
			Capabilities:        driverCapabilities[:],
			DefaultAddressSpace: sni.AddressSpace_FxPakPro,
			System:              "snes",
		})
	}
	return devs
}

// check returns the recent state of a host, starting a probe when that state is too old.
func (d *Driver) check(host string) probeResult {
	d.mu.Lock()
	state := d.stateOf(host)
	if state.known && time.Now().Before(state.result.expires) {
		defer d.mu.Unlock()
		return state.result
	}

	if state.running == nil {
		done := make(chan struct{})
		state.running, state.started = done, time.Now()
		go func() {
			result := d.probe(host)

			d.mu.Lock()
			defer d.mu.Unlock()
			d.watchPresence(host, state, state.known && state.result.found, result.found)
			// log changes only, so an absent link does not fill the log:
			if !state.known || state.result.found != result.found {
				if result.found {
					log.Printf("%s: found a cartridge at %s\n", driverName, host)
				} else {
					log.Printf("%s: no cartridge at %s: %s\n", driverName, host, result.err)
				}
			}
			state.known, state.result, state.running = true, result, nil
			close(done)
		}()
	}

	done, wait := state.running, refreshWait
	if !state.known {
		wait = firstWait
	} else if !state.result.found {
		wait = absentWait
	}
	// a request that comes later has that much less to wait: a link that did not answer by then is not there
	wait -= time.Since(state.started)
	d.mu.Unlock()

	select {
	case <-done:
	case <-time.After(wait):
	}

	d.mu.Lock()
	defer d.mu.Unlock()
	return state.result
}

// stateOf returns what is known about a host. A Link that was given another name keeps its state, so that a console that
// was lost is found again whatever its Link is called by then. d.mu must be held.
func (d *Driver) stateOf(host string) *hostState {
	state, ok := d.states[host]
	if ok {
		return state
	}
	state = &hostState{}
	for _, name := range slices.Backward(d.namesOf(host)[1:]) {
		if before, ok := d.states[name]; ok {
			state = before
			state.result.expires = time.Time{} // to be checked under its new name
			delete(d.states, name)
			break
		}
	}
	d.states[host] = state
	return state
}

// namesOf lists the hosts that lead to the same Link: this one, then those it was before its owner changed its name.
// Applications that were connected by then go on using these.
func (d *Driver) namesOf(host string) []string {
	names := []string{host}
	if d.search != nil {
		names = append(names, d.search.earlier(host)...)
	}
	return names
}

func (d *Driver) probe(host string) probeResult {
	ctx, cancel := context.WithTimeout(context.Background(), probeTimeout)
	defer cancel()

	found := probeResult{found: true}

	// reuse the open connection if there is one, rather than taking another of the link's few:
	key := d.DeviceKey(&url.URL{Scheme: driverName, Host: host})
	if open, ok := d.container.GetDevice(key); ok {
		if dev, ok := open.(*Device); ok {
			if _, alive := dev.alive(ctx); alive {
				found.expires = time.Now().Add(foundTTL)
				return found
			}
		}
	}

	c, _, err := connect(ctx, host)
	if err != nil {
		forgetFirmware(host)
		return probeResult{expires: time.Now().Add(missingTTL), err: err.Error()}
	}
	if firmwareOf(host) == "" {
		// for the menu only: a cartridge that does not say is found all the same.
		if info, err := c.callWithin(replyTimeout, "Info"); err == nil {
			noteFirmware(host, info)
		}
	}
	_ = c.Close()
	found.expires = time.Now().Add(foundTTL)
	return found
}

func (d *Driver) DeviceKey(uri *url.URL) string { return uri.Host }

func (d *Driver) Device(uri *url.URL) devices.AutoCloseableDevice {
	return devices.NewAutoCloseableDevice(d.container, uri, d.DeviceKey(uri))
}

// openDevice does not connect yet: the container holds a lock while opening, and the first request connects.
func (d *Driver) openDevice(uri *url.URL) (devices.Device, error) {
	if uri.Host == "" {
		return nil, fmt.Errorf("%s: device URI has no host", driverName)
	}
	d.openedMu.Lock()
	defer d.openedMu.Unlock()
	if dev, ok := d.opened[uri.Host]; ok && !dev.IsClosed() {
		return dev, nil
	}
	dev := newDevice(uri.Host)
	d.opened[uri.Host] = dev
	return dev, nil
}

// letGo closes what is open under a name that was given to another Link. It leads to the other console from now on: an
// application that was using the first one must notice, and not go on as if nothing had changed.
func (d *Driver) letGo(host string) {
	d.openedMu.Lock()
	dev, ok := d.opened[host]
	d.openedMu.Unlock()
	if ok && !dev.IsClosed() {
		log.Printf("%s: closing what was open as %s, which is another Link now\n", driverName, hostName(host))
		using := dev.usedWithin(searchEveryFound)
		_ = dev.Close()
		if !using {
			// nobody is there to notice, and the next application has nothing to do with it
			d.container.DeleteDevice(host)
		}
	}
	forgetFirmware(host) // the cartridge of the other one may have another
}

func (d *Driver) DisconnectAll() {
	for _, deviceKey := range d.container.AllDeviceKeys() {
		device, ok := d.container.GetDevice(deviceKey)
		if ok {
			log.Printf("%s: disconnecting device '%s'\n", driverName, deviceKey)
			_ = device.Close()
			d.container.DeleteDevice(deviceKey)
		}
	}

	// a device the container no longer knows about may still be open:
	// closed with the lock released: Close waits for the request that is running, and openedMu is wanted by
	// everything that opens a device or asks whether one is in use.
	d.openedMu.Lock()
	opened := d.opened
	d.opened = make(map[string]*Device)
	d.openedMu.Unlock()
	for _, dev := range opened {
		_ = dev.Close()
	}

	d.mu.Lock()
	defer d.mu.Unlock()
	for _, state := range d.states {
		state.lostGen++ // nothing to report about a console that was let go
	}
	clear(d.states)
}

// parseHosts reads a comma separated list of host or host:port entries.
func parseHosts(list string) []string {
	var hosts []string
	seen := make(map[string]bool)
	for _, host := range strings.Split(list, ",") {
		host = strings.TrimSpace(host)
		host = strings.TrimPrefix(host, "ws://")
		host = strings.TrimSuffix(host, "/")
		if host == "" {
			continue
		}
		name, port, err := net.SplitHostPort(host)
		if err != nil {
			name, port = strings.Trim(host, "[]"), defaultPort
		} else if port == "" {
			port = defaultPort
		}
		host = net.JoinHostPort(name, port)
		// what is left cannot be reached: a typing mistake, not a reason to try for ever
		if _, _, err := net.SplitHostPort(host); err != nil || name == "" {
			continue
		}
		if !seen[host] {
			seen[host] = true
			hosts = append(hosts, host)
		}
	}
	return hosts
}

// driverFor makes the driver for the hosts of the settings. The default one means that nobody chose a Link.
func driverFor(hosts []string) *Driver {
	if len(hosts) == 1 && strings.EqualFold(hosts[0], DefaultHosts) {
		d := newDriver([]string{DefaultHosts})
		d.search = newLinkSearch(DefaultHosts, d.letGo)
		return d
	}
	return newDriver(hosts)
}

func DriverInit() {
	if config.Config.GetBool("fxpaklink_disable") {
		log.Printf("disabling %s snes driver\n", driverName)
		return
	}

	hosts := parseHosts(config.Config.GetString("fxpaklink_hosts"))
	if len(hosts) == 0 {
		return
	}

	// files sent to the card are read back and compared, unless turned off:
	if config.Config.IsSet("fxpaklink_verify_files") {
		verifyFiles = config.Config.GetBool("fxpaklink_verify_files")
	}
	if !verifyFiles {
		log.Printf("%s: files sent to the card are not checked\n", driverName)
	}

	d := driverFor(hosts)
	if d.search != nil {
		log.Printf("%s: enabling Wi-Fi driver for every Link on the network\n", driverName)
	} else {
		log.Printf("%s: enabling Wi-Fi driver for %s\n", driverName, strings.Join(hosts, ", "))
	}
	registerForStatus(d)
	devices.Register(driverName, d)
}
