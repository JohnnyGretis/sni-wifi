package tray

import (
	"fmt"

	"sni/services/transfers"
)

// progressText says which file is on its way.
func progressText(p transfers.Progress) string {
	verb := "Sending"
	if p.Percent >= 100 {
		verb = "Finishing" // the card is still writing it, or it is being checked
	}
	return fmt.Sprintf("%s %s...", verb, p.Name)
}

// progressPercent says how far along it is, and which file of several.
func progressPercent(p transfers.Progress) string {
	if p.Number > 1 {
		return fmt.Sprintf("file %d - %d %%", p.Number, p.Percent)
	}
	return fmt.Sprintf("%d %%", p.Percent)
}
