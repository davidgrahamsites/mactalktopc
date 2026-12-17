package app

import (
	"bytes"
	"edges/desk"
	"edges/exchange"
	"edges/link"
	"edges/state"
	"net"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
	"time"
)

func fixture(t *testing.T, mac bool) *Session {
	dir := t.TempDir()
	d, e := state.Open(dir)
	if e != nil {
		t.Fatal(e)
	}
	s := New(d, mac, filepath.Join(dir, "inbox"), filepath.Join(dir, "receipts"))
	s.Desk.Here = []desk.Display{{ID: "A", W: 1440, H: 900, Primary: true, Scale: 100}}
	s.view.Ready = true
	s.Desk.Forward = func(bool) {}
	s.Desk.Apply = func(desk.Event) bool { return true }
	s.Desk.Verify = func(e desk.Event, done func(bool)) bool { done(s.Desk.Apply(e)); return true }
	return s
}
func until(t *testing.T, s *Session, ok func() bool) {
	t.Helper()
	timeout := time.After(3 * time.Second)
	for {
		s.mu.Lock()
		done := ok()
		s.mu.Unlock()
		if done {
			return
		}
		select {
		case <-timeout:
			t.Fatal("timed out waiting for peer")
		case <-time.After(time.Millisecond):
		}
	}
}
func pair(t *testing.T, a, b *Session) func() {
	l, r := net.Pipe()
	p, q := link.NewPeer(l, "win", "test", "B"), link.NewPeer(r, "mac", "test", "A")
	p.StartWriter()
	q.StartWriter()
	closed := make(chan bool, 2)
	go func() { a.serve(p); closed <- true }()
	go func() { b.serve(q); closed <- true }()
	until(t, a, func() bool { return a.peer != nil })
	until(t, b, func() bool { return b.peer != nil })
	return func() { p.Close(); q.Close(); <-closed; <-closed }
}
func must(t *testing.T, s *Session, op, value string) {
	t.Helper()
	if e := s.action(Action{op, value}); e != nil {
		t.Fatal(op, e)
	}
}
func TestPairRouteAndTransfer(t *testing.T) {
	a, b := fixture(t, true), fixture(t, false)
	// Exercise the alternate layout as well as the default Windows-left desk.
	a.Desk.Left, b.Desk.Left = true, true
	events := make(chan desk.Event, 256)
	b.Desk.Apply = func(e desk.Event) bool { events <- e; return true }
	a.Desk.Apply = func(e desk.Event) bool { return true }
	closePair := pair(t, a, b)
	if a.action(Action{"arm", edgeMode}) == nil || a.action(Action{"pair", "wrong"}) == nil {
		t.Fatal("premature approval")
	}
	must(t, a, "pair", "test")
	if a.snapshot().Online {
		t.Fatal("one-sided pairing")
	}
	must(t, b, "pair", "test")
	for _, s := range []*Session{a, b} {
		until(t, s, func() bool { return s.view.Online && len(s.Desk.There) == 1 })
		must(t, s, "arm", edgeMode)
	}
	for _, s := range []*Session{a, b} {
		until(t, s, s.Desk.Active)
	}
	body := bytes.Repeat([]byte("P"), 1<<20)
	a.mu.Lock()
	err := a.offer(exchange.New("file", "test.bundle", body))
	a.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	until(t, b, func() bool { return b.incoming != nil })
	id := b.snapshot().Offer.ID
	must(t, b, "accept", id)
	until(t, b, func() bool { return b.incoming != nil && len(b.incoming.Data) > 0 })
	a.Physical(desk.Event{Kind: "move", X: 1439, Y: 350, DX: 2})
	if !a.Physical(desk.Event{Kind: "move", X: 1439, Y: 350, DX: 6}) {
		t.Fatal("no switch")
	}
	until(t, a, func() bool { return a.Desk.Mode == "sending" })
	for i := 0; i < 60; i++ {
		if !a.Physical(desk.Event{Kind: "move", DX: 1}) {
			t.Fatal("lost movement")
		}
	}
	for i := 0; i <= 60; i++ {
		select {
		case e := <-events:
			if e.X != 2+i {
				t.Fatal("out of order", i, e.X)
			}
		case <-time.After(time.Second):
			t.Fatal("lost event")
		}
	}
	until(t, a, func() bool { return a.outgoing == nil })
	got, e := os.ReadFile(filepath.Join(b.inbox, "test.bundle"))
	if e != nil || !bytes.Equal(got, body) {
		t.Fatal("transfer", e)
	}
	must(t, b, "text", "Windows check")
	until(t, a, func() bool { return a.incoming != nil })
	must(t, a, "accept", a.snapshot().Offer.ID)
	until(t, a, func() bool { return a.view.Text == "Windows check" })
	must(t, a, "stop", "")
	until(t, b, func() bool { return b.Desk.Grant == 0 })
	closePair()
	closePair = pair(t, a, b)
	defer closePair()
	for _, s := range []*Session{a, b} {
		until(t, s, func() bool { return s.view.Online })
		if s.snapshot().Armed {
			t.Fatal("rearmed after reconnect")
		}
	}
	must(t, a, "forget", "")
	if a.Store.Get().Pin != "" {
		t.Fatal("pin kept")
	}
}
func TestPanelBoundary(t *testing.T) {
	s := fixture(t, true)
	h := s.routes(fstest.MapFS{}, "sample")
	for _, v := range []struct {
		token, origin, host string
		want                int
	}{{"", "", panelAddr, 403}, {"sample", "https://example.org", panelAddr, 403}, {"sample", "", "example.org", 403}, {"sample", "", panelAddr, 200}} {
		req := httptest.NewRequest("GET", "http://"+v.host+"/state", nil)
		req.Header.Set("X-Edge", v.token)
		req.Header.Set("Origin", v.origin)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != v.want {
			t.Fatal(w.Code)
		}
	}
}
