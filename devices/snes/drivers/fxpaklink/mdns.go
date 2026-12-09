package fxpaklink

// Windows and macOS resolve ".local" names by themselves. Linux does it only through system libraries that a
// binary built without cgo cannot use, so the driver asks the network itself when the normal lookup fails.

import (
	"context"
	"errors"
	"net"
	"strings"
	"time"

	"golang.org/x/net/dns/dnsmessage"
)

var (
	mdnsGroup   = &net.UDPAddr{IP: net.IPv4(224, 0, 0, 251), Port: 5353}
	mdnsTimeout = 3 * time.Second
)

// unicastReply is the bit of the question class that asks for an answer sent directly to the asker.
const unicastReply = 1 << 15

// dialHost dials like net.Dialer, and looks ".local" names up with multicast DNS if that fails.
func dialHost(ctx context.Context, network, address string) (net.Conn, error) {
	var d net.Dialer
	conn, err := d.DialContext(ctx, network, address)
	var dnsErr *net.DNSError
	if err == nil || !errors.As(err, &dnsErr) {
		return conn, err
	}

	host, port, splitErr := net.SplitHostPort(address)
	if splitErr != nil || !strings.HasSuffix(strings.ToLower(strings.TrimSuffix(host, ".")), ".local") {
		return nil, err
	}
	ip, mdnsErr := lookupMDNS(ctx, host, mdnsGroup, localAddresses())
	if mdnsErr != nil {
		return nil, err
	}
	return d.DialContext(ctx, network, net.JoinHostPort(ip.String(), port))
}

// localAddresses lists the IPv4 address of every network the computer can multicast on.
func localAddresses() (ips []net.IP) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil
	}
	for _, i := range interfaces {
		if i.Flags&net.FlagUp == 0 || i.Flags&net.FlagMulticast == 0 || i.Flags&net.FlagLoopback != 0 {
			continue
		}
		addresses, err := i.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addresses {
			if n, ok := a.(*net.IPNet); ok && n.IP.To4() != nil {
				ips = append(ips, n.IP.To4())
			}
		}
	}
	return ips
}

// lookupMDNS asks `to` for the IPv4 address of name, once from each of the `from` addresses, and returns
// the first answer.
func lookupMDNS(ctx context.Context, name string, to *net.UDPAddr, from []net.IP) (net.IP, error) {
	if !strings.HasSuffix(name, ".") {
		name += "."
	}
	qname, err := dnsmessage.NewName(name)
	if err != nil {
		return nil, err
	}
	query, err := (&dnsmessage.Message{Questions: []dnsmessage.Question{
		{Name: qname, Type: dnsmessage.TypeA, Class: dnsmessage.ClassINET | unicastReply},
	}}).Pack()
	if err != nil {
		return nil, err
	}

	deadline := time.Now().Add(mdnsTimeout)
	if d, ok := ctx.Deadline(); ok && d.Before(deadline) {
		deadline = d
	}

	found := make(chan net.IP, len(from))
	done := make(chan struct{}, len(from))
	var sockets []*net.UDPConn
	defer func() {
		for _, s := range sockets {
			_ = s.Close()
		}
	}()
	for _, ip := range from {
		s, err := net.ListenUDP("udp4", &net.UDPAddr{IP: ip})
		if err != nil {
			continue
		}
		sockets = append(sockets, s)
		_ = s.SetDeadline(deadline)
		if _, err = s.WriteToUDP(query, to); err != nil {
			done <- struct{}{}
			continue
		}
		go func() {
			defer func() { done <- struct{}{} }()
			buf := make([]byte, 9000)
			for {
				n, _, err := s.ReadFromUDP(buf)
				if err != nil {
					return
				}
				if answer := addressOf(buf[:n], name); answer != nil {
					found <- answer
					return
				}
			}
		}()
	}

	for waiting := len(sockets); waiting > 0; waiting-- {
		select {
		case ip := <-found:
			return ip, nil
		case <-done:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	// the last reader may have answered just before finishing:
	select {
	case ip := <-found:
		return ip, nil
	default:
		return nil, errors.New("no multicast DNS answer for " + name)
	}
}

// addressOf returns the address that a DNS response gives for name, or nil.
func addressOf(packet []byte, name string) net.IP {
	var m dnsmessage.Message
	if m.Unpack(packet) != nil || !m.Header.Response {
		return nil
	}
	for _, r := range append(m.Answers, m.Additionals...) {
		if a, ok := r.Body.(*dnsmessage.AResource); ok && strings.EqualFold(r.Header.Name.String(), name) {
			return net.IPv4(a.A[0], a.A[1], a.A[2], a.A[3])
		}
	}
	return nil
}
