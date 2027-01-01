package fxpaklink

// When the settings do not say where the Link is, the driver asks the network. A sd2snes+ Link answers that it serves
// usb2snes, and under which name (multicast DNS, service discovery): sd2snes, or the one its owner gave it, which the
// Link allows since 1.2. So a Link is found whatever its name, and so are several of them.

import (
	"context"
	"log"
	"net"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/net/dns/dnsmessage"
)

const (
	linkService = "_usb2snes._tcp.local."

	// how often the network is asked while no Link gives a sign of life, and while one does: another one may be
	// switched on, or that one be given a new name.
	searchEvery      = 3 * time.Second
	searchEveryFound = 10 * time.Second
	// how long a search listens, and how long the first list waits for it so that no Link is missing from that
	// list. A Link answers within a quarter of a second.
	searchLasts = 2 * time.Second
	answersWait = 400 * time.Millisecond

	// a Link that has been silent for this long leaves the list, as long as another one is there.
	forgetAfter = 2 * time.Minute

	// how many Links are kept, and how many earlier names of each, should something announce them without end.
	mostLinks = 16
	mostNames = 4
)

// foundLink is a Link that said where it is.
type foundLink struct {
	host    string    // its name and port, as SNI shows them: salon.local:23074
	addr    string    // its address and port
	earlier []string  // the hosts it was before it got this name, the latest last
	heard   time.Time // when it last said so
	alive   time.Time // its last sign of life of any kind
}

// linkSearch knows the Links of the network.
type linkSearch struct {
	usual string // the host that comes first in the list
	// ask asks the network who is there and reports each answer, until ctx ends.
	ask func(ctx context.Context, heard func(host, addr string))
	// passed is told when a name that a Link had is given to another one.
	passed func(host string)

	mu       sync.Mutex
	links    []foundLink
	started  time.Time     // when the last search started
	running  chan struct{} // closed when the search in progress ends, nil when there is none
	searched bool          // whether a search has ended
}

func newLinkSearch(usual string, passed func(host string)) *linkSearch {
	return &linkSearch{usual: usual, passed: passed, ask: func(ctx context.Context, heard func(host, addr string)) {
		askForLinks(ctx, mdnsGroup, localAddresses(), heard)
	}}
}

// refresh starts a search when the last one is too old. It does not wait for the answers.
func (s *linkSearch) refresh() {
	s.mu.Lock()
	defer s.mu.Unlock()
	every := searchEvery
	if slices.ContainsFunc(s.links, func(l foundLink) bool { return time.Since(l.alive) < searchEveryFound }) {
		every = searchEveryFound
	}
	if s.running != nil || time.Since(s.started) < every {
		return
	}

	done := make(chan struct{})
	s.running, s.started = done, time.Now()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), searchLasts)
		defer cancel()
		s.ask(ctx, s.note)

		s.mu.Lock()
		defer s.mu.Unlock()
		s.running, s.searched = nil, true
		close(done)
	}()
}

// settle waits until the Links had the time to answer the very first search. Later ones make nobody wait.
func (s *linkSearch) settle() {
	s.mu.Lock()
	running, searched, left := s.running, s.searched, answersWait-time.Since(s.started)
	s.mu.Unlock()
	if running == nil || searched || left <= 0 {
		return
	}
	select {
	case <-running:
	case <-time.After(left):
	}
}

// hosts lists the Links that are known, the usual name first.
func (s *linkSearch) hosts() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	silent := func(l foundLink) bool { return time.Since(l.alive) > forgetAfter }
	// the last ones stay, for the menu to say that they are not found
	if slices.ContainsFunc(s.links, func(l foundLink) bool { return !silent(l) }) {
		s.links = slices.DeleteFunc(s.links, silent)
	}
	hosts := make([]string, len(s.links))
	for i, l := range s.links {
		hosts[i] = l.host
	}
	return hosts
}

// note keeps where a Link said it is.
func (s *linkSearch) note(host, addr string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	var earlier []string

	at := slices.IndexFunc(s.links, func(l foundLink) bool { return l.host == host })
	switch {
	case at >= 0 && s.links[at].addr == addr:
		s.links[at].heard, s.links[at].alive = now, now
		s.links[at].remember()
		return
	case at >= 0 && now.Sub(s.links[at].heard) < 2*searchEveryFound:
		// two Links with one name. They are not supposed to, and applications must not go from one console to
		// the other: stay with the first.
		return
	case at >= 0:
		log.Printf("%s: the Link %s is now at %s, it was at %s\n", driverName, hostName(host), addr, s.links[at].addr)
		earlier = s.links[at].earlier
		s.links = slices.Delete(s.links, at, at+1)
	}
	known := at >= 0

	// whatever was at this address is not there any more, or is the same Link under a new name
	s.links = slices.DeleteFunc(s.links, func(l foundLink) bool {
		if l.addr != addr {
			return false
		}
		known = true
		log.Printf("%s: the Link at %s is now called %s, it was %s\n", driverName, addr, hostName(host), hostName(l.host))
		earlier = slices.Concat(earlier, l.earlier, []string{l.host})
		return true
	})
	earlier = slices.DeleteFunc(earlier, func(name string) bool { return name == host })
	earlier = earlier[max(0, len(earlier)-mostNames):]
	if len(s.links) >= mostLinks {
		return
	}
	if !known {
		log.Printf("%s: the Link %s is at %s\n", driverName, hostName(host), addr)
	}
	for i := range s.links {
		// a name that another Link had is this one's now
		if at := slices.Index(s.links[i].earlier, host); at >= 0 {
			s.links[i].earlier = slices.Delete(s.links[i].earlier, at, at+1)
			go s.passed(host)
		}
	}
	l := foundLink{host: host, addr: addr, earlier: earlier, heard: now, alive: now}
	l.remember()
	s.links = append(s.links, l)
	slices.SortFunc(s.links, func(a, b foundLink) int {
		switch s.usual {
		case a.host:
			return -1
		case b.host:
			return 1
		}
		return strings.Compare(a.host, b.host)
	})
}

// remember lets the driver reach a Link by its name, and by those it had before: the Link does not answer to these any
// more, and an application that was connected by then goes on using them.
func (l foundLink) remember() {
	for _, host := range append([]string{l.host}, l.earlier...) {
		rememberAddress(host, l.addr)
	}
}

// earlier lists the hosts that a Link was before it got its present name.
func (s *linkSearch) earlier(host string) []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, l := range s.links {
		if l.host == host {
			return slices.Clone(l.earlier)
		}
	}
	return nil
}

// answered is for a Link that answered an application or a check, even if the network loses what it says to a search.
func (s *linkSearch) answered(host string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.links {
		if s.links[i].host == host {
			s.links[i].alive = time.Now()
		}
	}
}

// askForLinks asks `to`, from each of the `from` addresses, who serves usb2snes, and reports who answers until ctx ends.
// It asks for the usual name too, for a Link that would have that name without announcing what it serves.
func askForLinks(ctx context.Context, to *net.UDPAddr, from []net.IP, heard func(host, addr string)) {
	question := func(name string, t dnsmessage.Type) dnsmessage.Question {
		return dnsmessage.Question{Name: dnsmessage.MustNewName(name), Type: t, Class: dnsmessage.ClassINET | unicastReply}
	}
	query, err := (&dnsmessage.Message{Questions: []dnsmessage.Question{
		question(linkService, dnsmessage.TypePTR),
		question(hostName(DefaultHosts)+".", dnsmessage.TypeA),
	}}).Pack()
	if err != nil {
		return
	}
	askMulticast(ctx, query, to, from, func(packet []byte) {
		linksIn(packet, func(host, addr string) {
			// what this computer serves is not a Link, and could be this very program
			if !slices.ContainsFunc(from, func(own net.IP) bool { return own.String() == hostName(addr) }) {
				heard(host, addr)
			}
		})
	})
}

// localName is a name that a Link can have, and that is safe to show and to use in a URI.
var localName = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?\.local$`)

// linksIn reports the Links that a DNS response tells about, each with its address.
func linksIn(packet []byte, heard func(host, addr string)) {
	var m dnsmessage.Message
	if m.Unpack(packet) != nil || !m.Header.Response {
		return
	}
	records := append(m.Answers, m.Additionals...)
	where := make(map[string]net.IP)
	for _, r := range records {
		if a, ok := r.Body.(*dnsmessage.AResource); ok {
			where[strings.ToLower(r.Header.Name.String())] = a.A[:]
		}
	}
	told := make(map[string]bool) // the addresses that were reported
	report := func(name, port string) {
		name = strings.ToLower(name)
		ip := where[name]
		name = strings.TrimSuffix(name, ".")
		if ip == nil || !(ip.IsGlobalUnicast() || ip.IsLinkLocalUnicast()) || !localName.MatchString(name) {
			return
		}
		if addr := net.JoinHostPort(ip.String(), port); !told[addr] {
			told[addr] = true
			heard(net.JoinHostPort(name, port), addr)
		}
	}

	for _, r := range records {
		service, ok := r.Body.(*dnsmessage.SRVResource)
		instance, known := strings.CutSuffix(strings.ToLower(r.Header.Name.String()), "."+linkService)
		if !ok || !known {
			continue
		}
		port := strconv.Itoa(int(service.Port))
		if strings.HasPrefix(instance, "sd2snes+ link") {
			// it announces port 8080 and serves the same on 23074, the one that SNI and its settings have always
			// used: a Link must not appear under two hosts
			port = defaultPort
		}
		report(service.Target.String(), port)
	}
	// last, for a Link that announces another name and would still answer to this one
	usual, usualPort, _ := net.SplitHostPort(DefaultHosts)
	report(usual+".", usualPort)
}
