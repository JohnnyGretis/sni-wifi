package tray

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/url"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"github.com/alttpo/snes-devices/devices"
	"github.com/alttpo/snes-devices/protos/sni"
	"sni/devices/snes/detect"
	"sni/devices/snes/displayname"
	"sni/util"
)

// The two ways the menu can reset a console.
type resetKind struct {
	name      string // as the menu shows it
	question  string
	emulators bool // an emulator can do it too, when no console is there
	do        func(ctx context.Context, console devices.AutoCloseableDevice) error
}

var (
	resetToMenu = resetKind{
		name:     "Reset to menu",
		question: "Go back to the console's menu?\n\nProgress that is not saved will be lost.",
		do: func(ctx context.Context, console devices.AutoCloseableDevice) error {
			return console.ResetToMenu(ctx)
		},
	}
	resetGame = resetKind{
		name:      "Reset game",
		question:  "Reset the game?\n\nProgress that is not saved will be lost.",
		emulators: true,
		do: func(ctx context.Context, console devices.AutoCloseableDevice) error {
			return console.ResetSystem(ctx)
		},
	}
)

// realConsoles keeps the FX Pak Pro consoles, over USB or Wi-Fi.
func realConsoles(descs []devices.DeviceDescriptor) []devices.DeviceDescriptor {
	var consoles []devices.DeviceDescriptor
	for _, d := range descs {
		if d.Kind == "fxpakpro" || d.Kind == "fxpaklink" {
			consoles = append(consoles, d)
		}
	}
	return consoles
}

// emulators keeps the emulators.
func emulators(descs []devices.DeviceDescriptor) []devices.DeviceDescriptor {
	var found []devices.DeviceDescriptor
	for _, d := range descs {
		switch d.Kind {
		case "luabridge", "retroarch", "emunwa":
			found = append(found, d)
		}
	}
	return found
}

// resettable picks what a reset acts on: the consoles, or, with none there, the emulators that are able to. A game
// open in an emulator is never thrown away by a reset meant for the console.
func resettable(kind resetKind, descs []devices.DeviceDescriptor, able func(devices.DeviceDescriptor) bool) []devices.DeviceDescriptor {
	found := realConsoles(descs)
	if len(found) > 0 || !kind.emulators {
		return found
	}
	for _, d := range emulators(descs) {
		if able(d) {
			found = append(found, d)
		}
	}
	return found
}

// emulatorCanReset tells whether an emulator obeys a reset. Behind the Lua script only BizHawk does: snes9x gives
// scripts no way to reset.
func emulatorCanReset(d devices.DeviceDescriptor) bool {
	return d.Kind != "luabridge" || strings.HasPrefix(scriptHost(d), "bizhawk")
}

// scriptHost is what runs the Lua script behind a luabridge device, such as "snes9x" or "bizhawk". The script
// said so when it connected, so asking sends nothing to the emulator.
func scriptHost(d devices.DeviceDescriptor) string {
	console, err := openConsole(d)
	if err != nil {
		return ""
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	fields, err := console.FetchFields(ctx, sni.Field_DeviceName)
	if err != nil || len(fields) == 0 {
		return ""
	}
	_, host, _ := strings.Cut(fields[0], "|")
	return host
}

// detectDevices asks every driver what is there now.
func detectDevices() []devices.DeviceDescriptor {
	var found []devices.DeviceDescriptor
	for _, named := range devices.Drivers() {
		if descs, err := detect.Devices(named); err == nil {
			found = append(found, descs...)
		}
	}
	return found
}

func openConsole(d devices.DeviceDescriptor) (devices.AutoCloseableDevice, error) {
	// through text, like the applications, so that they share one connection:
	uri, err := url.Parse(d.Uri.String())
	if err != nil {
		return nil, err
	}
	// by the address: RetroArch's driver goes by "ra" there, not by its kind.
	driver, err := devices.DeviceDriverByUri(uri)
	if err != nil {
		return nil, err
	}
	return driver.Device(uri), nil
}

// resetter asks before resetting: a click that slipped must not throw a game away.
type resetter struct {
	confirm func(question string) bool
	detect  func() []devices.DeviceDescriptor
	able    func(devices.DeviceDescriptor) bool // of an emulator
	open    func(devices.DeviceDescriptor) (devices.AutoCloseableDevice, error)
	tell    func(title, msg string)

	busy atomic.Bool
}

// run does one reset at a time; a click while the question is up is ignored.
func (r *resetter) run(kind resetKind) {
	defer util.Recover()
	if !r.busy.CompareAndSwap(false, true) {
		return
	}
	defer r.busy.Store(false)

	if !r.confirm(kind.question) {
		return
	}

	consoles := resettable(kind, r.detect(), r.able)
	if len(consoles) > 1 {
		// somebody may be playing on another one: only the one that is pointed at is reset
		at := slices.IndexFunc(consoles, func(d devices.DeviceDescriptor) bool {
			return r.confirm(fmt.Sprintf("More than one was found.\n\n%s on this one?\n\n%s", kind.name, displayname.Of(d)))
		})
		if at < 0 {
			return
		}
		consoles = consoles[at : at+1]
	}
	err := error(nil)
	if len(consoles) == 0 {
		err = errors.New("No console was found. Check that it is on.")
	}
	for _, d := range consoles {
		log.Printf("tray: %s: %s\n", kind.name, d.DisplayName)
		console, oerr := r.open(d)
		if oerr == nil {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			oerr = kind.do(ctx, console)
			cancel()
		}
		if oerr != nil {
			err = oerr
		}
	}
	if err != nil {
		log.Printf("tray: %s: %v\n", kind.name, err)
		r.tell(kind.name+" did not work", err.Error())
	}
}
