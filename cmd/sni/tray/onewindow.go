package tray

import (
	"strings"
	"sync"
	"time"
)

type note struct {
	title, msg string
	under      *note // the message this one was added below, if any
}

// replacing is what to show when next arrives while open is still on screen. A file that did not arrive is
// not to be missed because the console was lost a moment later, so that message stays, with next below it.
func replacing(open, next note) note {
	if !strings.HasPrefix(next.title, "Console ") {
		return next
	}
	base := open
	if open.under != nil {
		base = *open.under
	}
	t := base.title
	if !strings.Contains(t, "not sent") && t != "The Link refused the file" && t != "The file on the card is damaged" &&
		t != "The file was not checked" {
		return next
	}
	return note{title: t, msg: base.msg + "\n\n" + next.title + ". " + next.msg, under: &base}
}

// oneWindow shows messages in one window at a time. A new message takes the place of the one on screen, so
// "console lost" goes away when "console found again" arrives and windows never pile up.
type oneWindow struct {
	show    func(note) // shows the window and returns once it is closed
	dismiss func()     // closes the window, if it is up yet

	mu     sync.Mutex
	latest chan note
}

func newOneWindow(show func(note), dismiss func()) *oneWindow {
	w := &oneWindow{show: show, dismiss: dismiss, latest: make(chan note, 1)}
	go w.run()
	return w
}

// post never waits. Of the messages that arrive faster than they can be shown, only the newest is kept.
func (w *oneWindow) post(n note) {
	w.mu.Lock()
	defer w.mu.Unlock()
	select {
	case <-w.latest:
	default:
	}
	w.latest <- n
}

func (w *oneWindow) run() {
	n := <-w.latest
	for {
		closed := make(chan struct{})
		go func(n note) {
			defer close(closed)
			w.show(n)
		}(n)

		select {
		case <-closed:
			n = <-w.latest
		case next := <-w.latest:
			n = replacing(n, next)
			// asked again and again: the window may not exist yet the first time
			for up := true; up; {
				w.dismiss()
				select {
				case <-closed:
					up = false
				case <-time.After(50 * time.Millisecond):
				}
			}
		}
	}
}
