//go:build !windows && !notray

package tray

import "github.com/alttpo/systray"

func showNotification(title, msg string) {
	systray.ShowMessage("SNI", title, msg)
}
