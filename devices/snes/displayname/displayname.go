// Package displayname chooses the names shown to people for devices. URIs are not affected.
package displayname

import (
	"fmt"
	"strings"

	"github.com/alttpo/snes-devices/devices"
)

// Of returns the name to show for a device.
func Of(d devices.DeviceDescriptor) string {
	if d.Kind == "fxpakpro" {
		// the driver names it "COM8 (1209:5A22)"; keep the port and drop the USB identifiers.
		port, _, _ := strings.Cut(d.DisplayName, " (")
		return fmt.Sprintf("FX Pak Pro USB (%s)", port)
	}
	return d.DisplayName
}
