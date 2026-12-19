package tray

import (
	"testing"

	"sni/services/transfers"
)

func TestProgressText(t *testing.T) {
	p := transfers.Progress{Showing: true, Name: "zelda.sfc", Percent: 45, Number: 1}
	if got := progressText(p) + " | " + progressPercent(p); got != "Sending zelda.sfc... | 45 %" {
		t.Errorf("%q", got)
	}
	p.Percent, p.Number = 100, 3
	if got := progressText(p) + " | " + progressPercent(p); got != "Finishing zelda.sfc... | file 3 - 100 %" {
		t.Errorf("%q", got)
	}
}
