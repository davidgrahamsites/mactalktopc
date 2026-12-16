package link

import (
	"edges/state"
	"net"
	"strings"
	"testing"
	"time"
)

func identity(t *testing.T) *state.Store {
	t.Helper()
	s, e := state.Open(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	return s
}
func TestTLSIdentity(t *testing.T) {
	a, b := identity(t), identity(t)
	type proof struct {
		p, c string
		e    error
	}
	handshake := func(a, b *state.Store) (proof, proof) {
		l, r := net.Pipe()
		defer l.Close()
		defer r.Close()
		channel := make(chan proof, 1)
		go func() {
			_, p, c, e := authenticate(l, a, true)
			channel <- proof{p, c, e}
			if e != nil {
				l.Close()
			}
		}()
		_, p, c, e := authenticate(r, b, false)
		if e != nil {
			r.Close()
		}
		return <-channel, proof{p, c, e}
	}
	x, y := handshake(a, b)
	if x.e != nil || y.e != nil || x.c != y.c || x.p == y.p || len(x.c) < 24 {
		t.Fatalf("handshake %v %v", x.e, y.e)
	}
	a.Change(func(s *state.Settings) { s.Pin = x.p })
	b.Change(func(s *state.Settings) { s.Pin = y.p })
	z, w := handshake(a, b)
	if z.e != nil || w.e != nil || z.p != x.p || z.c == x.c || z.c != w.c {
		t.Fatal("reconnect failed")
	}
	_, bad := handshake(identity(t), b)
	if bad.e == nil {
		t.Fatal("new key trusted")
	}
}
func TestFraming(t *testing.T) {
	a, b := net.Pipe()
	defer a.Close()
	defer b.Close()
	x, y := NewPeer(a, "", "", ""), NewPeer(b, "", "", "")
	go x.writer()
	if x.Send(strings.Repeat("x", 65536), false) {
		t.Fatal("oversize")
	}
	for i := 0; i < 100; i++ {
		x.Send(i, false)
		var n int
		if err := y.Read(&n); err != nil || n != i {
			t.Fatal(i, n, err)
		}
	}
	x.Close()
	select {
	case <-x.Done:
	case <-time.After(time.Second):
		t.Fatal("no close")
	}
}
func TestPrivateOnly(t *testing.T) {
	for _, v := range []string{"127.0.0.1", "8.8.8.8", "host", "::1", "0.0.0.0"} {
		if Local(v) {
			t.Fatal(v)
		}
	}
}

func TestEmptyFrame(t *testing.T) {
	a, b := net.Pipe()
	defer a.Close()
	defer b.Close()
	go a.Write([]byte{0, 0})
	var n int
	if NewPeer(b, "", "", "").Read(&n) == nil {
		t.Fatal("empty frame accepted")
	}
}
