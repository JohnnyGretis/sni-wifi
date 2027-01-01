package tray

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/alttpo/snes-devices/devices"
)

type fakeConsole struct {
	devices.AutoCloseableDevice
	done []string
	err  error
}

func (f *fakeConsole) ResetSystem(context.Context) error {
	f.done = append(f.done, "game")
	return f.err
}

func (f *fakeConsole) ResetToMenu(context.Context) error {
	f.done = append(f.done, "menu")
	return f.err
}

func TestReset(t *testing.T) {
	console := &fakeConsole{}
	agree := false
	found := []devices.DeviceDescriptor{{Kind: "fxpakpro"}}
	var told []string
	r := &resetter{
		confirm: func(string) bool { return agree },
		detect:  func() []devices.DeviceDescriptor { return found },
		able:    func(devices.DeviceDescriptor) bool { return true },
		open:    func(devices.DeviceDescriptor) (devices.AutoCloseableDevice, error) { return console, nil },
		tell:    func(title, msg string) { told = append(told, title+": "+msg) },
	}

	// "no" leaves the console alone
	r.run(resetGame)
	if len(console.done) != 0 {
		t.Fatalf("reset without a yes: %v", console.done)
	}

	agree = true
	r.run(resetGame)
	r.run(resetToMenu)
	if want := []string{"game", "menu"}; !reflect.DeepEqual(console.done, want) || len(told) != 0 {
		t.Fatalf("did %v (want %v), said %v", console.done, want, told)
	}

	console.err = errors.New("the link refused")
	r.run(resetGame)
	found = nil
	r.run(resetToMenu)
	want := []string{
		"Reset game did not work: the link refused",
		"Reset to menu did not work: No console was found. Check that it is on.",
	}
	if !reflect.DeepEqual(told, want) {
		t.Fatalf("said %q, want %q", told, want)
	}
}

func TestResetActsOnOneConsoleOnly(t *testing.T) {
	var found []devices.DeviceDescriptor
	consoles := map[string]*fakeConsole{}
	for _, name := range []string{"sd2snes", "chambre", "salon"} {
		found = append(found, devices.DeviceDescriptor{Kind: "fxpaklink", DisplayName: name})
	}
	for _, c := range []struct {
		there     int
		yes       string // the console that people say yes to
		questions int
		done      string
	}{
		{1, "", 1, "sd2snes"}, // the only one there: nothing more to ask
		{3, "sd2snes", 2, "sd2snes"},
		{3, "salon", 4, "salon"},
		{3, "nobody", 4, ""},
	} {
		clear(consoles)
		questions := 0
		r := &resetter{
			confirm: func(question string) bool {
				questions++
				return questions == 1 || strings.HasSuffix(question, "Reset game on this one?\n\n"+c.yes)
			},
			detect: func() []devices.DeviceDescriptor { return found[:c.there] },
			able:   func(devices.DeviceDescriptor) bool { return true },
			open: func(d devices.DeviceDescriptor) (devices.AutoCloseableDevice, error) {
				consoles[d.DisplayName] = &fakeConsole{}
				return consoles[d.DisplayName], nil
			},
			tell: func(title, msg string) { t.Errorf("said %s: %s", title, msg) },
		}
		r.run(resetGame)
		var done []string
		for name, console := range consoles {
			if len(console.done) > 0 {
				done = append(done, name)
			}
		}
		if strings.Join(done, " ") != c.done || questions != c.questions {
			t.Errorf("%d consoles, yes to %q: reset %q after %d questions, want %q after %d", c.there, c.yes, done, questions, c.done, c.questions)
		}
	}
}

func TestWhatIsReset(t *testing.T) {
	ra, nwa := devices.DeviceDescriptor{Kind: "retroarch"}, devices.DeviceDescriptor{Kind: "emunwa"}
	lua := devices.DeviceDescriptor{Kind: "luabridge"}
	usb, wifi := devices.DeviceDescriptor{Kind: "fxpakpro"}, devices.DeviceDescriptor{Kind: "fxpaklink"}
	// the Lua one stands for snes9x, which cannot be reset:
	able := func(d devices.DeviceDescriptor) bool { return d.Kind != "luabridge" }
	kinds := func(descs []devices.DeviceDescriptor) string {
		var k []string
		for _, d := range descs {
			k = append(k, d.Kind)
		}
		return strings.Join(k, " ")
	}
	for _, c := range []struct {
		kind  resetKind
		there []devices.DeviceDescriptor
		want  string
	}{
		{resetGame, []devices.DeviceDescriptor{ra, usb, nwa, wifi}, "fxpakpro fxpaklink"},
		{resetGame, []devices.DeviceDescriptor{ra, lua, nwa}, "retroarch emunwa"},
		{resetGame, []devices.DeviceDescriptor{lua}, ""},
		{resetToMenu, []devices.DeviceDescriptor{ra, nwa}, ""},
		{resetToMenu, []devices.DeviceDescriptor{ra, usb}, "fxpakpro"},
	} {
		if got := kinds(resettable(c.kind, c.there, able)); got != c.want {
			t.Errorf("%s with %s: acts on %q, want %q", c.kind.name, kinds(c.there), got, c.want)
		}
	}
}
