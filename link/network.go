// Package link discovers a Mac on a private IPv4 subnet and transports bounded messages.
package link

import (
	"edges/state"
	"io"
	"net"
	"strings"
	"sync"
	"time"
)

const port = "49172"
const beacon = "glidepair-v1"

type Service struct {
	mu       sync.Mutex
	closed   bool
	listener io.Closer
	Mac      bool
	Store    *state.Store
	Dial     chan string
	Serve    func(*Peer)
	Report   func(string)
}
type subnet struct {
	ip   net.IP
	mask net.IPMask
}

func privateSubnet(a net.Addr) (subnet, bool) {
	n, ok := a.(*net.IPNet)
	if !ok || n.IP.To4() == nil || !n.IP.IsPrivate() {
		return subnet{}, false
	}
	// Windows can supply an unspecified prefix. Never treat a missing
	// mask or a /0 as permission to dial every private IPv4 network.
	ones, bits := n.Mask.Size()
	if bits != 32 || ones == 0 {
		return subnet{}, false
	}
	return subnet{n.IP.To4(), n.Mask}, true
}

func subnets() []subnet {
	var list []subnet
	devs, _ := net.Interfaces()
	for _, dev := range devs {
		if dev.Flags&net.FlagUp == 0 || dev.Flags&net.FlagBroadcast == 0 || dev.Flags&(net.FlagLoopback|net.FlagPointToPoint) != 0 {
			continue
		}
		addrs, _ := dev.Addrs()
		for _, a := range addrs {
			if s, ok := privateSubnet(a); ok {
				list = append(list, s)
			}
		}
	}
	return list
}
func Addresses() string {
	var items []string
	for _, s := range subnets() {
		items = append(items, s.ip.String())
	}
	return strings.Join(items, "  ")
}
func (s *Service) session(raw net.Conn) {
	defer raw.Close()
	addr, _, _ := net.SplitHostPort(raw.RemoteAddr().String())
	if !Local(addr) {
		return
	}
	c, pin, code, e := authenticate(raw, s.Store, s.Mac)
	if e != nil {
		s.Report(e.Error())
		return
	}
	p := NewPeer(c, pin, code, addr)
	defer p.Close()
	p.StartWriter()
	s.Serve(p)
}

// Close releases discovery or the TCP listener before a local restart.
func (s *Service) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closed = true
	if s.listener != nil {
		s.listener.Close()
		s.listener = nil
	}
}
func (s *Service) register(c io.Closer) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		c.Close()
		return false
	}
	s.listener = c
	return true
}
func (s *Service) Run() error {
	if s.Mac {
		ln, e := net.Listen("tcp4", ":"+port)
		if e != nil {
			return e
		}
		if !s.register(ln) {
			return nil
		}
		defer ln.Close()
		for {
			done := make(chan struct{})
			go announce(done)
			c, e := ln.Accept()
			close(done)
			if e != nil {
				return e
			}
			s.session(c)
		}
	}
	go s.discover()
	for ip := range s.Dial {
		if !Local(ip) {
			continue
		}
		c, e := net.DialTimeout("tcp4", net.JoinHostPort(ip, port), 2*time.Second)
		if e == nil {
			s.session(c)
		} else {
			s.Report("Mac unreachable. Check the local network and firewall.")
		}
		time.Sleep(650 * time.Millisecond)
	}
	return nil
}
func announce(done chan struct{}) {
	for {
		for _, s := range subnets() {
			dst := make(net.IP, 4)
			for i := range dst {
				dst[i] = s.ip[i] | ^s.mask[i]
			}
			c, e := net.DialUDP("udp4", &net.UDPAddr{IP: s.ip}, &net.UDPAddr{IP: dst, Port: 49172})
			if e == nil {
				c.Write([]byte(beacon))
				c.Close()
			}
		}
		select {
		case <-done:
			return
		case <-time.After(1500 * time.Millisecond):
		}
	}
}
func (s *Service) discover() {
	c, e := net.ListenUDP("udp4", &net.UDPAddr{Port: 49172})
	if e != nil {
		s.Report("Enter the Mac address for a direct connection.")
		return
	}
	if !s.register(c) {
		return
	}
	defer c.Close()
	var buf [32]byte
	for {
		n, from, e := c.ReadFromUDP(buf[:])
		if e != nil {
			return
		}
		if string(buf[:n]) == beacon {
			select {
			case s.Dial <- from.IP.String():
			default:
			}
		}
	}
}

// DownloadLAN selects the same private broadcast interface shown first in the panel.
func DownloadLAN() *net.IPNet {
	for _, n := range subnets() {
		return &net.IPNet{IP: n.ip, Mask: n.mask}
	}
	return nil
}
