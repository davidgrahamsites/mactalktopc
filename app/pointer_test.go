package app

import (
	"bytes"
	"edges/desk"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

// All effects go to test channels. Neither operating system is driven.
func pointerPair(t *testing.T) (*Session, *Session, chan desk.Event, chan desk.Event) {
	t.Helper()
	mac, pc := fixture(t, true), fixture(t, false)
	m, w := make(chan desk.Event, 128), make(chan desk.Event, 128)
	for s, ch := range map[*Session]chan desk.Event{mac: m, pc: w} {
		apply := func(e desk.Event) error { ch <- e; return nil }
		s.bindPointer(apply, apply, func(bool) {}, func() bool { return true })
	}
	mac.Desk.Here = []desk.Display{{ID: "Mac", W: 1312, H: 848, Primary: true, Scale: 200}}
	pc.Desk.Here = []desk.Display{{ID: "PC", W: 2560, H: 1600, Primary: true, Scale: 150}}
	t.Cleanup(pair(t, mac, pc))
	must(t, mac, "pair", "test")
	must(t, pc, "pair", "test")
	for _, s := range []*Session{mac, pc} {
		until(t, s, func() bool { return s.view.Online && s.view.PointerCapable && len(s.Desk.There) > 0 })
		if s.snapshot().Armed || s.snapshot().Left {
			t.Fatal("unexpected grant or side")
		}
	}
	return mac, pc, m, w
}

func wantEvent(t *testing.T, ch chan desk.Event, expected desk.Event) {
	t.Helper()
	select {
	case got := <-ch:
		if got != expected {
			t.Fatalf("got %+v want %+v", got, expected)
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("missing %+v", expected)
	}
}

func TestExclusiveMacToWindowsAndBack(t *testing.T) {
	mac, pc, m, w := pointerPair(t)
	edge := desk.Event{Kind: "move", X: 0, Y: 424, DX: -1}
	must(t, mac, "arm", edgeMode)
	if mac.Physical(edge) {
		t.Fatal("crossed unilaterally")
	}
	must(t, pc, "arm", edgeMode)
	until(t, mac, mac.Desk.Active)
	until(t, pc, pc.Desk.Active)
	if mac.Physical(edge) || mac.snapshot().Mode != "local" {
		t.Fatal("touch transferred control")
	}
	edge.DX = -5
	if mac.Physical(edge) || mac.snapshot().Mode != "local" {
		t.Fatal("partial push transferred control")
	}
	edge.DX = -1
	if !mac.Physical(edge) {
		t.Fatal("complete push did not enter")
	}
	until(t, mac, func() bool { return mac.Desk.Mode == "sending" })
	wantEvent(t, w, desk.Event{Kind: "move", X: 2557, Y: 800})
	for _, e := range []desk.Event{{Kind: "wheel", DY: 1}, {Kind: "key", Key: 4, Down: true}, {Kind: "key", Key: 4}, {Kind: "button", Button: 1, Down: true}, {Kind: "button", Button: 1}} {
		if !mac.Physical(e) {
			t.Fatal("input leaked to source", e)
		}
		wantEvent(t, w, e)
	}
	if !mac.Physical(desk.Event{Kind: "move", DX: 1}) {
		t.Fatal("move leaked")
	}
	wantEvent(t, w, desk.Event{Kind: "move", X: 2558, Y: 800})
	if mac.snapshot().Mode != "sending" || len(m) != 0 {
		t.Fatal("early return")
	}
	if !mac.Physical(desk.Event{Kind: "move", DX: 1}) {
		t.Fatal("return leaked")
	}
	wantEvent(t, w, desk.Event{Kind: "move", X: 2559, Y: 800})
	if mac.snapshot().Mode != "sending" || !mac.snapshot().Origin || pc.snapshot().Origin || len(m) != 0 {
		t.Fatal("last pixel without push released Mac")
	}
	for _, dx := range []int{2, 3, 1} {
		if !mac.Physical(desk.Event{Kind: "move", DX: dx}) {
			t.Fatal("pressure leaked to Mac")
		}
		wantEvent(t, w, desk.Event{Kind: "move", X: 2559, Y: 800})
	}
	wantEvent(t, m, desk.Event{Kind: "move", X: 2, Y: 424})
	until(t, pc, func() bool { return pc.Desk.Mode == "local" })
	if mac.snapshot().Mode != "local" || !mac.snapshot().Armed {
		t.Fatal("not ready to cross again")
	}
	must(t, pc, "mode", "local")
	until(t, mac, func() bool { return mac.grant() == 0 && mac.view.PeerMode == "local" })
	if mac.Physical(edge) || pc.action(Action{"arm", edgeMode}) == nil {
		t.Fatal("local mode leaked")
	}
	if len(w)+len(m) != 0 {
		t.Fatal("late input")
	}
}

func viewClick(t *testing.T, s *Session, payload string) int {
	h := s.routes(fstest.MapFS{}, "test")
	req := httptest.NewRequest("POST", "http://"+panelAddr+"/point", strings.NewReader(payload))
	req.Header.Set("X-Edge", "test")
	rw := httptest.NewRecorder()
	h.ServeHTTP(rw, req)
	return rw.Code
}
func fakeFrame(t *testing.T, viewer, host *Session) string {
	t.Helper()
	host.mu.Lock()
	host.epoch++
	host.sharing = host.epoch
	host.publish()
	share := host.sharing
	id := host.stamp(share, host.pointer.screenGrant, host.pointer.peerGrant, [32]byte{3})
	host.send(message{T: "frame", Share: share, Frame: id, Data: []byte("sample"), Final: true})
	host.mu.Unlock()
	until(t, viewer, func() bool { return bytes.Equal(viewer.frame, []byte("sample")) })
	req := httptest.NewRequest("GET", "http://"+panelAddr+"/frame", nil)
	req.Header.Set("X-Edge", "test")
	rw := httptest.NewRecorder()
	viewer.routes(fstest.MapFS{}, "test").ServeHTTP(rw, req)
	if token := rw.Header().Get("X-Glidepair-Frame"); token != id {
		t.Fatal("unexpected frame token")
	}
	return id
}
func TestScreensClickOnlyOnce(t *testing.T) {
	for _, reverse := range []bool{false, true} {
		viewer, host, v, d := pointerPair(t)
		if reverse {
			viewer, host, v, d = host, viewer, d, v
		}
		must(t, viewer, "mode", "screens")
		must(t, viewer, "arm", screensMode)
		must(t, host, "mode", "screens")
		must(t, host, "arm", screensMode)
		until(t, host, host.screensReady)
		until(t, viewer, viewer.screensReady)
		if viewer.Physical(desk.Event{Kind: "move", X: 0, Y: 350, DX: -1}) {
			t.Fatal("screen clicks activated edges")
		}
		id := fakeFrame(t, viewer, host)
		if id == "" {
			t.Fatal("no target frame")
		}
		for _, bad := range []string{"{}", `{"X":0,"Y":0,"Button":0,"Down":false}`, `{"Frame":"old","X":0,"Y":0}`, fmt.Sprintf(`{"Frame":%q,"Y":0}`, id)} {
			if viewClick(t, viewer, bad) != 400 {
				t.Fatal("accepted hover or invalid target", bad)
			}
		}
		click := fmt.Sprintf(`{"Frame":%q,"X":10000,"Y":10000}`, id)
		if viewClick(t, viewer, click) != 200 || viewClick(t, viewer, click) != 400 {
			t.Fatal("one-shot target failed")
		}
		display := host.snapshot().Displays[0]
		wantEvent(t, d, desk.Event{Kind: "move", X: display.W - 1, Y: display.H - 1})
		wantEvent(t, d, desk.Event{Kind: "button", Button: 1, Down: true})
		wantEvent(t, d, desk.Event{Kind: "button", Button: 1})
		until(t, viewer, func() bool { return viewer.grant() == 0 })
		if !strings.HasPrefix(viewer.snapshot().Notice, "Click confirmed") || host.snapshot().Armed || len(v)+len(d) != 0 || !host.snapshot().Sharing {
			t.Fatal("unexpected input or share change")
		}
	}
}

func TestBlockHoverAndOlderPeer(t *testing.T) {
	a, b, _, dest := pointerPair(t)
	for _, s := range []*Session{a, b} {
		must(t, s, "arm", edgeMode)
	}
	until(t, b, b.Desk.Active)
	if fakeFrame(t, a, b) != "" {
		t.Fatal("edge mode authorized a viewer click")
	}
	b.mu.Lock()
	b.receive(message{T: "point", Share: b.sharing, Input: &desk.Packet{Grant: b.grant(), E: desk.Event{X: 5000, Y: 5000}}})
	if len(dest) != 0 {
		t.Fatal("legacy point reached destination")
	}
	b.mu.Unlock()
	// Model an actual old peer without the modern state publisher on the other end.
	old := fixture(t, true)
	old.view.Online = true
	old.Desk.Grant = 88
	old.peerPointer(message{Displays: b.snapshot().Displays, Grant: 99, Left: old.Desk.Left})
	if old.snapshot().PointerCapable || old.snapshot().Armed || old.action(Action{"arm", edgeMode}) == nil || len(dest) > 0 {
		t.Fatal("legacy input accepted")
	}
}

func TestStopWhileModifierHeldBothDirections(t *testing.T) {
	for _, reverse := range []bool{false, true} {
		source, dest, local, remote := pointerPair(t)
		edge := desk.Event{Kind: "move", X: 0, Y: 424, DX: -1}
		if reverse {
			source, dest, local, remote = dest, source, remote, local
			edge = desk.Event{Kind: "move", X: 2559, Y: 800, DX: 1}
		}
		for _, s := range []*Session{source, dest} {
			must(t, s, "arm", edgeMode)
		}
		until(t, source, source.Desk.Active)
		until(t, dest, dest.Desk.Active)
		source.Physical(edge)
		if source.snapshot().Mode != "local" {
			t.Fatal("touch entered")
		}
		edge.DX *= 6
		if !source.Physical(edge) {
			t.Fatal("crossing failed")
		}
		until(t, source, func() bool { return source.Desk.Mode == "sending" })
		if (<-remote).Kind != "move" {
			t.Fatal("no landing")
		}
		held := desk.Event{Kind: "key", Key: 224, Down: true}
		if !source.Physical(held) {
			t.Fatal("press leaked")
		}
		wantEvent(t, remote, held)
		must(t, dest, "stop", "")
		held.Down = false
		wantEvent(t, remote, held)
		until(t, source, func() bool { return source.grant() == 0 && source.Desk.Mode == "local" })
		if !source.Physical(held) || source.Physical(edge) || len(local)+len(remote) > 0 {
			t.Fatal("stale action after stop")
		}
	}
}

func TestFailedAnchorReleasesBothEnds(t *testing.T) {
	mac, pc, _, w := pointerPair(t)
	for _, s := range []*Session{mac, pc} {
		must(t, s, "arm", edgeMode)
	}
	until(t, mac, mac.Desk.Active)
	edge := desk.Event{Kind: "move", X: 0, Y: 424, DX: -6}
	mac.Physical(edge)
	mac.Physical(edge)
	until(t, mac, func() bool { return mac.Desk.Mode == "sending" })
	wantEvent(t, w, desk.Event{Kind: "move", X: 2557, Y: 800})
	mac.Physical(desk.Event{Kind: "hold-failed"})
	until(t, pc, func() bool { return pc.Desk.Mode == "local" && pc.grant() == 0 })
	if mac.Physical(edge) || mac.snapshot().Armed || !strings.Contains(mac.snapshot().Notice, "hold the pointer") {
		t.Fatal("source not released")
	}
}
