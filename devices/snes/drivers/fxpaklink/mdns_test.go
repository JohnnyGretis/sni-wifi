package fxpaklink

import (
	"context"
	"net"
	"testing"
	"time"

	"golang.org/x/net/dns/dnsmessage"
)

// fakeResponder answers every query with one address record for answerName.
func fakeResponder(t *testing.T, answerName string) *net.UDPAddr {
	s, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	go func() {
		buf := make([]byte, 1500)
		for {
			_, from, err := s.ReadFromUDP(buf)
			if err != nil {
				return
			}
			name := dnsmessage.MustNewName(answerName)
			p, _ := (&dnsmessage.Message{
				Header: dnsmessage.Header{Response: true, Authoritative: true},
				Answers: []dnsmessage.Resource{{
					Header: dnsmessage.ResourceHeader{Name: name, Type: dnsmessage.TypeA, Class: dnsmessage.ClassINET},
					Body:   &dnsmessage.AResource{A: [4]byte{10, 1, 2, 3}},
				}},
			}).Pack()
			_, _ = s.WriteToUDP(p, from)
		}
	}()
	return s.LocalAddr().(*net.UDPAddr)
}

func TestLookupMDNS(t *testing.T) {
	old := mdnsTimeout
	mdnsTimeout = 500 * time.Millisecond
	t.Cleanup(func() { mdnsTimeout = old })
	from := []net.IP{net.IPv4(127, 0, 0, 1)}

	ip, err := lookupMDNS(context.Background(), "sd2snes.local", fakeResponder(t, "SD2SNES.local."), from)
	if err != nil || ip.String() != "10.1.2.3" {
		t.Fatalf("lookupMDNS = %v, %v", ip, err)
	}

	// an answer about another name must be ignored
	ip, err = lookupMDNS(context.Background(), "sd2snes.local", fakeResponder(t, "printer.local."), from)
	if err == nil {
		t.Fatalf("lookupMDNS accepted another name's address %v", ip)
	}

	if _, err = lookupMDNS(context.Background(), "sd2snes.local", fakeResponder(t, "sd2snes.local."), nil); err == nil {
		t.Fatal("lookupMDNS found something without any network")
	}
}
