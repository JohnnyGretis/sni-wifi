package fxpaklink

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"
)

func init() {
	// no test reads a real Link, or whatever listens on port 80 of this computer:
	radioStateURL = func(hostPort, page string) string { return "http://127.0.0.1:1" + page }
}

// linkPage serves the Link's web page for the radio state, and counts the requests.
func linkPage(t *testing.T, radio, info string) (*httptest.Server, *int) {
	t.Helper()
	var mu sync.Mutex
	hits := new(int)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		*hits++
		mu.Unlock()
		switch r.URL.Path {
		case "/link/radio":
			fmt.Fprint(w, radio)
		case "/link/info":
			fmt.Fprint(w, info)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)

	old := radioStateURL
	radioStateURL = func(hostPort, page string) string { return srv.URL + page }
	t.Cleanup(func() { radioStateURL = old })
	return srv, hits
}

func TestDescribeRadioTellsWhatTheRadioDoes(t *testing.T) {
	linkPage(t,
		`{"enabled":true,"active":true,"state":"playing","playing":true,"session":true,"name":"secret station","url":"http://example.test/x"}`,
		`{"rom":"/sd2snes/m3nu.bin","fsHold":null}`)

	got := describeRadio("sd2snes.local:23074")
	for _, want := range []string{`state="playing"`, "playing=true", "session=true", `rom="/sd2snes/m3nu.bin"`, "fsHold=null"} {
		if !strings.Contains(got, want) {
			t.Errorf("describeRadio() = %q, want it to contain %q", got, want)
		}
	}
	// the station is not the log's business:
	if strings.Contains(got, "secret station") || strings.Contains(got, "example.test") {
		t.Errorf("describeRadio() = %q shows the station", got)
	}
}

func TestDescribeRadioWhenThePageCannotBeRead(t *testing.T) {
	srv, _ := linkPage(t, ``, ``)
	srv.Close() // nothing answers any more

	got := describeRadio("sd2snes.local:23074")
	if !strings.Contains(got, "could not be read") {
		t.Errorf("describeRadio() = %q", got)
	}
}

func TestRadioRefusalLogsTheRadioState(t *testing.T) {
	captureNotifications(t)
	_, hits := linkPage(t, `{"enabled":true,"active":true,"state":"stopped","playing":false,"session":false}`,
		`{"rom":"/sd2snes/m3nu.bin","fsHold":null}`)

	var out syncBuffer
	log.SetOutput(&out)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })

	radioLogMu.Lock()
	radioLogAt = map[string]time.Time{}
	radioLogMu.Unlock()

	f, _, dev := testDevice(t)
	f.mu.Lock()
	f.refusePut = "radio_active: a file transfer would hold the cart's menu and cut the radio's audio, try again after it ends"
	f.mu.Unlock()

	data := pattern(64 << 10)
	for range 3 { // applications try again by themselves
		if _, err := dev.PutFile(context.Background(), "/games/zelda.sfc", uint32(len(data)), bytes.NewReader(data), nil); err == nil {
			t.Fatal("PutFile() succeeded")
		}
	}

	deadline := time.Now().Add(5 * time.Second)
	for !strings.Contains(out.String(), `state="stopped"`) && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if n := strings.Count(out.String(), "because of its radio"); n != 1 {
		t.Errorf("%d radio lines in the log, want one:\n%s", n, out.String())
	}
	if !strings.Contains(out.String(), `state="stopped" playing=false`) {
		t.Errorf("the log does not tell the radio state:\n%s", out.String())
	}
	if *hits > 2 { // the radio page and the info page, once
		t.Errorf("the Link's page was read %d times", *hits)
	}
}

func TestOtherRefusalDoesNotReadTheRadio(t *testing.T) {
	captureNotifications(t)
	_, hits := linkPage(t, `{}`, `{}`)
	radioLogMu.Lock()
	radioLogAt = map[string]time.Time{}
	radioLogMu.Unlock()

	f, _, dev := testDevice(t)
	f.mu.Lock()
	f.refusePut = "the file is in use"
	f.mu.Unlock()

	data := pattern(64 << 10)
	if _, err := dev.PutFile(context.Background(), "/games/zelda.sfc", uint32(len(data)), bytes.NewReader(data), nil); err == nil {
		t.Fatal("PutFile() succeeded")
	}
	time.Sleep(200 * time.Millisecond)
	if *hits != 0 {
		t.Errorf("the Link's page was read %d times for a refusal that is not about the radio", *hits)
	}
}

type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}
