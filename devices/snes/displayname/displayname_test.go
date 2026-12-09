package displayname

import (
	"testing"

	"github.com/alttpo/snes-devices/devices"
)

func TestOf(t *testing.T) {
	for _, c := range []struct{ kind, name, want string }{
		{"fxpakpro", "COM8 (1209:5A22)", "FX Pak Pro USB (COM8)"},
		{"fxpakpro", "/dev/ttyACM0 (1209:5A22)", "FX Pak Pro USB (/dev/ttyACM0)"},
		{"fxpaklink", "FX Pak Pro Wi-Fi (sd2snes.local:23074)", "FX Pak Pro Wi-Fi (sd2snes.local:23074)"},
		{"retroarch", "RetroArch v1.0 (localhost:55355)", "RetroArch v1.0 (localhost:55355)"},
	} {
		if got := Of(devices.DeviceDescriptor{Kind: c.kind, DisplayName: c.name}); got != c.want {
			t.Errorf("Of(%s, %q) = %q, want %q", c.kind, c.name, got, c.want)
		}
	}
}
