package tray

import (
	"reflect"
	"testing"

	"github.com/alttpo/snes-devices/devices"
)

func TestUSBStatusLines(t *testing.T) {
	link := devices.DeviceDescriptor{Kind: "fxpaklink", DisplayName: "sd2snes.local"}
	com8 := devices.DeviceDescriptor{Kind: "fxpakpro", DisplayName: "COM8 (1209:5A22)"}
	tty := devices.DeviceDescriptor{Kind: "fxpakpro", DisplayName: "/dev/ttyACM0 (1209:5A22)"}

	for _, c := range []struct {
		name    string
		enabled bool
		descs   []devices.DeviceDescriptor
		want    []string
	}{
		{"driver disabled", false, nil, nil},
		{"nothing plugged in", true, nil, []string{"USB: console not found"}},
		{"only a Wi-Fi console", true, []devices.DeviceDescriptor{link}, []string{"USB: console not found"}},
		{"one console", true, []devices.DeviceDescriptor{link, com8}, []string{"USB: COM8 - console found"}},
		{"two consoles", true, []devices.DeviceDescriptor{com8, tty}, []string{"USB: COM8 - console found", "USB: /dev/ttyACM0 - console found"}},
	} {
		unknown := func(devices.DeviceDescriptor) string { return "" }
		if got := usbStatusLines(c.enabled, c.descs, unknown); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

func TestUSBStatusNamesTheFirmware(t *testing.T) {
	com8 := devices.DeviceDescriptor{Kind: "fxpakpro", DisplayName: "COM8 (1209:5A22)"}
	got := usbStatusLines(true, []devices.DeviceDescriptor{com8}, func(devices.DeviceDescriptor) string { return "1.11.0" })
	if want := []string{"USB: COM8 - console found, firmware 1.11.0"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestConnectionLines(t *testing.T) {
	const (
		usbOn   = "USB: COM8 - console found"
		usbOff  = "USB: console not found"
		wifiOn  = "Wi-Fi: sd2snes.local - console found, Link 1.1.0b29"
		wifiOff = "Wi-Fi: sd2snes.local - console not found"
		wifiNew = "Wi-Fi: sd2snes.local - looking for the console..."
	)
	const emu = "Emulator: Snes9x - connected"
	for _, c := range []struct {
		name      string
		usb, wifi []string
		emulator  []string
		want      []string
	}{
		{"on USB", []string{usbOn}, []string{wifiOff}, nil, []string{usbOn}},
		{"on Wi-Fi", []string{usbOff}, []string{wifiOn}, nil, []string{wifiOn}},
		{"both", []string{usbOn}, []string{wifiOn}, nil, []string{usbOn, wifiOn}},
		{"neither", []string{usbOff}, []string{wifiOff}, nil, []string{"Console not found (USB and Wi-Fi)"}},
		{"starting", []string{usbOff}, []string{wifiNew}, nil, []string{"Looking for the console..."}},
		{"USB only, no console", []string{usbOff}, nil, nil, []string{usbOff}},
		{"Wi-Fi only, no console", nil, []string{wifiOff}, nil, []string{wifiOff}},
		{"only an emulator", []string{usbOff}, []string{wifiOff}, []string{emu}, []string{emu}},
		{"console and emulator", []string{usbOn}, []string{wifiOff}, []string{emu}, []string{usbOn}},
	} {
		if got := connectionLines(c.usb, c.wifi, c.emulator); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

func TestEmulatorLines(t *testing.T) {
	hosts := map[string]string{"a": "snes9x", "b": "bizhawk-bsnes", "c": ""}
	got := emulatorLines([]devices.DeviceDescriptor{
		{Kind: "fxpakpro", DisplayName: "COM8 (1209:5A22)"},
		{Kind: "luabridge", DisplayName: "a"},
		{Kind: "luabridge", DisplayName: "b"},
		{Kind: "luabridge", DisplayName: "c"},
		{Kind: "retroarch", DisplayName: "RetroArch v1.0 (127.0.0.1:55355)"},
	}, func(d devices.DeviceDescriptor) string { return hosts[d.DisplayName] })
	want := []string{
		"Emulator: Snes9x - connected",
		"Emulator: BizHawk - connected",
		"Emulator: c - connected",
		"Emulator: RetroArch v1.0 (127.0.0.1:55355) - connected",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}
