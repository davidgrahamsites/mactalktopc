package app

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"edges/messages"
	"edges/parcels"
)

// Use the production session frame codec and priority queues over net.Pipe.
// Inject just the heartbeat part of Tick to keep the fixture independent of
// native input, screen permissions, and monitor state.
func parcelPair(t *testing.T) (*Session, *Session, string) {
	t.Helper()
	mac, win := fixture(t, true), fixture(t, false)
	for _, s := range []*Session{mac, win} {
		s.enableMessages()
		t.Cleanup(func() { close(s.mail.work); <-s.mail.done })
	}
	t.Cleanup(pair(t, mac, win))
	stop, done := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		tick := time.NewTicker(250 * time.Millisecond)
		defer tick.Stop()
		for {
			select {
			case <-stop:
				return
			case <-tick.C:
				for _, s := range []*Session{mac, win} {
					s.mu.Lock()
					s.send(message{T: "ping", Ping: time.Since(s.timeStart).Microseconds()})
					s.mu.Unlock()
				}
			}
		}
	}()
	t.Cleanup(func() { close(stop); <-done })
	must(t, mac, "pair", "test")
	must(t, win, "pair", "test")
	for _, s := range []*Session{mac, win} {
		until(t, s, func() bool { return s.mail.hub.Snapshot("").Online })
	}
	gen := mac.mail.hub.Snapshot("").Generation
	if gen == "" || gen != win.mail.hub.Snapshot("").Generation {
		t.Fatal("pair generation mismatch")
	}
	return mac, win, gen
}

func parcelRow(t *testing.T, s *Session, id string, ok func(messages.Row) bool) messages.Row {
	t.Helper()
	limit := time.Now().Add(4 * time.Minute)
	var last messages.Row
	for {
		v := s.mail.hub.Snapshot("")
		if !v.Online {
			t.Fatalf("connection lost at %d bytes", last.Status.Done)
		}
		for _, r := range v.Posts {
			if r.ID != id {
				continue
			}
			last = r
			if r.Status.State == "error" {
				t.Fatal(r.Status.Error)
			}
			if ok(r) {
				return r
			}
		}
		if time.Now().After(limit) {
			t.Fatalf("timeout for %s at %+v", id, last.Status)
		}
		time.Sleep(3 * time.Millisecond)
	}
}

func parcelAction(t *testing.T, s *Session, c messages.Command) {
	t.Helper()
	if err := s.mail.hub.Action(c); err != nil {
		t.Fatal(c.Action, err)
	}
}

type parcelFixture struct {
	from, to       *Session
	id, name, hash string
}

func (p *parcelFixture) offer(t *testing.T, gen string, n int64) {
	t.Helper()
	h := sha256.New()
	buf := make([]byte, parcels.Block)
	buf[0] = p.id[0]
	for off := int64(0); off < n; off += parcels.Block {
		binary.LittleEndian.PutUint64(buf[1:], uint64(off))
		part := buf[:min(n-off, parcels.Block)]
		h.Write(part)
		if err := p.from.mail.hub.Stage(gen, p.id, p.name, off, n, part); err != nil {
			t.Fatal(err)
		}
	}
	p.hash = hex.EncodeToString(h.Sum(nil))
	parcelAction(t, p.from, messages.Command{Action: "send", Generation: gen, ID: p.id, Title: "Files", Thread: strings.Repeat("c", 32), Attach: true})
	r := parcelRow(t, p.to, p.id, func(messages.Row) bool { return true })
	if r.Status.State != "offered" || r.Status.Done != 0 || r.File == nil || r.File.Name != p.name || r.File.Hash != p.hash || r.File.Size != n {
		t.Fatal("wrong offer", r)
	}
	parcelRow(t, p.from, p.id, func(r messages.Row) bool { return r.Delivered })
}

func (p *parcelFixture) verify(t *testing.T, n int64) {
	t.Helper()
	for _, s := range []*Session{p.to, p.from} {
		r := parcelRow(t, s, p.id, func(r messages.Row) bool { return r.Status.State == "saved" })
		if r.Status.Done != n {
			t.Fatal("bad saved size", r.Status)
		}
	}
	f, err := os.Open(filepath.Join(p.to.inbox, p.name))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	h := sha256.New()
	count, err := io.Copy(h, f)
	if err != nil || count != n || hex.EncodeToString(h.Sum(nil)) != p.hash {
		t.Fatal("saved file failed verification", p.name, count, err)
	}
	t.Logf("verified %s, %d bytes, SHA-256 %s", p.name, n, p.hash)
}

func TestParcelSession(t *testing.T) {
	n := int64(2*parcels.Block + 1)
	if os.Getenv("GLIDEPAIR_LARGE_TEST") == "1" {
		n = 1<<30 + 1
	}
	mac, win, gen := parcelPair(t)
	parent, thread, reply := strings.Repeat("d", 32), strings.Repeat("e", 32), strings.Repeat("f", 32)
	parcelAction(t, mac, messages.Command{Action: "send", Generation: gen, ID: parent, Title: "Build check", Thread: thread, Text: "Check this recording."})
	parcelRow(t, win, parent, func(messages.Row) bool { return true })
	a := parcelFixture{from: mac, to: win, id: strings.Repeat("a", 32), name: "Recording.mov"}
	b := parcelFixture{from: win, to: mac, id: strings.Repeat("b", 32), name: "Project.zip"}
	a.offer(t, gen, n)
	b.offer(t, gen, n)
	for _, p := range []*parcelFixture{&a, &b} {
		if _, err := os.Stat(p.to.inbox); !os.IsNotExist(err) {
			t.Fatal("inbox touched before Save", err)
		}
		r := parcelRow(t, p.from, p.id, func(messages.Row) bool { return true })
		if r.Status.State != "waiting" || r.Status.Done != 0 {
			t.Fatal("sender started before Save", r.Status)
		}
	}
	for _, p := range []*parcelFixture{&a, &b} {
		parcelAction(t, p.to, messages.Command{Action: "save", Generation: gen, ID: p.id})
	}
	parcelRow(t, win, a.id, func(r messages.Row) bool { return r.Status.Done > 0 })
	sentAt := time.Now()
	parcelAction(t, win, messages.Command{Action: "send", Generation: gen, ID: reply, Thread: thread, Title: "Build check", Text: "Check 00:42.", Reply: parent})
	r := parcelRow(t, mac, reply, func(messages.Row) bool { return true })
	if r.Reply != parent || r.Thread != thread || r.Text != "Check 00:42." {
		t.Fatal("wrong reply", r)
	}
	t.Logf("quoted post visible in receiver snapshot after %s", time.Since(sentAt))
	if n > 1<<30 {
		stopAt := time.Now()
		must(t, mac, "stop", "")
		until(t, win, func() bool { return win.view.Notice == "Stopped by the other computer." })
		t.Logf("Stop reflected on remote session after %s", time.Since(stopAt))
	}
	progress := parcelRow(t, win, a.id, func(messages.Row) bool { return true }).Status.Done
	if progress >= n {
		t.Fatal("reply waited for transfer")
	}
	t.Logf("quoted reply in another thread after %d of %d bytes", progress, n)
	a.verify(t, n)
	b.verify(t, n)
}
