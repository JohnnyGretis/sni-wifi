//go:build !windows && !notray

package tray

// canAskBeforeReset is false: with no window to ask with, a click that slipped would throw a game away, so the menu
// does not offer to reset.
const canAskBeforeReset = false

func confirmQuestion(string) bool { return false }
