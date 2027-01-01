package transfers

import (
	"errors"
	"testing"
	"time"
)

func newTest() (*reporter, chan message) {
	shown := make(chan message, 10)
	r := &reporter{quiet: 100 * time.Millisecond}
	r.show = func(title, msg string) { shown <- message{title, msg} }
	return r, shown
}

func expect(t *testing.T, shown chan message, title, msg string) {
	t.Helper()
	select {
	case got := <-shown:
		if got != (message{title, msg}) {
			t.Fatalf("showed %q / %q\nwant   %q / %q", got.title, got.msg, title, msg)
		}
	case <-time.After(5 * time.Second):
		t.Fatalf("%q was never shown", title)
	}
}

func expectNothing(t *testing.T, shown chan message) {
	t.Helper()
	select {
	case got := <-shown:
		t.Fatalf("unexpectedly showed %q / %q", got.title, got.msg)
	case <-time.After(400 * time.Millisecond):
	}
}

func TestOneFileSent(t *testing.T) {
	r, shown := newTest()
	finishNow(r, "/roms/zelda.sfc", nil)
	expect(t, shown, "File sent", "zelda.sfc is on the card.")
	expectNothing(t, shown)
}

func TestSeveralFilesAreOneReport(t *testing.T) {
	r, shown := newTest()
	for _, p := range []string{"/a.sfc", "/b.sfc", "/c.sfc"} {
		finishNow(r, p, nil)
		time.Sleep(20 * time.Millisecond)
	}
	expect(t, shown, "Files sent", "All 3 files are on the card.")
	expectNothing(t, shown)
}

func TestNothingIsSaidWhileAFileIsOnItsWay(t *testing.T) {
	r, shown := newTest()
	finishNow(r, "/a.sfc", nil)
	_, done := r.start("/big.sfc")
	expectNothing(t, shown)
	done(nil)
	expect(t, shown, "Files sent", "All 2 files are on the card.")
}

func TestOneFileFailed(t *testing.T) {
	r, shown := newTest()
	finishNow(r, "/roms/zelda.sfc", errors.New("connection lost"))
	expect(t, shown, "The file was not sent", "zelda.sfc was not sent.\n\nconnection lost")
}

func TestTheDriversReasonIsTheReport(t *testing.T) {
	r, shown := newTest()
	_, done := r.start("/zelda.sfc")
	r.tell("The Link refused the file", "Turn off the Link's radio, then send zelda.sfc again.")
	done(errors.New("radio_active"))
	expect(t, shown, "The Link refused the file", "Turn off the Link's radio, then send zelda.sfc again.")
	expectNothing(t, shown)
}

func TestSomeFailed(t *testing.T) {
	r, shown := newTest()
	finishNow(r, "/a.sfc", nil)
	finishNow(r, "/b.sfc", errors.New("connection lost"))
	finishNow(r, "/c.sfc", nil)
	expect(t, shown, "Some files were not sent", "2 files are on the card.\n\nNot sent:\n  b.sfc\n\nconnection lost")
}

func TestOtherMessagesAreShownAtOnce(t *testing.T) {
	r, shown := newTest()
	r.tell("Console lost over Wi-Fi", "Check that the console is on.")
	expect(t, shown, "Console lost over Wi-Fi", "Check that the console is on.")
}

func TestASecondEndingIsIgnored(t *testing.T) {
	r, shown := newTest()
	_, done := r.start("/a.sfc")
	done(nil)
	done(errors.New("again"))
	expect(t, shown, "File sent", "a.sfc is on the card.")
}

func TestAConsoleMessageIsNotTheReportOnAFile(t *testing.T) {
	r, shown := newTest()
	_, done := r.start("/a.sfc")
	r.tell("Console found again", "SNI reaches the console again.")
	expect(t, shown, "Console found again", "SNI reaches the console again.")
	r.tell(`Console lost over Wi-Fi: Link "profile"`, "Check that the console is on.")
	expect(t, shown, `Console lost over Wi-Fi: Link "profile"`, "Check that the console is on.")
	done(nil)
	expect(t, shown, "File sent", "a.sfc is on the card.")
}

func TestAFileTriedAgainCountsOnce(t *testing.T) {
	r, shown := newTest()
	for range 2 {
		_, done := r.start("/zelda.sfc")
		r.tell("The Link refused the file", "Turn off the Link's radio.")
		done(errors.New("radio_active"))
	}
	expect(t, shown, "The Link refused the file", "Turn off the Link's radio.")
	expectNothing(t, shown)
}

func TestAFileThatGoesThroughAtLastIsSent(t *testing.T) {
	r, shown := newTest()
	_, done := r.start("/zelda.sfc")
	r.tell("The Link refused the file", "Turn off the Link's radio.")
	done(errors.New("radio_active"))
	finishNow(r, "/zelda.sfc", nil)
	expect(t, shown, "File sent", "zelda.sfc is on the card.")
	expectNothing(t, shown)
}

func TestSameNameInTwoFoldersIsTwoFiles(t *testing.T) {
	r, shown := newTest()
	finishNow(r, "/a/game.sfc", nil)
	finishNow(r, "/b/game.sfc", nil)
	expect(t, shown, "Files sent", "All 2 files are on the card.")
}

func finishNow(r *reporter, path string, err error) {
	_, done := r.start(path)
	done(err)
}

func TestNoProgressForAQuickFile(t *testing.T) {
	r, shown := newTest()
	r.patience = time.Hour
	var told []Progress
	r.progress = func(p Progress) { told = append(told, p) }
	progress, done := r.start("/a.sfc")
	progress(50, 100)
	done(nil)
	expect(t, shown, "File sent", "a.sfc is on the card.")
	if len(told) != 0 {
		t.Errorf("progress was shown: %+v", told)
	}
}

func TestProgressIsFollowedThenPutAway(t *testing.T) {
	r, shown := newTest()
	told := make(chan Progress, 20)
	r.progress = func(p Progress) { told <- p }
	next := func(want Progress) {
		t.Helper()
		select {
		case got := <-told:
			if got != want {
				t.Fatalf("progress %+v, want %+v", got, want)
			}
		case <-time.After(5 * time.Second):
			t.Fatalf("never told %+v", want)
		}
	}

	progress, done := r.start("/roms/a.sfc")
	next(Progress{Showing: true, Name: "a.sfc", Percent: 0, Number: 1})
	progress(1, 4)
	next(Progress{Showing: true, Name: "a.sfc", Percent: 25, Number: 1})
	progress(1, 4) // nothing new, nothing said
	progress(4, 4)
	next(Progress{Showing: true, Name: "a.sfc", Percent: 100, Number: 1})
	done(nil)
	next(Progress{Showing: true, Name: "a.sfc", Percent: 100, Number: 1})

	progress, done = r.start("/roms/b.sfc")
	next(Progress{Showing: true, Name: "b.sfc", Percent: 0, Number: 2})
	// huge sizes do not wrap around
	progress(0x80000000, 0xFFFFFFFF)
	next(Progress{Showing: true, Name: "b.sfc", Percent: 50, Number: 2})
	done(errors.New("connection lost"))
	next(Progress{})
	expect(t, shown, "Some files were not sent", "1 file is on the card.\n\nNot sent:\n  b.sfc\n\nconnection lost")
}
