package fxpaklink

import (
	"context"
	"encoding/hex"
	"fmt"
	"maps"
	"net"
	"net/url"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alttpo/snes-devices/devices"
	"github.com/alttpo/snes-devices/protos/sni"
	"golang.org/x/net/dns/dnsmessage"
)

// realAnswer is what a sd2snes+ Link (1.2.0b6) answers to a search, with its address replaced by 192.0.2.10.
const realAnswer = "00008400000100020000000307736432736e6573056c6f63616c0000018001c00c00010001000000780004c000020a" +
	"095f75736232736e6573045f746370c014000c00010000119400100d736432736e65732b204c696e6bc02fc04a00210001000000780008" +
	"000000001f90c00cc04a0010000100001194000100c00c00010001000000780004c000020a"

// answerOf is what something that serves `service` answers. Without an ip it does not say where it is.
func answerOf(t testing.TB, service, instance, name string, port uint16, ip ...byte) []byte {
	t.Helper()
	full, target := dnsmessage.MustNewName(instance+"."+service), dnsmessage.MustNewName(name)
	header := func(name dnsmessage.Name, kind dnsmessage.Type) dnsmessage.ResourceHeader {
		return dnsmessage.ResourceHeader{Name: name, Type: kind, Class: dnsmessage.ClassINET, TTL: 120}
	}
	m := dnsmessage.Message{
		Header: dnsmessage.Header{Response: true, Authoritative: true},
		Answers: []dnsmessage.Resource{
			{Header: header(dnsmessage.MustNewName(service), dnsmessage.TypePTR), Body: &dnsmessage.PTRResource{PTR: full}},
		},
		Additionals: []dnsmessage.Resource{
			{Header: header(full, dnsmessage.TypeSRV), Body: &dnsmessage.SRVResource{Port: port, Target: target}},
		},
	}
	if len(ip) == 4 {
		m.Additionals = append(m.Additionals, dnsmessage.Resource{
			Header: header(target, dnsmessage.TypeA), Body: &dnsmessage.AResource{A: [4]byte(ip)},
		})
	}
	packet, err := m.Pack()
	if err != nil {
		t.Fatal(err)
	}
	return packet
}

func TestLinksIn(t *testing.T) {
	usual, err := hex.DecodeString(realAnswer)
	if err != nil {
		t.Fatal(err)
	}
	question := slices.Clone(usual)
	question[2] &^= 0x80 // no longer marked as an answer
	const link = "sd2snes+ Link"

	// a Link that has a name of its own and still answers to the usual one, and one that announces nothing
	var both, silent dnsmessage.Message
	if err := both.Unpack(answerOf(t, linkService, link, "salon.local.", 8080, 192, 0, 2, 10)); err != nil {
		t.Fatal(err)
	}
	if err := silent.Unpack(usual); err != nil {
		t.Fatal(err)
	}
	silent.Answers, silent.Additionals = silent.Answers[:1], nil // its address only
	both.Answers = append(silent.Answers[:1:1], both.Answers...)
	twoNames, err := both.Pack()
	if err != nil {
		t.Fatal(err)
	}
	addressOnly, err := silent.Pack()
	if err != nil {
		t.Fatal(err)
	}

	for _, c := range []struct {
		what   string
		packet []byte
		want   string
	}{
		{"a Link as it comes", usual, "sd2snes.local:23074 at 192.0.2.10:23074"},
		{"a Link with a name of its own", answerOf(t, linkService, link, "Salon-2.local.", 8080, 192, 0, 2, 11), "salon-2.local:23074 at 192.0.2.11:23074"},
		{"a second Link, renamed by the network", answerOf(t, linkService, link+"-2", "sd2snes-2.local.", 8080, 192, 0, 2, 12), "sd2snes-2.local:23074 at 192.0.2.12:23074"},
		{"something else that serves usb2snes", answerOf(t, linkService, "My server", "tower.local.", 9000, 192, 0, 2, 13), "tower.local:9000 at 192.0.2.13:9000"},
		{"a Link with two names", twoNames, "salon.local:23074 at 192.0.2.10:23074"},
		{"a Link that does not say what it serves", addressOnly, "sd2snes.local:23074 at 192.0.2.10:23074"},
		{"another service", answerOf(t, "_http._tcp.local.", link, "salon.local.", 80, 192, 0, 2, 11), ""},
		{"no address", answerOf(t, linkService, link, "salon.local.", 8080), ""},
		{"this computer", answerOf(t, linkService, link, "salon.local.", 8080, 127, 0, 0, 1), ""},
		{"a name from elsewhere", answerOf(t, linkService, link, "salon.example.", 8080, 192, 0, 2, 11), ""},
		{"a name with a space", answerOf(t, linkService, link, "my console.local.", 8080, 192, 0, 2, 11), ""},
		{"a name with a slash", answerOf(t, linkService, link, "a/b.local.", 8080, 192, 0, 2, 11), ""},
		{"a name that starts with a hyphen", answerOf(t, linkService, link, "-a.local.", 8080, 192, 0, 2, 11), ""},
		{"a question", question, ""},
		{"nothing", nil, ""},
		{"half an answer", usual[:60], ""},
	} {
		var got []string
		linksIn(c.packet, func(host, addr string) { got = append(got, host+" at "+addr) })
		if strings.Join(got, ", ") != c.want {
			t.Errorf("%s: %q, want %q", c.what, got, c.want)
		}
	}
}

func FuzzLinksIn(f *testing.F) {
	usual, _ := hex.DecodeString(realAnswer)
	f.Add(usual)
	f.Add(answerOf(f, linkService, "sd2snes+ Link", "salon.local.", 8080, 192, 0, 2, 11))
	f.Fuzz(func(t *testing.T, packet []byte) {
		linksIn(packet, func(host, addr string) {
			for _, hostPort := range []string{host, addr} {
				if _, err := url.Parse((&url.URL{Scheme: driverName, Host: hostPort}).String()); err != nil {
					t.Fatalf("%q cannot be used in a URI: %v", hostPort, err)
				}
			}
			if ip, _, _ := net.SplitHostPort(addr); net.ParseIP(ip) == nil || net.ParseIP(ip).IsLoopback() {
				t.Fatalf("bad address %q", addr)
			}
		})
	})
}

func TestAskForLinksHearsThemAll(t *testing.T) {
	s, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	usual, _ := hex.DecodeString(realAnswer)
	answers := [][]byte{{1, 2, 3}, answerOf(t, linkService, "sd2snes+ Link", "salon.local.", 8080, 192, 0, 2, 11), usual,
		answerOf(t, linkService, "Me", "me.local.", 23074, 192, 0, 2, 99)}
	go func() {
		buf := make([]byte, 1500)
		for {
			n, from, err := s.ReadFromUDP(buf)
			if err != nil {
				return
			}
			var m dnsmessage.Message
			_ = m.Unpack(buf[:n])
			var asked []string
			for _, q := range m.Questions {
				asked = append(asked, fmt.Sprintf("%s %v %x", q.Name, q.Type, uint16(q.Class)))
			}
			if got := strings.Join(asked, ", "); got != "_usb2snes._tcp.local. TypePTR 8001, sd2snes.local. TypeA 8001" {
				t.Errorf("asked %q", got)
			}
			for _, a := range answers {
				_, _ = s.WriteToUDP(a, from)
			}
		}
	}()

	heard := map[string]string{}
	ask := func(from ...net.IP) time.Duration {
		ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
		defer cancel()
		start := time.Now()
		askForLinks(ctx, s.LocalAddr().(*net.UDPAddr), from, func(host, addr string) { heard[host] = addr })
		return time.Since(start)
	}
	if took := ask(); took > 200*time.Millisecond || len(heard) != 0 {
		t.Errorf("without any network: %v after %v", heard, took)
	}
	ask(net.IPv4(127, 0, 0, 1), net.IPv4(192, 0, 2, 99)) // the second one cannot be listened on, and is this computer
	if want := map[string]string{"salon.local:23074": "192.0.2.11:23074", "sd2snes.local:23074": "192.0.2.10:23074"}; !maps.Equal(heard, want) {
		t.Errorf("heard %v, want %v", heard, want)
	}
}

// fakeNetwork answers the searches.
type fakeNetwork struct {
	mu    sync.Mutex
	links map[string]string // where each host is
	asked int
	slow  bool // whether it answers as a real one does: after a while, and nothing says that no more will come
	lost  bool // whether the first answers are lost, so that only the question that is asked again gets any
}

func (n *fakeNetwork) ask(ctx context.Context, heard func(host, addr string)) {
	n.mu.Lock()
	n.asked++
	links, slow, lost := maps.Clone(n.links), n.slow, n.lost
	n.mu.Unlock()
	if slow {
		time.Sleep(100 * time.Millisecond)
		defer func() { <-ctx.Done() }()
	}
	if lost {
		time.Sleep(mdnsRepeat)
	}
	for host, addr := range links {
		heard(host, addr)
	}
}

func (n *fakeNetwork) set(links map[string]string) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.links = links
}

func (n *fakeNetwork) count() int {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.asked
}

// onNetwork makes a driver without a setting. It never asks the real network, where there may be a real Link.
func onNetwork(t *testing.T, usual string, n *fakeNetwork) *Driver {
	d := newDriver([]string{usual})
	d.search = newLinkSearch(usual, d.letGo)
	d.search.ask = n.ask
	t.Cleanup(func() {
		// nothing may still run when another test changes the delays
		for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(5 * time.Millisecond) {
			d.search.mu.Lock()
			busy := d.search.running != nil
			d.search.mu.Unlock()
			d.mu.Lock()
			for _, state := range d.states {
				busy = busy || state.running != nil
			}
			d.mu.Unlock()
			if !busy {
				break
			}
		}
		for _, host := range d.search.hosts() {
			forgetAddress(host)
		}
		d.DisconnectAll()
	})
	return d
}

// searchAgain makes a search as if the last one was long ago, and waits for its end.
func searchAgain(d *Driver) {
	for old := false; !old; {
		searchEnds(d)
		d.search.mu.Lock()
		if old = d.search.running == nil; old {
			d.search.started = time.Time{}
		}
		d.search.mu.Unlock()
	}
	d.search.refresh()
	searchEnds(d)
}

// searchEnds waits for the end of the search in progress, if there is one.
func searchEnds(d *Driver) {
	d.search.mu.Lock()
	running := d.search.running
	d.search.mu.Unlock()
	if running != nil {
		<-running
	}
}

func detected(t *testing.T, d *Driver) (hosts []string) {
	t.Helper()
	devs, err := d.Detect()
	if err != nil {
		t.Fatal(err)
	}
	for _, dev := range devs {
		hosts = append(hosts, hostName(dev.Uri.Host))
	}
	return hosts
}

// nobody is a host where nothing listens.
func nobody(t *testing.T) string {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	return ln.Addr().String()
}

func TestOnlyTheDefaultSettingSearches(t *testing.T) {
	for setting, want := range map[string]bool{
		DefaultHosts:                 true,
		" SD2SNES.local ":            true,
		"salon.local":                false,
		"192.168.1.50:23074":         false,
		"sd2snes.local:8080":         false,
		"sd2snes.local, salon.local": false,
	} {
		d := driverFor(parseHosts(setting))
		if got := d.search != nil; got != want {
			t.Errorf("setting %q: searches: %v, want %v", setting, got, want)
		}
		if want && !slices.Equal(d.hosts, []string{DefaultHosts}) {
			t.Errorf("setting %q: hosts %q", setting, d.hosts)
		}
	}
}

func TestDetectFindsALinkWithAnotherName(t *testing.T) {
	// the usual name leads nowhere, and it takes long to know that:
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	gone := make(chan struct{})
	defer close(gone)
	defer ln.Close()
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go func() { <-gone; _ = conn.Close() }()
		}
	}()

	f := newFakeLink(t)
	d := onNetwork(t, ln.Addr().String(), &fakeNetwork{slow: true, links: map[string]string{"salon.local:23074": f.host()}})
	if got := d.statusLines(); len(got) != 1 || !strings.Contains(got[0], "looking for the console") {
		t.Errorf("before the first search: %q", got)
	}
	start := time.Now()
	if got := detected(t, d); !slices.Equal(got, []string{"salon.local"}) || time.Since(start) > firstWait-500*time.Millisecond {
		t.Fatalf("first list: %q after %v", got, time.Since(start))
	}
	start = time.Now()
	if got := detected(t, d); !slices.Equal(got, []string{"salon.local"}) || time.Since(start) > 100*time.Millisecond {
		t.Errorf("second list: %q after %v", got, time.Since(start))
	}
	if got := d.statusLines(); len(got) != 1 || !strings.HasPrefix(got[0], "Wi-Fi: salon.local - console found") {
		t.Errorf("status: %q", got)
	}
	dev := d.Device(&url.URL{Scheme: driverName, Host: "salon.local:23074"})
	if got, err := dev.FetchFields(context.Background(), sni.Field_DeviceName); err != nil || got[0] != "sd2snes Mk.III" {
		t.Errorf("FetchFields() = %q, %v", got, err)
	}
}

func TestDetectListsEveryLink(t *testing.T) {
	usual, zelda, chambre, empty := newFakeLink(t), newFakeLink(t), newFakeLink(t), newFakeLink(t)
	setNoCart(empty, true)
	usualHost := "localhost:" + usual.host()[strings.LastIndex(usual.host(), ":")+1:]
	d := onNetwork(t, usualHost, &fakeNetwork{slow: true, links: map[string]string{
		"zelda.local:23074": zelda.host(), "chambre.local:23074": chambre.host(), usualHost: usual.host(), "vide.local:23074": empty.host(),
	}})
	// the first list has them all. The usual one is first, which is what a program that does not ask takes:
	for range 2 {
		if got := detected(t, d); !slices.Equal(got, []string{"localhost", "chambre.local", "zelda.local"}) {
			t.Fatalf("found %q", got)
		}
	}
	if got := strings.Join(d.statusLines(), "\n"); strings.Count(got, "console found") != 3 || !strings.Contains(got, "Wi-Fi: vide.local - console not found") {
		t.Errorf("status:\n%s", got)
	}
}

func TestFirstListHasALinkWhoseFirstAnswerIsLost(t *testing.T) {
	// the lookup of the usual name takes as long as people wait for it, as when nobody has that name
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close() // it never answers
	f := newFakeLink(t)
	d := onNetwork(t, ln.Addr().String(), &fakeNetwork{slow: true, lost: true, links: map[string]string{"salon.local:23074": f.host()}})
	start := time.Now()
	if got := detected(t, d); !slices.Equal(got, []string{"salon.local"}) || time.Since(start) > firstWait+time.Second {
		t.Errorf("first list: %q after %v", got, time.Since(start))
	}
}

func TestUsualNameIsUsedWhenTheNetworkSaysNothing(t *testing.T) {
	f := newFakeLink(t)
	n := &fakeNetwork{slow: true}
	usual := "localhost:" + f.host()[strings.LastIndex(f.host(), ":")+1:]
	d := onNetwork(t, usual, n)
	if got := detected(t, d); !slices.Equal(got, []string{"localhost"}) {
		t.Fatalf("found %q", got)
	}
	// from then on nobody waits for a search:
	d.search.mu.Lock()
	d.search.started = time.Time{}
	d.search.mu.Unlock()
	start := time.Now()
	if got := detected(t, d); !slices.Equal(got, []string{"localhost"}) || time.Since(start) > 200*time.Millisecond {
		t.Errorf("then found %q after %v", got, time.Since(start))
	}
}

func TestNoLinkAtAll(t *testing.T) {
	n := &fakeNetwork{slow: true}
	d := onNetwork(t, nobody(t), n)
	start := time.Now()
	if got := detected(t, d); len(got) != 0 || time.Since(start) > firstWait {
		t.Errorf("first list: %q after %v", got, time.Since(start))
	}
	start = time.Now()
	for range 5 {
		if got := detected(t, d); len(got) != 0 {
			t.Errorf("found %q", got)
		}
	}
	if took := time.Since(start); took > 100*time.Millisecond {
		t.Errorf("five more lists took %v", took)
	}
	if got := d.statusLines(); len(got) != 1 || !strings.Contains(got[0], "127.0.0.1 - console not found") {
		t.Errorf("status: %q", got)
	}

	// only the first search makes people wait
	searchEnds(d)
	d.search.mu.Lock()
	d.search.started = time.Time{}
	d.search.mu.Unlock()
	start = time.Now()
	if got := detected(t, d); len(got) != 0 || time.Since(start) > 200*time.Millisecond {
		t.Errorf("during the second search: %q after %v", got, time.Since(start))
	}
	if searchEnds(d); n.count() != 2 {
		t.Errorf("%d searches, want 2", n.count())
	}
}

func TestLinkIsRenamedWhileAnApplicationUsesIt(t *testing.T) {
	quickPresence(t)
	said := captureNotifications(t)
	f := newFakeLink(t)
	n := &fakeNetwork{links: map[string]string{"avant.local:23074": f.host()}}
	d := onNetwork(t, nobody(t), n)
	if got := detected(t, d); !slices.Equal(got, []string{"avant.local"}) {
		t.Fatalf("found %q", got)
	}
	dev := d.Device(&url.URL{Scheme: driverName, Host: "avant.local:23074"})
	read := func(when string) {
		t.Helper()
		if _, err := dev.FetchFields(context.Background(), sni.Field_DeviceName); err != nil {
			t.Errorf("%s: %v", when, err)
		}
	}
	read("before")

	n.set(map[string]string{"apres.local:23074": f.host()})
	searchAgain(d)
	if got := detected(t, d); !slices.Equal(got, []string{"apres.local"}) {
		t.Errorf("after the new name: found %q", got)
	}
	read("after the new name")
	f.dropAll()
	read("after the new name and a cut")
	time.Sleep(2 * lostAfter)
	if got := detected(t, d); !slices.Equal(got, []string{"apres.local"}) || len(said.all()) != 0 {
		t.Errorf("later: found %q, said %q", got, said.all())
	}
}

// With two consoles, the name that the first one had is given to the second one. It leads to the second one from then on,
// even though a connection to the first one is still open under it.
func TestNameGivenToAnotherLink(t *testing.T) {
	first, second := newFakeLink(t), newFakeLink(t)
	first.snes[0xF50000], second.snes[0xF50000] = 1, 2
	n := &fakeNetwork{links: map[string]string{"un.local:23074": first.host(), "deux.local:23074": second.host()}}
	d := onNetwork(t, nobody(t), n)
	letGo := make(chan string, 1)
	d.search.passed = func(host string) {
		d.letGo(host)
		letGo <- host
	}
	if got := detected(t, d); !slices.Equal(got, []string{"deux.local", "un.local"}) {
		t.Fatalf("found %q", got)
	}
	read := func(name string) (from byte, err error) {
		dev := d.Device(&url.URL{Scheme: driverName, Host: name + ".local:23074"})
		got, err := dev.MultiReadMemory(context.Background(), devices.MemoryReadRequest{RequestAddress: pak(0xF50000), Size: 1})
		if err != nil {
			return 0, err
		}
		return got[0].Data[0], nil
	}
	// rename gives the first console a new name, and its old one to the second console
	rename := func(name, newName string) {
		t.Helper()
		n.set(map[string]string{newName + ".local:23074": first.host()})
		searchAgain(d)
		n.set(map[string]string{newName + ".local:23074": first.host(), name + ".local:23074": second.host()})
		searchAgain(d)
		select {
		case <-letGo:
		case <-time.After(3 * time.Second):
			t.Errorf("nobody was told that %s is another Link", name)
		}
		if got, want := detected(t, d), []string{newName + ".local", name + ".local"}; !slices.Equal(got, want) {
			t.Errorf("after the new names: found %q, want %q", got, want)
		}
	}
	if from, err := read("un"); from != 1 {
		t.Fatalf("un is console %d, %v", from, err)
	}

	rename("un", "salon")
	// an application that was using the first console by that name learns that it is not there any more
	if from, err := read("un"); !devices.IsFatal(err) {
		t.Errorf("the application that was connected: console %d, %v", from, err)
	}
	for name, want := range map[string]byte{"un": 2, "salon": 1} {
		if from, err := read(name); from != want {
			t.Errorf("%s is console %d, %v; want %d", name, from, err, want)
		}
	}

	// when none uses it any more, the next application has nothing to learn
	d.opened["salon.local:23074"].requested.Store(time.Now().Add(-time.Hour).UnixNano())
	rename("salon", "bleu")
	for name, want := range map[string]byte{"salon": 2, "bleu": 1} {
		if from, err := read(name); from != want {
			t.Errorf("then %s is console %d, %v; want %d", name, from, err, want)
		}
	}
}

func TestLostConsoleWithAnotherNameIsNotified(t *testing.T) {
	quickPresence(t)
	said := captureNotifications(t)
	f := newFakeLink(t)
	d := onNetwork(t, nobody(t), &fakeNetwork{links: map[string]string{"salon.local:23074": f.host()}})
	detectUntil(t, d, true)
	dev := d.Device(&url.URL{Scheme: driverName, Host: "salon.local:23074"})
	if _, err := dev.FetchFields(context.Background(), sni.Field_DeviceName); err != nil {
		t.Fatal(err)
	}

	setNoCart(f, true)
	f.dropAll()
	detectUntil(t, d, false)
	said.waitFor(t, `Console lost over Wi-Fi: Link "salon" (salon.local): SNI no longer reaches the console.`, 3*time.Second)
	if got := d.statusLines(); len(got) != 1 || !strings.Contains(got[0], "salon.local - console not found") {
		t.Errorf("status: %q", got)
	}
	setNoCart(f, false)
	detectUntil(t, d, true)
	said.waitFor(t, `Console found again: Link "salon" (salon.local): SNI reaches the console again.`, 3*time.Second)
}

func TestMessagesUseTheNameOfTheMoment(t *testing.T) {
	quickPresence(t)
	said := captureNotifications(t)
	f := newFakeLink(t)
	n := &fakeNetwork{links: map[string]string{"avant.local:23074": f.host()}}
	d := onNetwork(t, nobody(t), n)
	rename := func(name string) {
		n.set(map[string]string{name + ".local:23074": f.host()})
		searchAgain(d)
	}
	detectUntil(t, d, true)
	dev := d.Device(&url.URL{Scheme: driverName, Host: "avant.local:23074"})
	if _, err := dev.FetchFields(context.Background(), sni.Field_DeviceName); err != nil {
		t.Fatal(err)
	}

	// the application knows the Link by its first name only
	rename("apres")
	detectUntil(t, d, true)
	setNoCart(f, true)
	f.dropAll()
	detectUntil(t, d, false)
	said.waitFor(t, `Console lost over Wi-Fi: Link "apres" (apres.local)`, 3*time.Second)

	// named again before it is back
	rename("salon")
	detectUntil(t, d, false)
	setNoCart(f, false)
	detectUntil(t, d, true)
	said.waitFor(t, `Console found again: Link "salon" (salon.local)`, 3*time.Second)
	if got := said.all(); len(got) != 2 {
		t.Errorf("said %q, want lost then found", got)
	}

	// nothing answers to the first name any more, but it still leads to the Link
	f.dropAll()
	forgetAddress("avant.local:23074")
	searchAgain(d)
	if _, err := dev.FetchFields(context.Background(), sni.Field_DeviceName); err != nil {
		t.Errorf("by its first name: %v", err)
	}
}

func TestLinkName(t *testing.T) {
	for host, want := range map[string]string{
		"sd2snes.local:23074": `Link "sd2snes" (sd2snes.local)`,
		"salon.local:23074":   `Link "salon" (salon.local)`,
		"192.168.1.50:23074":  "Link 192.168.1.50",
		"link.maison:23074":   "Link link.maison",
	} {
		if got := linkName(host); got != want {
			t.Errorf("%s: %s, want %s", host, got, want)
		}
	}
}

func TestEarlierNamesOfALink(t *testing.T) {
	const a, b = "192.0.2.10:23074", "192.0.2.11:23074"
	passed := make(chan string, 9)
	s := newLinkSearch("usual", func(host string) { passed <- host })
	t.Cleanup(func() {
		for _, host := range []string{"x", "y", "z", "n0", "n1", "n2", "n3", "n4", "n5"} {
			forgetAddress(host)
		}
	})
	want := func(host, names string) {
		t.Helper()
		if got := strings.Join(s.earlier(host), " "); got != names {
			t.Errorf("%s was %q before, want %q", host, got, names)
		}
	}
	s.note("x", a)
	want("x", "")
	s.note("y", a)
	want("y", "x")
	want("x", "")
	s.note("x", a)
	want("x", "y")
	s.note("z", b)
	want("z", "")

	// the router gave it another address
	for i := range s.links {
		s.links[i].heard = time.Now().Add(-time.Hour)
	}
	s.note("x", "192.0.2.12:23074")
	want("x", "y")

	for i := range 6 {
		s.note(fmt.Sprintf("n%d", i), "192.0.2.12:23074")
	}
	want("n5", "n1 n2 n3 n4")

	// another Link takes one of these names: it leads to that one from now on
	leads := func(host, addr string) {
		t.Helper()
		if got, _ := rememberedAddress(host); got != addr {
			t.Errorf("%s leads to %q, want %q", host, got, addr)
		}
	}
	leads("n4", "192.0.2.12:23074")
	s.note("n4", b)
	s.note("n5", "192.0.2.12:23074")
	want("n5", "n1 n2 n3")
	leads("n3", "192.0.2.12:23074")
	leads("n4", b)
	select {
	case got := <-passed:
		if got != "n4" || len(passed) != 0 {
			t.Errorf("%s passed to another Link, and %d more; want n4", got, len(passed))
		}
	case <-time.After(3 * time.Second):
		t.Error("nobody was told that n4 is another Link")
	}
}

func TestKnownLinks(t *testing.T) {
	const a, b = "192.0.2.10:23074", "192.0.2.11:23074"
	known := func(s *linkSearch) string {
		s.hosts()
		var all []string
		for _, l := range s.links {
			all = append(all, hostName(l.host)+" "+hostName(l.addr))
		}
		return strings.Join(all, ", ")
	}
	at := func(s *linkSearch, host string) *foundLink {
		return &s.links[slices.IndexFunc(s.links, func(l foundLink) bool { return l.host == host })]
	}
	t.Cleanup(func() {
		for _, host := range []string{"usual:1", "salon:1", "chambre:1"} {
			forgetAddress(host)
		}
	})

	s := newLinkSearch("usual:1", func(string) {})
	s.note("salon:1", a)
	s.note("usual:1", b)
	s.note("salon:1", a)
	if got := known(s); got != "usual 192.0.2.11, salon 192.0.2.10" {
		t.Errorf("two Links: %s", got)
	}
	if addr, _ := rememberedAddress("salon:1"); addr != a {
		t.Errorf("salon is remembered at %q", addr)
	}

	// a second Link with a name that is taken: applications stay with the first
	s.note("salon:1", "192.0.2.12:23074")
	if addr, _ := rememberedAddress("salon:1"); known(s) != "usual 192.0.2.11, salon 192.0.2.10" || addr != a {
		t.Errorf("a name used twice: %s, remembered at %q", known(s), addr)
	}
	// but one that has not been heard at its address for a while has moved
	at(s, "salon:1").heard = time.Now().Add(-3 * searchEveryFound)
	s.note("salon:1", "192.0.2.12:23074")
	if addr, _ := rememberedAddress("salon:1"); known(s) != "usual 192.0.2.11, salon 192.0.2.12" || addr != "192.0.2.12:23074" {
		t.Errorf("a new address: %s, remembered at %q", known(s), addr)
	}

	// a new name, and then the address of another one
	s.note("chambre:1", "192.0.2.12:23074")
	if got := known(s); got != "usual 192.0.2.11, chambre 192.0.2.12" {
		t.Errorf("a new name: %s", got)
	}
	at(s, "chambre:1").heard = time.Now().Add(-3 * searchEveryFound)
	s.note("chambre:1", b)
	if got := known(s); got != "chambre 192.0.2.11" {
		t.Errorf("the address of another one: %s", got)
	}

	// one that says nothing any more leaves, unless it is the only one
	old := time.Now().Add(-2 * forgetAfter)
	at(s, "chambre:1").alive = old
	if got := known(s); got != "chambre 192.0.2.11" {
		t.Errorf("the only one left: %s", got)
	}
	s.note("salon:1", a)
	if got := known(s); got != "salon 192.0.2.10" {
		t.Errorf("once another one is there: %s", got)
	}
	s.note("chambre:1", b)
	at(s, "chambre:1").alive = old
	s.answered("chambre:1")
	if got := known(s); got != "chambre 192.0.2.11, salon 192.0.2.10" {
		t.Errorf("one that answers applications: %s", got)
	}

	for i := range 100 {
		s.note(fmt.Sprintf("x%d:1", i), fmt.Sprintf("198.51.100.%d:1", i))
		forgetAddress(fmt.Sprintf("x%d:1", i))
	}
	if len(s.links) != mostLinks {
		t.Errorf("%d Links kept, want %d", len(s.links), mostLinks)
	}
}

func TestSearchesAreFarApart(t *testing.T) {
	f := newFakeLink(t)
	n := &fakeNetwork{}
	d := onNetwork(t, nobody(t), n)
	ago := func(since time.Duration) int {
		t.Helper()
		before := n.count()
		d.search.mu.Lock()
		d.search.started = time.Now().Add(-since)
		for i := range d.search.links {
			d.search.links[i].alive = time.Now()
		}
		d.search.mu.Unlock()
		for range 20 {
			detected(t, d)
		}
		searchEnds(d)
		return n.count() - before
	}
	for range 20 {
		detected(t, d)
	}
	searchEnds(d)
	if n.count() != 1 {
		t.Errorf("%d searches at first, want 1", n.count())
	}
	if got := ago(searchEvery - time.Second); got != 0 {
		t.Errorf("without a Link: %d searches too soon", got)
	}
	if got := ago(searchEvery + time.Second); got != 1 {
		t.Errorf("without a Link: %d searches when it is time, want 1", got)
	}
	n.set(map[string]string{"salon.local:23074": f.host()})
	searchAgain(d)
	if got := ago(searchEvery + time.Second); got != 0 {
		t.Errorf("with a Link: %d searches too soon", got)
	}
	if got := ago(searchEveryFound + time.Second); got != 1 {
		t.Errorf("with a Link: %d searches when it is time, want 1", got)
	}
}

func TestManyListsWhileNamesChange(t *testing.T) {
	quickPresence(t)
	f, g := newFakeLink(t), newFakeLink(t)
	n := &fakeNetwork{links: map[string]string{"a.local:23074": f.host(), "b.local:23074": g.host()}}
	d := onNetwork(t, nobody(t), n)
	stop := time.Now().Add(1500 * time.Millisecond)
	var wg sync.WaitGroup
	for range 6 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for time.Now().Before(stop) {
				if devs, err := d.Detect(); err != nil || len(devs) == 0 || len(devs) > 2 {
					t.Errorf("Detect() = %d consoles, %v", len(devs), err)
				}
				d.statusLines()
				time.Sleep(time.Millisecond)
			}
		}()
	}
	for i := 0; time.Now().Before(stop); i++ {
		n.set(map[string]string{fmt.Sprintf("a%d.local:23074", i%3): f.host(), "b.local:23074": g.host()})
		searchAgain(d)
		time.Sleep(5 * time.Millisecond)
	}
	wg.Wait()
	for i := range 3 {
		forgetAddress(fmt.Sprintf("a%d.local:23074", i))
	}
	forgetAddress("a.local:23074")
}
