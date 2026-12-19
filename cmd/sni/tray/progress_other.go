//go:build !windows && !notray

package tray

import "sni/services/transfers"

// ShowProgress does nothing here: only Windows has the progress window so far.
func ShowProgress(transfers.Progress) {}
