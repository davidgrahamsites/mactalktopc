package app

import (
	"edges/messages"
	"strings"
	"testing"
	"time"
)

type fakeBoard struct {
	version        int64
	text           string
	tagged, locked bool
	writes         int
}

func (f *fakeBoard) copy(v string) { f.text = v; f.version++; f.tagged = false }
func (f *fakeBoard) adapter() *clipboard {
	return &clipboard{
		unlocked: func() bool { return !f.locked },
		version:  func() int64 { return f.version },
		read:     func(n int64) (string, bool) { return f.text, n == f.version && !f.tagged },
		write: func(v string, n int64) bool {
			if f.version != n {
				return false
			}
			f.copy(v)
			f.tagged = true
			f.writes++
			return true
		}}
}
func takeEdit(t *testing.T, s *Session) edit {
	t.Helper()
	select {
	case e := <-s.copies:
		return e
	case <-time.After(time.Second):
		t.Fatal("no clipboard update")
		return edit{}
	}
}
func bothGrant(t *testing.T, mac, pc *Session) {
	t.Helper()
	must(t, mac, "clipboard", "on")
	must(t, pc, "clipboard", "on")
	for _, s := range []*Session{mac, pc} {
		until(t, s, func() bool { return s.clipTicket().peer != nil })
	}
}
func TestClipboardConsentAndReconnect(t *testing.T) {
	mac, pc := mailFixture(t, true), mailFixture(t, false)
	_, end := connectChat(t, mac, pc)
	a, b := &fakeBoard{text: "old Mac"}, &fakeBoard{text: "old PC"}
	m, w := a.adapter(), b.adapter()
	must(t, mac, "clipboard", "on")
	mac.sample(m)
	if m.ticket.peer != nil {
		t.Fatal("one-sided consent")
	}
	bothGrant(t, mac, pc)
	mac.sample(m)
	pc.sample(w)
	if len(pc.copies) != 0 || len(mac.copies) != 0 {
		t.Fatal("initial content sent")
	}
	for _, v := range []string{"Windows → Mac\n✓", "https://example.com/path?q=a#b", "https://example.com/path?q=a#b"} {
		b.copy(v)
		pc.sample(w)
		e := takeEdit(t, mac)
		mac.applyCopy(m, e)
		mac.sample(m)
		if a.text != v || len(pc.copies) != 0 {
			t.Fatal("PC copy or origin suppression")
		}
		a.copy("from Mac")
		mac.sample(m)
		pc.applyCopy(w, takeEdit(t, pc))
		pc.sample(w)
		if b.text != "from Mac" || len(mac.copies) != 0 {
			t.Fatal("Mac copy or origin suppression")
		}
	}
	if a.writes != 3 || b.writes != 3 || len(pc.mail.hub.Snapshot("").Posts) != 0 || len(mac.mail.hub.Snapshot("").Posts) != 0 {
		t.Fatal("unexpected echo or history")
	}
	a.copy("late")
	mac.sample(m)
	first := takeEdit(t, pc)
	b.copy("newer Windows")
	pc.applyCopy(w, first)
	if b.text != "newer Windows" {
		t.Fatal("overwrote newer copy")
	}
	mac.applyCopy(m, takeEdit(t, mac))
	if a.text != "newer Windows" {
		t.Fatal("newest copy lost")
	}
	b.locked = true
	pc.sample(w)
	pc.mu.Lock()
	pc.clipLock(true)
	pc.mu.Unlock()
	until(t, mac, func() bool { return !mac.view.OtherClipboard })
	mac.sample(m)
	a.copy("locked")
	mac.sample(m)
	b.locked = false
	pc.mu.Lock()
	pc.clipLock(false)
	pc.mu.Unlock()
	until(t, mac, func() bool { return mac.view.OtherClipboard })
	mac.sample(m)
	pc.sample(w)
	a.copy(strings.Repeat("x", 8193))
	mac.sample(m)
	a.copy("new after unlock")
	mac.sample(m)
	latest := takeEdit(t, pc)
	if latest.text != "new after unlock" {
		t.Fatal("stale after unlock")
	}
	w.unlocked = func() bool { must(t, pc, "clipboard", "off"); return true }
	pc.applyCopy(w, latest)
	if b.text != "newer Windows" {
		t.Fatal("revocation failed")
	}
	if pc.Store.Get().ShareText || !mac.Store.Get().ShareText {
		t.Fatal("preference persistence")
	}
	end()
	_, end = connectChat(t, mac, pc)
	defer end()
	bothGrant(t, mac, pc)
	pc.applyCopy(b.adapter(), first)
	if b.text != "newer Windows" || len(pc.copies) != 0 {
		t.Fatal("replayed after reconnect")
	}
	if !New(mac.Store, true, mac.inbox, mac.receipts).snapshot().Clipboard {
		t.Fatal("setting lost on restart")
	}
	must(t, mac, "forget", "")
	if mac.snapshot().Clipboard || mac.Store.Get().ShareText {
		t.Fatal("Forget retained consent")
	}
}

func TestCrossedCopies(t *testing.T) {
	mac, pc := mailFixture(t, true), mailFixture(t, false)
	_, stop := connectChat(t, mac, pc)
	defer stop()
	bothGrant(t, mac, pc)
	// Two local copies sampled at the same logical time converge at both ends.
	for _, s := range []*Session{mac, pc} {
		s.mu.Lock()
		s.clipOrder = 4
		s.localCopy = true
		f := message{T: "clipboard", ClipOrder: 4, ClipText: "peer", ClipTarget: s.clipLocal, ClipGrant: s.clipRemote}
		s.acceptClip(f)
		s.acceptClip(f)
		s.mu.Unlock()
	}
	if len(mac.copies) != 0 || len(pc.copies) != 1 {
		t.Fatal("inconsistent tie break")
	}
}
func TestMessagesWithLegacyPeer(t *testing.T) {
	a, b := mailFixture(t, true), fixture(t, false)
	stop := pair(t, a, b)
	defer stop()
	must(t, a, "pair", "test")
	must(t, b, "pair", "test")
	waitChat(t, a, func(v messages.Snapshot) bool { return strings.Contains(v.Notice, "Update") && !v.Ready })
	must(t, b, "text", "legacy")
	until(t, a, func() bool { return a.incoming != nil })
}

func TestClipboardRejectsOldGrantsAndQueuesLatest(t *testing.T) {
	a, b := mailFixture(t, true), mailFixture(t, false)
	_, end := connectChat(t, a, b)
	defer end()
	bothGrant(t, a, b)
	a.mu.Lock()
	defer a.mu.Unlock()
	frame := message{T: "clipboard", ClipOrder: 1, ClipGrant: a.clipRemote, ClipTarget: a.clipLocal, ClipText: "first"}
	a.acceptClip(frame)
	frame.ClipText = "second"
	frame.ClipOrder++
	a.acceptClip(frame)
	if len(a.copies) != 1 || (<-a.copies).text != "second" {
		t.Fatal("stale queued copy")
	}
	frame.ClipOrder++
	frame.ClipTarget++
	a.acceptClip(frame)
	frame.ClipTarget--
	frame.ClipGrant++
	a.acceptClip(frame)
	frame.ClipGrant--
	frame.ClipText = strings.Repeat("x", 8193)
	a.acceptClip(frame)
	frame.ClipText = "contains\x00nul"
	a.acceptClip(frame)
	if len(a.copies) > 0 {
		t.Fatal("invalid copy accepted")
	}
	// A one-way client has no ClipBoth flag. It cannot consent for two-way mode.
	if !a.receive(message{T: "state", Messages: a.Store.Get().ChatRemote, Echo: a.Store.Get().ChatLocal, ClipGrant: 1}) {
		t.Fatal("legacy state rejected")
	}
	if a.clipTicket().peer != nil || a.view.CanClipboard {
		t.Fatal("legacy one-way grant accepted")
	}
}
