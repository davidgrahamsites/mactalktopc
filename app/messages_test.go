package app

import (
	"edges/messages"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func mailFixture(t *testing.T, mac bool) *Session {
	s := fixture(t, mac)
	s.enableMessages()
	t.Cleanup(func() { close(s.mail.work); <-s.mail.done })
	return s
}
func waitChat(t *testing.T, s *Session, test func(messages.Snapshot) bool) messages.Snapshot {
	t.Helper()
	limit := time.Now().Add(5 * time.Second)
	for {
		v := s.mail.hub.Snapshot("")
		if test(v) {
			return v
		}
		if time.Now().After(limit) {
			t.Fatalf("timeout on %t, connected %t ready %t posts %d: %s", v.Mac, v.Online, v.Ready, len(v.Posts), v.Notice)
		}
		time.Sleep(8 * time.Millisecond)
	}
}
func connectChat(t *testing.T, a, b *Session) (string, func()) {
	t.Helper()
	stop := pair(t, a, b)
	if a.Store.Get().Pin == "" {
		must(t, a, "pair", "test")
	}
	if b.Store.Get().Pin == "" {
		must(t, b, "pair", "test")
	}
	ready := func(v messages.Snapshot) bool { return v.Ready && v.Online }
	x := waitChat(t, a, ready)
	y := waitChat(t, b, ready)
	if x.Generation == "" || x.Generation != y.Generation {
		t.Fatal("generation mismatch")
	}
	return x.Generation, stop
}
func sendChat(t *testing.T, a *Session, c messages.Command) {
	t.Helper()
	if e := a.mail.hub.Action(c); e != nil {
		t.Fatal(e)
	}
}
func TestMessages(t *testing.T) {
	a, b := mailFixture(t, true), mailFixture(t, false)
	g, closePair := connectChat(t, a, b)
	c := messages.Command{ID: strings.Repeat("1", 32), Generation: g, Action: "send", Thread: strings.Repeat("a", 32), Title: "Build", Text: "https://example.com/guide"}
	sendChat(t, a, c)
	sendChat(t, a, c)
	got := waitChat(t, b, func(v messages.Snapshot) bool { return v.Unread == 1 })
	if got.Posts[0].Text != c.Text || b.snapshot().Armed {
		t.Fatal("incorrect text or control")
	}
	sendChat(t, b, messages.Command{Action: "read", Generation: g, Thread: c.Thread, ID: c.ID})
	waitChat(t, a, func(v messages.Snapshot) bool { return len(v.Posts) == 1 && v.Posts[0].Delivered })
	closePair()
	for _, s := range []*Session{a, b} {
		waitChat(t, s, func(v messages.Snapshot) bool { return !v.Online })
	}
	reply := c
	reply.Reply = c.ID
	reply.Text = "Opening"
	reply.ID = strings.Repeat("2", 32)
	sendChat(t, b, reply)
	other := c
	other.ID = strings.Repeat("3", 32)
	other.Thread = strings.Repeat("b", 32)
	other.Text = "Parallel"
	sendChat(t, a, other)
	bad := other
	bad.ID = strings.Repeat("4", 32)
	bad.Reply = c.ID
	if a.mail.hub.Action(bad) == nil {
		t.Fatal("cross-thread reply")
	}
	b.mail.hub.Close(false)
	if err := b.mail.hub.Open(g); err != nil {
		t.Fatal(err)
	}
	_, stop := connectChat(t, a, b)
	defer stop()
	seen := func(v messages.Snapshot) bool {
		return len(v.Posts) == 3 && v.Posts[1].Delivered && v.Posts[2].Delivered
	}
	va, vb := waitChat(t, a, seen), waitChat(t, b, seen)
	for i, r := range va.Posts {
		if vb.Posts[i].ID != r.ID {
			t.Fatal("different order")
		}
	}
	if vb.Unread != 1 || va.Unread != 1 {
		t.Fatal("read marker mismatch")
	}
	must(t, a, "forget", "")
	waitChat(t, a, func(v messages.Snapshot) bool { return !v.Ready && len(v.Posts) == 0 })
	if a.mail.hub.Action(c) == nil {
		t.Fatal("stale send")
	}
}
func TestChatHTTP(t *testing.T) {
	s := mailFixture(t, true)
	handler := s.routes(os.DirFS("../panel"), "local")
	for _, route := range []string{"/messages", "/attachment"} {
		req := httptest.NewRequest("GET", "http://"+panelAddr+route, nil)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		if w.Code != 403 {
			t.Fatal("token required")
		}
	}
}

// The fixture uses only local temporary accounts, test assets and loopback.
func TestMessagesWindowFixture(t *testing.T) {
	if os.Getenv("GLIDEPAIR_WINDOW_FIXTURE") != "1" {
		t.Skip("manual browser fixture")
	}
	a, b := mailFixture(t, true), mailFixture(t, false)
	_, stop := connectChat(t, a, b)
	defer stop()
	done := make(chan struct{}, 1)
	for _, s := range []*Session{a, b} {
		handler := s.routes(os.DirFS("../panel"), "sample")
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if origin := r.Header.Get("Origin"); origin != "" && origin != "http://"+r.Host {
				http.Error(w, "origin", 403)
				return
			}
			r.Host = panelAddr
			r.Header.Set("Origin", "http://"+panelAddr)
			if r.URL.Path == "/finish" {
				select {
				case done <- struct{}{}:
				default:
				}
				return
			}
			if r.URL.Path == "/action" || r.URL.Path == "/wake" {
				http.Error(w, "fixture", 403)
				return
			}
			handler.ServeHTTP(w, r)
		}))
		defer server.Close()
		fmt.Println(server.URL + "/messages.html#sample")
	}
	ticker := time.NewTicker(350 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-done:
			return
		case <-ticker.C:
			for _, s := range []*Session{a, b} {
				s.mu.Lock()
				s.send(message{T: "ping", Ping: 1})
				s.mu.Unlock()
			}
		}
	}
}

func TestForgetWhileOtherComputerOffline(t *testing.T) {
	a, b := mailFixture(t, true), mailFixture(t, false)
	gen, stop := connectChat(t, a, b)
	stop()
	for _, s := range []*Session{a, b} {
		waitChat(t, s, func(v messages.Snapshot) bool { return !v.Online })
	}
	sendChat(t, b, messages.Command{Action: "send", Generation: gen, ID: strings.Repeat("e", 32), Thread: strings.Repeat("d", 32), Title: "Old pair", Text: "Stay local"})
	must(t, a, "forget", "")
	waitChat(t, a, func(v messages.Snapshot) bool { return !v.Ready })
	stop = pair(t, a, b)
	must(t, a, "pair", "test")
	until(t, b, func() bool { return b.Store.Get().Pin == "" })
	until(t, a, func() bool { return a.Store.Get().Pin == "" })
	stop()
	next, stop := connectChat(t, a, b)
	defer stop()
	if next == gen {
		t.Fatal("retired pair reopened")
	}
	for _, s := range []*Session{a, b} {
		if len(s.mail.hub.Snapshot("").Posts) != 0 {
			t.Fatal("replayed across Forget")
		}
	}
}
