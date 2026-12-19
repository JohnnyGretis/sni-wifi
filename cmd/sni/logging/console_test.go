package logging

import (
	"bytes"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"
)

// pausedConsole blocks every write until resume is called, like a Windows console with text selected.
type pausedConsole struct {
	paused chan struct{}
	mu     sync.Mutex
	out    bytes.Buffer
}

func (c *pausedConsole) Write(p []byte) (int, error) {
	<-c.paused
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.out.Write(p)
}

func (c *pausedConsole) text() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.out.String()
}

func waitFor(t *testing.T, c *pausedConsole, want string) {
	t.Helper()
	for deadline := time.Now().Add(5 * time.Second); !strings.Contains(c.text(), want); {
		if time.Now().After(deadline) {
			t.Fatalf("the console never showed %q; it has:\n%s", want, c.text())
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestAPausedConsoleDoesNotBlockLogging(t *testing.T) {
	c := &pausedConsole{paused: make(chan struct{})}
	w := newConsoleWriter(c, 1<<16)

	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := 0; i < 100; i++ {
			fmt.Fprintf(w, "line %03d\n", i)
		}
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		close(c.paused)
		t.Fatal("writing blocked while the console was paused")
	}

	close(c.paused)
	waitFor(t, c, "line 099\n")
	var want strings.Builder
	for i := 0; i < 100; i++ {
		fmt.Fprintf(&want, "line %03d\n", i)
	}
	if c.text() != want.String() {
		t.Fatalf("lines were lost or reordered:\n%s", c.text())
	}
}

func TestAPausedConsoleKeepsABoundedAmount(t *testing.T) {
	c := &pausedConsole{paused: make(chan struct{})}
	w := newConsoleWriter(c, 100)

	for i := 0; i < 1000; i++ {
		fmt.Fprintf(w, "line %03d\n", i)
	}
	close(c.paused)
	waitFor(t, c, "not shown here")
	if n := len(c.text()); n > 500 {
		t.Fatalf("%d bytes were kept for a console that takes 100", n)
	}

	// and it goes on working afterwards
	fmt.Fprintf(w, "after\n")
	waitFor(t, c, "after\n")
}
