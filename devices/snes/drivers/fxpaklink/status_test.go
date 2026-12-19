package fxpaklink

import (
	"strings"
	"testing"
)

func TestStatusBeforeAndAfterTheFirstCheck(t *testing.T) {
	f := newFakeLink(t)
	d := newDriver([]string{f.host()})
	t.Cleanup(d.DisconnectAll)

	if got := d.statusLines(); len(got) != 1 || !strings.Contains(got[0], "looking for the console") {
		t.Errorf("before any check: %q", got)
	}

	detectUntil(t, d, true)
	got := d.statusLines()
	if len(got) != 1 || !strings.Contains(got[0], "console found") || !strings.Contains(got[0], hostName(f.host())) {
		t.Errorf("console present: %q", got)
	}
	if !strings.Contains(got[0], "Link 1.1.0b18") {
		t.Errorf("%q does not name the Link version", got[0])
	}
	if !strings.HasSuffix(got[0], ", firmware 3.0") {
		t.Errorf("%q does not name the cartridge's firmware", got[0])
	}
}

func TestStatusWhenTheConsoleIsGone(t *testing.T) {
	quickPresence(t)
	f := newFakeLink(t)
	d := newDriver([]string{f.host()})
	t.Cleanup(d.DisconnectAll)
	detectUntil(t, d, true)

	setNoCart(f, true)
	detectUntil(t, d, false)
	if v := firmwareOf(f.host()); v != "" {
		t.Errorf("firmware %q kept for a cartridge that is gone", v)
	}
	if got := d.statusLines(); len(got) != 1 || !strings.Contains(got[0], "console not found") {
		t.Errorf("console gone: %q", got)
	}

	setNoCart(f, false)
	detectUntil(t, d, true)
	if got := d.statusLines(); len(got) != 1 || !strings.Contains(got[0], "console found") {
		t.Errorf("console back: %q", got)
	}
}

func TestStatusIsEmptyWithoutTheDriver(t *testing.T) {
	statusMu.Lock()
	saved := statusDrivers
	statusDrivers = nil
	statusMu.Unlock()
	defer func() { statusMu.Lock(); statusDrivers = saved; statusMu.Unlock() }()

	if got := Status(); len(got) != 0 {
		t.Errorf("Status() = %q, want nothing", got)
	}
	d := newDriver([]string{"example.invalid:23074"})
	registerForStatus(d)
	if got := Status(); len(got) != 1 {
		t.Errorf("Status() = %q, want one line", got)
	}
}
