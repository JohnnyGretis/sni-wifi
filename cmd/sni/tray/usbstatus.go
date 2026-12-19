package tray

import (
	"fmt"
	"strings"

	"github.com/alttpo/snes-devices/devices"
)

// usbStatusLines says in the menu whether an FX Pak Pro is plugged in over USB, like the Wi-Fi lines do.
func usbStatusLines(enabled bool, descs []devices.DeviceDescriptor, firmware func(devices.DeviceDescriptor) string) []string {
	if !enabled {
		return nil
	}
	var lines []string
	for _, d := range descs {
		if d.Kind != "fxpakpro" {
			continue
		}
		// the driver names it "COM8 (1209:5A22)"
		port, _, _ := strings.Cut(d.DisplayName, " (")
		line := fmt.Sprintf("USB: %s - console found", port)
		if v := firmware(d); v != "" {
			line += ", firmware " + v
		}
		lines = append(lines, line)
	}
	if len(lines) == 0 {
		lines = append(lines, "USB: console not found")
	}
	return lines
}

// emulatorLines names the emulators SNI is connected to.
func emulatorLines(descs []devices.DeviceDescriptor, scriptHost func(devices.DeviceDescriptor) string) []string {
	var lines []string
	for _, d := range emulators(descs) {
		name := d.DisplayName
		if d.Kind == "luabridge" {
			// the driver names it after the script, "SNI Connector v4"
			switch host := scriptHost(d); {
			case host == "snes9x":
				name = "Snes9x"
			case strings.HasPrefix(host, "bizhawk"):
				name = "BizHawk"
			}
		}
		lines = append(lines, fmt.Sprintf("Emulator: %s - connected", name))
	}
	return lines
}

// connectionLines picks what the menu says about the connections. Once a console is found, only that is shown:
// the other ways in, unused, are not news. Without one, the emulators are, and without any either, USB and Wi-Fi
// make a single line.
func connectionLines(usb, wifi, emulator []string) []string {
	all := append(append([]string(nil), usb...), wifi...)
	var found []string
	looking := false
	for _, line := range all {
		if strings.Contains(line, "- console found") {
			found = append(found, line)
		}
		looking = looking || strings.Contains(line, "looking for the console")
	}
	switch {
	case len(found) > 0:
		return found
	case len(emulator) > 0:
		return emulator
	case len(usb) == 0 || len(wifi) == 0:
		return all
	case looking:
		return []string{"Looking for the console..."}
	default:
		return []string{"Console not found (USB and Wi-Fi)"}
	}
}
