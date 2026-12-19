package logging

import (
	"fmt"
	"io"
	"sync"
)

// consoleWriter passes what it is given on to a console from a goroutine of its own, so that a console that
// stops taking output does not stop the program. On Windows that happens as soon as someone clicks in the
// console window: text is being selected, and every write waits until the selection ends.
type consoleWriter struct {
	out   io.Writer
	limit int

	mu      sync.Mutex
	pending []byte
	dropped int
	wake    chan struct{}
}

// newConsoleWriter keeps up to limit bytes for out while it is not taking any; writes past that are counted
// and left out.
func newConsoleWriter(out io.Writer, limit int) *consoleWriter {
	w := &consoleWriter{out: out, limit: limit, wake: make(chan struct{}, 1)}
	go w.run()
	return w
}

// Write never waits for the console and never fails: the log file has to get its copy regardless.
func (w *consoleWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	if w.dropped > 0 || len(w.pending)+len(p) > w.limit {
		w.dropped++
	} else {
		w.pending = append(w.pending, p...)
	}
	w.mu.Unlock()

	select {
	case w.wake <- struct{}{}:
	default:
	}
	return len(p), nil
}

func (w *consoleWriter) run() {
	for range w.wake {
		w.mu.Lock()
		text, dropped := w.pending, w.dropped
		w.pending, w.dropped = nil, 0
		w.mu.Unlock()

		if dropped > 0 {
			text = append(text, fmt.Sprintf("(%d lines were not shown here; they are in the log file)\n", dropped)...)
		}
		if len(text) > 0 {
			_, _ = w.out.Write(text)
		}
	}
}
