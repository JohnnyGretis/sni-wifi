// Package transfers tells people how far along the files they send to the card are, and how they ended up.
// Applications that send files often say nothing, or nothing useful, and a file that did not arrive is only
// found out later, at the console.
package transfers

import (
	"fmt"
	"log"
	"path"
	"slices"
	"strings"
	"sync"
	"time"
)

type message struct{ title, msg string }

// Progress is how far along the files being sent are, for something on screen to show.
type Progress struct {
	Showing bool // false once there is nothing left to follow
	Name    string
	Percent int
	Number  int // which file this is, counting from 1, among those sent in one go
}

// sending is one file on its way.
type sending struct {
	path    string
	name    string
	percent int
}

type failure struct {
	path string
	err  error
	why  message // what the driver had to say about it, if anything
}

// reporter gathers the files sent in one go and says how they ended up, once, after the last one.
type reporter struct {
	// quiet is how long nothing must be on its way before the files count as one finished lot:
	// applications send the files of a folder one after the other.
	quiet time.Duration
	// patience is how long sending may last before its progress is worth showing: most files are there at once.
	patience time.Duration

	mu      sync.Mutex
	show    func(title, msg string)
	running int
	lot     int      // counts starts, so that a timer of an earlier file does nothing
	sent    []string // paths
	failed  []failure
	told    message // said about a file on its way, until that file ends

	progress func(Progress)
	since    time.Time // when the lot started
	sendings []*sending
	showing  Progress // what progress was last told
}

var def = &reporter{quiet: 1500 * time.Millisecond, patience: time.Second}

// SetNotifier sets how people are told, such as a window on the desktop.
func SetNotifier(f func(title, msg string)) {
	def.mu.Lock()
	defer def.mu.Unlock()
	def.show = f
}

// SetProgressShower sets what follows the files on screen. It is called with the reporter locked, so that what
// it is told stays in order: it must return at once.
func SetProgressShower(f func(Progress)) {
	def.mu.Lock()
	defer def.mu.Unlock()
	def.progress = f
}

// Start says that a file is on its way to the card. Give progress to the driver that sends it, and call done
// with how it ended.
func Start(filePath string) (progress func(current, total uint32), done func(error)) {
	return def.start(filePath)
}

// Tell passes on what a driver has to say to people. While files are on their way, what it says about a file
// becomes part of the report on them, since a driver knows better why a file failed; otherwise it is shown at once.
func Tell(title, msg string) { def.tell(title, msg) }

func (r *reporter) start(filePath string) (func(current, total uint32), func(error)) {
	s := &sending{path: filePath, name: path.Base(filePath)}

	r.mu.Lock()
	if r.running == 0 && len(r.sent)+len(r.failed) == 0 {
		r.since = time.Now()
		time.AfterFunc(r.patience, r.reveal)
	}
	// a file tried again counts once, with how its last try ends:
	r.sent = slices.DeleteFunc(r.sent, func(p string) bool { return p == filePath })
	r.failed = slices.DeleteFunc(r.failed, func(f failure) bool { return f.path == filePath })
	r.running++
	r.lot++
	r.sendings = append(r.sendings, s)
	r.publish()
	r.mu.Unlock()

	progress := func(current, total uint32) {
		if total == 0 {
			return
		}
		r.mu.Lock()
		defer r.mu.Unlock()
		s.percent = int(min(uint64(current)*100/uint64(total), 100))
		r.publish()
	}
	var once sync.Once
	return progress, func(err error) {
		once.Do(func() { r.finish(s, err) })
	}
}

// reveal starts showing progress, if what was started a while ago is still going on.
func (r *reporter) reveal() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.publish()
}

// publish tells what progress there is to show, when it changed. r.mu must be held.
func (r *reporter) publish() {
	if r.progress == nil || len(r.sendings) == 0 {
		return // between two files, what is shown stays as it is
	}
	if !r.showing.Showing && time.Since(r.since) < r.patience {
		return
	}
	s := r.sendings[len(r.sendings)-1]
	p := Progress{Showing: true, Name: s.name, Percent: s.percent, Number: len(r.sent) + len(r.failed) + 1}
	if p != r.showing {
		r.showing = p
		r.progress(p)
	}
}

func (r *reporter) finish(s *sending, err error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	name := s.name
	r.sendings = slices.DeleteFunc(r.sendings, func(other *sending) bool { return other == s })
	if err == nil {
		if r.showing.Showing && r.showing.Name == name {
			r.showing.Percent = 100
			r.progress(r.showing)
		}
		r.sent = append(r.sent, s.path)
	} else {
		r.failed = append(r.failed, failure{s.path, err, r.told})
	}
	r.told = message{}
	r.running--
	if r.running > 0 {
		r.publish()
		return
	}
	lot := r.lot
	time.AfterFunc(r.quiet, func() { r.report(lot) })
}

func (r *reporter) tell(title, msg string) {
	r.mu.Lock()
	// a console is not a file, even one whose Link is called "profile"
	aboutAFile := strings.Contains(title, "file") && !strings.HasPrefix(title, "Console ")
	if aboutAFile && r.running > 0 {
		r.told = message{title, msg}
		r.mu.Unlock()
		return
	}
	show := r.show
	r.mu.Unlock()
	if show != nil {
		show(title, msg)
	}
}

func (r *reporter) report(lot int) {
	r.mu.Lock()
	if lot != r.lot || r.running > 0 || len(r.sent)+len(r.failed) == 0 {
		r.mu.Unlock()
		return
	}
	title, msg := summary(r.sent, r.failed)
	r.sent, r.failed = nil, nil
	if r.showing.Showing {
		r.showing = Progress{}
		r.progress(r.showing)
	}
	show := r.show
	r.mu.Unlock()

	log.Printf("transfers: %s: %s\n", title, strings.ReplaceAll(msg, "\n", " "))
	if show != nil {
		show(title, msg)
	}
}

func summary(sent []string, failed []failure) (title, msg string) {
	switch {
	case len(failed) == 0 && len(sent) == 1:
		return "File sent", fmt.Sprintf("%s is on the card.", path.Base(sent[0]))
	case len(failed) == 0:
		return "Files sent", fmt.Sprintf("All %d files are on the card.", len(sent))
	case len(failed) == 1 && len(sent) == 0 && failed[0].why.title != "":
		return failed[0].why.title, failed[0].why.msg
	case len(failed) == 1 && len(sent) == 0:
		return "The file was not sent", fmt.Sprintf("%s was not sent.\n\n%s", path.Base(failed[0].path), clip(failed[0].err.Error(), 300))
	}

	var why message
	for _, f := range failed {
		if f.why.title != "" {
			why = f.why
		}
	}

	const most = 8
	var b strings.Builder
	switch len(sent) {
	case 0:
	case 1:
		b.WriteString("1 file is on the card.\n\n")
	default:
		fmt.Fprintf(&b, "%d files are on the card.\n\n", len(sent))
	}
	b.WriteString("Not sent:")
	for i, f := range failed {
		if i == most {
			fmt.Fprintf(&b, "\n  ...and %d more", len(failed)-most)
			break
		}
		fmt.Fprintf(&b, "\n  %s", path.Base(f.path))
	}
	if why.title != "" {
		fmt.Fprintf(&b, "\n\n%s", why.msg)
	} else {
		fmt.Fprintf(&b, "\n\n%s", clip(failed[len(failed)-1].err.Error(), 300))
	}
	if len(sent) == 0 {
		return "The files were not sent", b.String()
	}
	return "Some files were not sent", b.String()
}

func clip(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max-1]) + "…"
}
