//go:build notray

package tray

import (
	"fmt"
	"github.com/alttpo/snes-devices/devices"
	"sni/services/transfers"
)

func Init() (err error) {
	return
}

func CreateSystray() {
	// sleep the main goroutine so the process does not exit immediately:
	select {}
}

func ShowMessage(appName, title, msg string) {
	fmt.Println(appName)
	fmt.Println(title)
	fmt.Println(msg)
}

// Notify does nothing without a tray: the message is already in the log.
func Notify(title, msg string) {}

func UpdateDeviceList(descriptors []devices.DeviceDescriptor) {
	// no-op
}

// SetStatusFunc does nothing without a tray.
func SetStatusFunc(f func() []string) {}

// ShowProgress does nothing without a tray.
func ShowProgress(transfers.Progress) {}
