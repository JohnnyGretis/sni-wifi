package tray

import (
	"testing"
	"time"
)

func TestOneWindow(t *testing.T) {
	shown := make(chan string, 10)
	click := make(chan struct{})
	dismiss := make(chan struct{}, 1)
	w := newOneWindow(func(n note) {
		select { // a new window is not closed by what was meant for the previous one
		case <-dismiss:
		default:
		}
		shown <- n.title
		select {
		case <-click:
		case <-dismiss:
		}
	}, func() {
		select {
		case dismiss <- struct{}{}:
		default:
		}
	})

	next := func(want string) {
		t.Helper()
		select {
		case got := <-shown:
			if got != want {
				t.Fatalf("showed %q, want %q", got, want)
			}
		case <-time.After(5 * time.Second):
			t.Fatalf("%q was never shown", want)
		}
	}

	w.post(note{title: "lost"})
	next("lost")

	// a newer message replaces the window without anybody clicking OK
	w.post(note{title: "found"})
	next("found")

	// after OK, nothing comes back until there is something new
	click <- struct{}{}
	select {
	case got := <-shown:
		t.Fatalf("%q was shown with nothing new to say", got)
	case <-time.After(200 * time.Millisecond):
	}
	w.post(note{title: "refused"})
	next("refused")
}

func TestAFailedFileStaysWhenTheConsoleIsLost(t *testing.T) {
	failed := note{title: "The file was not sent", msg: "zelda.sfc was not sent."}
	lost := note{title: "Console lost over USB", msg: "Check the cable."}
	found := note{title: "Console found again", msg: "It is back."}

	got := replacing(failed, lost)
	if got.title != failed.title || got.msg != "zelda.sfc was not sent.\n\nConsole lost over USB. Check the cable." {
		t.Fatalf("got %q / %q", got.title, got.msg)
	}
	got = replacing(got, found)
	if got.title != failed.title || got.msg != "zelda.sfc was not sent.\n\nConsole found again. It is back." {
		t.Fatalf("got %q / %q", got.title, got.msg)
	}
	if got := replacing(lost, found); got != found {
		t.Fatalf("found did not replace lost: %q", got.title)
	}
	sent := note{title: "File sent", msg: "zelda.sfc is on the card."}
	if got := replacing(failed, sent); got != sent {
		t.Fatalf("a newer result did not replace the old one: %q", got.title)
	}
}
