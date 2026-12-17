package desk

import (
	"slices"
	"testing"
)

// These fixtures use synthetic events and explicit packet delivery. By
// default the adapter verifies immediately. Handoff tests delay completion.
type testPeer struct {
	*Control
	sent             []Packet
	applied          []Event
	switches         []bool
	resets, failures int
}

func newTestPeer(mac, left bool) *testPeer {
	a, b := testSetup()
	h, v := uint64(37), uint64(89)
	if !mac {
		a, b = b, a
		h, v = v, h
	}
	p := &testPeer{Control: &Control{Mac: mac, Left: left, Here: a, There: b, Grant: h, Remote: v, Mode: "local"}}
	p.Send = func(q Packet) { p.sent = append(p.sent, q) }
	p.Apply = func(e Event) bool { p.applied = append(p.applied, e); return true }
	p.Reset = func() { p.resets++ }
	p.Verify = func(e Event, done func(bool)) bool { done(p.Apply(e)); return true }
	p.Forward = func(on bool) { p.switches = append(p.switches, on) }
	p.Fail = func() { p.failures++ }
	return p
}

func (p *testPeer) start(row, overshoot int) Event {
	d := outer(p.Here, p.right())
	dir := 1
	if !p.right() {
		dir = -1
	}
	return Event{Kind: "move", X: side(d, p.right()) + dir*overshoot, Y: d.Y + row%d.H, DX: dir * (overshoot + 1)}
}

func (p *testPeer) sendOne(t *testing.T, e Event, op string) Packet {
	t.Helper()
	n := len(p.sent)
	used, stop := p.Physical(e)
	if !used || stop || len(p.sent) != n+1 || p.sent[n].Op != op {
		t.Fatalf("expected %s, used=%v stop=%v sent=%d mode=%s", op, used, stop, len(p.sent)-n, p.Mode)
	}
	return p.sent[n]
}

func (p *testPeer) expectLocal(t *testing.T, e Event) {
	t.Helper()
	n := len(p.sent)
	if used, stop := p.Physical(e); used || stop || len(p.sent) != n || p.Mode != "local" {
		t.Fatalf("expected local input, used=%v stop=%v state=%s", used, stop, p.Mode)
	}
}

func (p *testPeer) lastPacket(t *testing.T, op string) Packet {
	t.Helper()
	if len(p.sent) == 0 || p.sent[len(p.sent)-1].Op != op {
		t.Fatalf("expected %s in %s", op, p.Mode)
	}
	return p.sent[len(p.sent)-1]
}

func (p *testPeer) take(t *testing.T, q Packet) {
	t.Helper()
	if !p.Receive(q) {
		t.Fatalf("rejected %s %d/%d in %s", q.Op, q.ID, q.Seq, p.Mode)
	}
}

func enterPair(t *testing.T, a, b *testPeer, e Event) Packet {
	t.Helper()
	p := a.sendOne(t, e, "enter")
	if a.Mode != "pending" || !a.Origin() {
		t.Fatal("entry skipped pending")
	}
	b.take(t, p)
	a.take(t, b.lastPacket(t, "accept"))
	if a.Mode != "sending" || b.Mode != "receiving" || b.Origin() {
		t.Fatal("handoff failed")
	}
	return p
}

func returnPair(t *testing.T, a, b *testPeer, e Event) Packet {
	t.Helper()
	p := a.sendOne(t, e, "leave")
	if a.Mode != "returning" {
		t.Fatal("return skipped boundary check")
	}
	b.take(t, p)
	a.take(t, b.lastPacket(t, "left"))
	b.take(t, a.lastPacket(t, "home"))
	if a.Mode != "local" || b.Mode != "local" || !a.Active() || !b.Active() {
		t.Fatal("routine return did not preserve grants")
	}
	return p
}

func TestPreserveLocalMonitorSeams(t *testing.T) {
	mac, pc := newTestPeer(true, true), newTestPeer(false, true)
	mac.expectLocal(t, Event{Kind: "move", X: 1439, Y: 350, DX: 4})
	pc.expectLocal(t, Event{Kind: "move", X: 0, Y: 450, DX: -3})
	mac.expectLocal(t, Event{Kind: "move", X: 3359, Y: 820, DX: 1})
	pc.expectLocal(t, Event{Kind: "move", X: -1080, Y: -721, DX: -1})
}

func TestHundredRoundTripsEachWay(t *testing.T) {
	for _, left := range []bool{true, false} {
		for _, mac := range []bool{true, false} {
			a, b := newTestPeer(mac, left), newTestPeer(!mac, left)
			for n := 0; n < 100; n++ {
				edge := a.start(n*73, 0)
				enter := enterPair(t, a, b, edge)
				if !inside(outer(b.Here, b.right()), enter.E.X, enter.E.Y) || enter.ID != uint64(n+1) || len(b.applied) != n*2+1 || len(a.applied) != n {
					t.Fatal("wrong landing or duplicate move")
				}
				leave := returnPair(t, a, b, Event{Kind: "move", DX: -4 * edge.DX})
				if leave.ID != enter.ID || len(a.applied) != n+1 || len(b.applied) != n*2+2 {
					t.Fatal("wrong return count")
				}
				if !inside(outer(a.Here, a.right()), a.X, a.Y) || !slices.Equal(a.switches[n*2:], []bool{true, false}) || len(b.switches) != 0 {
					t.Fatal("wrong return or origin lifecycle")
				}
				a.expectLocal(t, a.applied[n])
			}
		}
	}
}

func TestFastOvershootAndOneUnitReversal(t *testing.T) {
	for _, mac := range []bool{true, false} {
		for _, left := range []bool{true, false} {
			a, b := newTestPeer(mac, left), newTestPeer(!mac, left)
			enter := enterPair(t, a, b, a.start(126, 27))
			dir := -1
			if !a.right() {
				dir = 1
			}
			step := a.sendOne(t, Event{Kind: "move", DX: dir}, "input")
			b.take(t, step)
			if step.E.X != enter.E.X+dir || a.Mode != "sending" || len(a.applied) > 0 {
				t.Fatal("first reversal jumped the edge")
			}
			out := returnPair(t, a, b, Event{Kind: "move", DX: dir * 700})
			if out.E.X != side(outer(b.Here, b.right()), b.right()) || len(b.applied) != 3 {
				t.Fatal("overshoot missed boundary")
			}
		}
	}
}

func TestSimultaneousRequestsCancelUntilBothLeaveEdge(t *testing.T) {
	a, b := newTestPeer(true, false), newTestPeer(false, false)
	x := a.sendOne(t, a.start(190, 0), "enter")
	y := b.sendOne(t, b.start(210, 0), "enter")
	b.take(t, x)
	a.take(t, y)
	b.take(t, a.lastPacket(t, "cancel"))
	a.take(t, b.lastPacket(t, "cancel"))
	for _, p := range []*testPeer{a, b} {
		if p.Mode != "local" || len(p.applied) != 0 || !slices.Equal(p.switches, []bool{true, false}) {
			t.Fatal("conflict moved a cursor")
		}
		p.expectLocal(t, p.start(190, 0))
		p.expectLocal(t, Event{Kind: "move", X: 100, Y: 180, DX: 1})
	}
	enterPair(t, a, b, a.start(190, 0))
}

func TestHeldInputAndEmergencyRelease(t *testing.T) {
	for _, press := range []Event{{Kind: "button", Button: 1, Down: true}, {Kind: "key", Key: 225, Down: true}} {
		a, b := newTestPeer(true, true), newTestPeer(false, true)
		up := press
		up.Down = false
		grant := a.Grant
		a.Stop()
		a.expectLocal(t, press)
		a.Grant = grant
		a.expectLocal(t, a.start(300, 0))
		a.expectLocal(t, up)
		enterPair(t, a, b, a.start(300, 0))
		b.take(t, a.sendOne(t, press, "input"))
		b.take(t, a.sendOne(t, Event{Kind: "move", DX: -10}, "input"))
		b.take(t, a.sendOne(t, up, "input"))
		if a.Mode != "sending" {
			t.Fatal("crossed during drag, modifier hold or release")
		}
		returnPair(t, a, b, Event{Kind: "move", DX: -1})
		enterPair(t, a, b, a.start(300, 0))
		b.take(t, a.sendOne(t, press, "input"))
		before := len(a.sent)
		if used, stop := a.Physical(Event{Kind: "key", Key: 41, Down: true}); !used || !stop || len(a.sent) != before {
			t.Fatal("escape left the local computer")
		}
		a.Stop()
		if a.Active() || a.Mode != "local" || a.resets < 2 {
			t.Fatal("stop did not reset ownership")
		}
		if used, stop := a.Physical(up); !used || stop {
			t.Fatal("orphan release leaked to local app")
		}
	}
}

func TestDisconnectAndGrantReplacement(t *testing.T) {
	a, b := newTestPeer(true, true), newTestPeer(false, true)
	enter := enterPair(t, a, b, a.start(12, 0))
	old := a.sendOne(t, Event{Kind: "key", Key: 4, Down: true}, "input")
	b.take(t, old)
	b.Stop()
	if b.Active() || b.Mode != "local" {
		t.Fatal("disconnect kept receiving")
	}
	count := len(b.applied)
	b.take(t, enter)
	b.take(t, old)
	b.Grant = 123
	b.Here = b.Here[:1]
	b.take(t, enter)
	b.take(t, old)
	if b.Mode != "local" || len(b.applied) != count {
		t.Fatal("stale grant wrote input")
	}
	a.Home()
	a.Remote = b.Grant
	a.There = b.Here
	a.Physical(Event{Kind: "key", Key: 4, Down: false})
	enterPair(t, a, b, a.start(12, 0))
	b.take(t, old)
	if b.Mode != "receiving" || len(b.applied) != count+1 {
		t.Fatal("old session changed current grant")
	}
	if _, stop := b.Physical(Event{Kind: "move", DX: 1}); !stop {
		t.Fatal("local movement did not take priority")
	}
}

func TestViewerUsesOnlyPrimaryDisplay(t *testing.T) {
	b := newTestPeer(false, true)
	primary := b.Here[0]
	for _, origin := range []int{0, 5000, 10000} {
		e, ok := Target(b.Here, origin, origin)
		if !ok || e.Kind != "move" || e.X != primary.X+origin*(primary.W-1)/10000 || e.Y != primary.Y+origin*(primary.H-1)/10000 {
			t.Fatalf("wrong target %+v", e)
		}
		if b.Point(Packet{Grant: b.Grant, E: e}) || len(b.applied) > 0 {
			t.Fatal("legacy point path still enabled")
		}
	}
	for _, e := range []Event{{X: -1}, {Y: 10001}, {X: 10001}, {Y: -1}} {
		if _, ok := Target(b.Here, e.X, e.Y); ok {
			t.Fatal("invalid coordinates accepted")
		}
	}
	if _, ok := Target(b.Here[1:], 0, 0); ok {
		t.Fatal("no primary display")
	}
}

func TestRejectMalformedInput(t *testing.T) {
	for _, e := range []Event{{Kind: "move", X: 999999}, {Kind: "key", Key: 41}, {Kind: "key", Key: 255}, {Kind: "button", Button: -1}, {Kind: "wheel", DY: 121}, {Kind: "unknown"}} {
		a, b := newTestPeer(true, true), newTestPeer(false, true)
		enterPair(t, a, b, a.start(140, 0))
		a.send("input", e)
		if b.Receive(a.lastPacket(t, "input")) || len(b.applied) != 1 {
			t.Fatalf("accepted invalid packet %+v", e)
		}
	}
}

func BenchmarkPairedMoves(b *testing.B) {
	a, z := newTestPeer(true, true), newTestPeer(false, true)
	delivered := 0
	z.Apply = func(Event) bool { delivered++; return true }
	a.Send = func(p Packet) {
		if !z.Receive(p) {
			b.Fatal("lost input")
		}
	}
	z.Send = func(p Packet) {
		if !a.Receive(p) {
			b.Fatal("lost response")
		}
	}
	a.Physical(a.start(200, 0))
	a.Physical(Event{Kind: "move", DX: 120})
	delivered = 0
	b.ReportAllocs()
	b.ResetTimer()
	for n := 0; n < b.N; n++ {
		a.Physical(Event{Kind: "move", DX: 1 - 2*(n%2)})
	}
	if delivered != b.N {
		b.Fatalf("delivered %d of %d", delivered, b.N)
	}
}
