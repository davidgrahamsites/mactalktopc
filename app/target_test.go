package app

import (
	"edges/desk"
	"fmt"
	"testing"
	"time"
)

func TestClickChangedDuringLandingAndReplay(t *testing.T) {
	for _, reverse := range []bool{false, true} {
		viewer, host, _, _ := pointerPair(t)
		if reverse {
			viewer, host = host, viewer
		}
		started, resume := make(chan struct{}), make(chan struct{})
		effects := make(chan desk.Event, 8)
		host.mu.Lock()
		host.bindPointer(func(e desk.Event) error { effects <- e; return nil }, func(desk.Event) error { close(started); <-resume; return nil }, func(bool) {}, func() bool { return true })
		host.mu.Unlock()
		for _, s := range []*Session{viewer, host} {
			must(t, s, "mode", screensMode)
			if s.action(Action{"arm", edgeMode}) == nil || s.action(Action{"arm", ""}) == nil {
				t.Fatal("stale panel allowed control")
			}
			must(t, s, "arm", screensMode)
		}
		until(t, host, host.screensReady)
		until(t, viewer, viewer.screensReady)
		id := fakeFrame(t, viewer, host)
		if viewClick(t, viewer, fmt.Sprintf("{\"X\":2,\"Y\":3,\"Frame\":%q}", id)) != 200 {
			t.Fatal("click rejected too soon")
		}
		select {
		case <-started:
		case <-time.After(2 * time.Second):
			t.Fatal("no landing")
		}
		host.mu.Lock()
		dup := message{T: "target", Share: host.sharing, TargetGrant: host.grant(), SourceGrant: host.pointer.peerGrant, Target: &clickRequest{id, 2, 3}}
		host.receive(dup)
		host.stamp(host.sharing, host.grant(), host.pointer.peerGrant, [32]byte{5})
		host.mu.Unlock()
		close(resume)
		until(t, viewer, func() bool { return viewer.view.Notice == clickRefused && viewer.grant() == 0 })
		for _, s := range []*Session{viewer, host} {
			must(t, s, "arm", screensMode)
		}
		until(t, host, host.screensReady)
		until(t, viewer, viewer.screensReady)
		host.mu.Lock()
		host.receive(dup)
		host.mu.Unlock()
		viewer.mu.Lock()
		dup.T = "target-result"
		dup.ID = "ok"
		viewer.receive(dup)
		viewer.mu.Unlock()
		if !viewer.snapshot().Armed || !host.snapshot().Armed || len(effects) > 0 {
			t.Fatal("duplicate changed new attempt")
		}
	}
}

func TestRecoveryChecksSpecificReleaseAndNewFault(t *testing.T) {
	s := fixture(t, true)
	s.view.Recovery = true
	s.pointer.failed = []desk.Event{{Kind: "key", Key: 4}}
	s.pointer.neutral = func() bool { return true }
	s.pointer.released = func(e desk.Event) bool { return e.Key != 4 }
	s.checkRecovery(true)
	if !s.view.Recovery {
		t.Fatal("still down")
	}
	s.pointer.released = func(desk.Event) bool {
		s.mu.Lock()
		s.pointer.failed = append(s.pointer.failed, desk.Event{Kind: "button", Button: 2})
		s.mu.Unlock()
		return true
	}
	s.checkRecovery(true)
	if !s.view.Recovery {
		t.Fatal("new fault cleared")
	}
	s.pointer.released = func(desk.Event) bool { return true }
	s.checkRecovery(false)
	if !s.view.Recovery {
		t.Fatal("locked")
	}
	s.checkRecovery(true)
	if s.view.Recovery || s.grant() != 0 || len(s.pointer.failed) != 0 {
		t.Fatal("incorrect recovery")
	}
}

func TestPendingClickReplyLost(t *testing.T) {
	s := fixture(t, true)
	s.pointer.screens.sent = time.Now().Add(-3 * time.Second)
	if !s.pointer.screens.expired() {
		t.Fatal("no timeout")
	}
	s.stop("Lost connection.")
	if s.grant() != 0 || s.clickPending() || s.view.Notice != clickUnconfirmed+" Lost connection." {
		t.Fatal(s.view.Notice)
	}
}
