package fxpaklink

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gobwas/ws/wsutil"
)

// When the Link refuses a file because its radio is playing, people sometimes say that the radio was already
// stopped (the Link asks "Keep playing in the menu?" when it is closed, and the answer Yes keeps it playing).
// The Link's web page tells what the radio is doing, so the state is written to the log: it settles whether
// the refusal was right. Only the page is read; nothing is changed.

var (
	// radioStateURL is where the Link's web page tells what its radio and its menu are doing.
	radioStateURL = func(hostPort, page string) string {
		return "http://" + net.JoinHostPort(hostName(hostPort), "80") + page
	}

	// radioLogEvery is how long a host waits before its radio state is logged again: applications try again
	// by themselves, and one line per refusal would fill the log.
	radioLogEvery = 30 * time.Second

	radioLogMu sync.Mutex
	radioLogAt = map[string]time.Time{}
)

// refusedForRadio tells whether the Link closed the connection because its radio is playing.
func refusedForRadio(err error) bool {
	var closed wsutil.ClosedError
	return errors.As(err, &closed) && strings.HasPrefix(closed.Reason, "radio_active")
}

// logRadioState writes what the Link's radio is doing to the log, without making the caller wait.
func logRadioState(hostPort string) {
	radioLogMu.Lock()
	if at, ok := radioLogAt[hostPort]; ok && time.Since(at) < radioLogEvery {
		radioLogMu.Unlock()
		return
	}
	radioLogAt[hostPort] = time.Now()
	radioLogMu.Unlock()

	go func() { log.Printf("%s: %s\n", driverName, describeRadio(hostPort)) }()
}

// describeRadio reads the radio and menu state from the Link's web page, as one line for the log.
func describeRadio(hostPort string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()

	var radio struct {
		Enabled bool   `json:"enabled"`
		Active  bool   `json:"active"`
		State   string `json:"state"`
		Playing bool   `json:"playing"`
		Session bool   `json:"session"`
		Error   string `json:"error"`
	}
	if err := getJSON(ctx, radioStateURL(hostPort, "/link/radio"), &radio); err != nil {
		return fmt.Sprintf("the Link at %s refused a file because of its radio; its radio state could not be read: %v",
			hostName(hostPort), err)
	}
	line := fmt.Sprintf("the Link at %s refused a file because of its radio; radio: state=%q playing=%t session=%t active=%t enabled=%t",
		hostName(hostPort), radio.State, radio.Playing, radio.Session, radio.Active, radio.Enabled)
	if radio.Error != "" {
		line += fmt.Sprintf(" error=%q", radio.Error)
	}

	var info struct {
		ROM    string          `json:"rom"`
		FSHold json.RawMessage `json:"fsHold"`
	}
	if err := getJSON(ctx, radioStateURL(hostPort, "/link/info"), &info); err == nil {
		line += fmt.Sprintf("; menu: rom=%q fsHold=%s", info.ROM, clip(string(info.FSHold), 80))
	}
	return line
}

func getJSON(ctx context.Context, url string, v any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	// the Link is on the local network: no proxy, and its ".local" name is found the way the websocket finds it,
	// which also works where the system cannot look such names up.
	client := &http.Client{Transport: &http.Transport{Proxy: nil, DisableKeepAlives: true, DialContext: dialHost}}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s answered %s", url, resp.Status)
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(v)
}
