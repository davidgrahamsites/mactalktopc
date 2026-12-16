package desk

import (
	"fmt"
	"testing"
)

// A test peer records only synthetic fixture traffic. Each test controls
// delivery order explicitly, including simultaneous edge requests.
type testPeer struct {
	*Control
	sent    []Packet
	applied []Event
	resets  int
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
	return p
}
func (p *testPeer) start(row, overshoot int) Event {
	d := outer(p.Here, p.right())
	dir := 1
	if !p.right() {
		dir = -1
	}
	return Event{Kind: "move", X: side(d, p.right()) + dir*overshoot, Y: d.Y + row%(d.H), DX: dir * (overshoot + 1)}
}
func (p *testPeer) sendOne(t *testing.T, e Event, op string) Packet {
	t.Helper()
	count := len(p.sent)
	used, stop := p.Physical(e)
	if !used || stop || len(p.sent) != count+1 || p.sent[count].Op != op {
		t.Fatalf("expected %s, used=%v stop=%v sent=%d mode=%s", op, used, stop, len(p.sent)-count, p.Mode)
	}
	return p.sent[count]
}
func (p *testPeer) expectLocal(t *testing.T, e Event) {
	t.Helper()
	n := len(p.sent)
	if used, stop := p.Physical(e); used || stop || len(p.sent) != n || p.Mode != "local" {
		t.Fatalf("expected local event, used=%v stop=%v mode=%s", used, stop, p.Mode)
	}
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
			src, dst := newTestPeer(mac, left), newTestPeer(!mac, left)
			for n := 0; n < 100; n++ {
				edge := src.start(n*73, 0)
				enter := src.sendOne(t, edge, "enter")
				if !dst.Receive(enter) || src.Mode != "sending" || dst.Mode != "receiving" || len(dst.applied) != n+1 {
					t.Fatalf("handoff failed on trip %d", n)
				}
				if !inside(outer(dst.Here, dst.right()), enter.E.X, enter.E.Y) {
					t.Fatal("missed destination monitor")
				}
				leave := src.sendOne(t, Event{Kind: "move", DX: -4 * edge.DX}, "leave")
				if !dst.Receive(leave) || src.Mode != "local" || dst.Mode != "local" || len(src.applied) != n+1 {
					t.Fatalf("return failed on trip %d", n)
				}
				arrival := src.applied[n]
				if !inside(outer(src.Here, src.right()), arrival.X, arrival.Y) {
					t.Fatal("returned to wrong monitor")
				}
				src.expectLocal(t, arrival)
			}
		}
	}
}

func TestFastOvershootAndOneUnitReversal(t *testing.T) {
	for _, mac := range []bool{true, false} {
		for _, delta := range []int{0, 27} {
			t.Run(fmt.Sprintf("Mac=%t/overshoot=%d", mac, delta), func(t *testing.T) {
				p := newTestPeer(mac, true)
				s := p.start(126, delta)
				p.sendOne(t, s, "enter")
				dir := 1
				if p.right() {
					dir = -1
				}
				p.sendOne(t, Event{Kind: "move", DX: dir}, "leave")
			})
		}
	}
}

func TestOnlyMacWinsSimultaneousRequests(t *testing.T) {
	for _, firstMac := range []bool{true, false} {
		a, b := newTestPeer(true, true), newTestPeer(false, true)
		fromMac := a.sendOne(t, a.start(190, 0), "enter")
		fromPC := b.sendOne(t, b.start(210, 0), "enter")
		if firstMac {
			b.Receive(fromMac)
			a.Receive(fromPC)
		} else {
			a.Receive(fromPC)
			b.Receive(fromMac)
		}
		if a.Mode != "sending" || b.Mode != "receiving" || len(a.applied) != 0 || len(b.applied) != 1 {
			t.Fatalf("dual owner or missing winner: %s/%s", a.Mode, b.Mode)
		}
		if !b.Receive(a.sendOne(t, Event{Kind: "move", DX: 25}, "input")) || len(b.applied) != 2 {
			t.Fatal("winning controller lost authority")
		}
	}
}

func TestHeldInputAndEmergencyRelease(t *testing.T) {
	for _, press := range []Event{{Kind: "button", Button: 1, Down: true}, {Kind: "key", Key: 225, Down: true}} {
		a := newTestPeer(true, true)
		up := press
		up.Down = false
		a.expectLocal(t, press)
		a.expectLocal(t, a.start(300, 0))
		a.expectLocal(t, up)
		a.sendOne(t, a.start(300, 0), "enter")
		a.sendOne(t, press, "input")
		a.sendOne(t, Event{Kind: "move", DX: -10}, "input")
		if a.Mode != "sending" {
			t.Fatal("crossed during drag or modifier hold")
		}
		a.sendOne(t, up, "input")
		a.sendOne(t, Event{Kind: "move", DX: -1}, "leave")
		a.sendOne(t, a.start(300, 0), "enter")
		before := len(a.sent)
		used, stop := a.Physical(Event{Kind: "key", Key: 41, Down: true})
		if !used || !stop || len(a.sent) != before {
			t.Fatal("escape left the local computer")
		}
		a.Stop()
		if a.Active() || a.Mode != "local" || a.resets < 2 {
			t.Fatal("stop did not reset ownership")
		}
	}
}

func TestDisconnectAndGrantReplacement(t *testing.T) {
	a, b := newTestPeer(true, true), newTestPeer(false, true)
	enter := a.sendOne(t, a.start(12, 0), "enter")
	if !b.Receive(enter) {
		t.Fatal("entry failed")
	}
	old := a.sendOne(t, Event{Kind: "key", Key: 4, Down: true}, "input")
	if !b.Receive(old) {
		t.Fatal("input failed")
	}
	b.Stop()
	if b.Active() || b.Mode != "local" {
		t.Fatal("disconnect kept receiving")
	}
	count := len(b.applied)
	b.Receive(enter)
	b.Receive(old)
	b.Grant = 123
	b.Here = b.Here[:1] // HDMI unplugged
	b.Receive(enter)
	b.Receive(old)
	if b.Mode != "local" || len(b.applied) != count {
		t.Fatal("stale grant wrote input")
	}
	a.Home()
	a.Remote = b.Grant
	a.There = b.Here
	a.Physical(Event{Kind: "key", Key: 4, Down: false})
	if !b.Receive(a.sendOne(t, a.start(12, 0), "enter")) || len(b.applied) != count+1 {
		t.Fatal("new grant or display layout failed")
	}
	b.Receive(old)
	b.Receive(Packet{Op: "leave", Grant: enter.Grant})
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
		n := len(b.applied)
		if !b.Point(Packet{Grant: b.Grant, E: Event{X: origin, Y: origin, Button: 1, Down: true}}) || len(b.applied) != n+2 {
			t.Fatal("valid point rejected")
		}
		moved := b.applied[n]
		if moved.Kind != "move" || moved.X != primary.X+origin*(primary.W-1)/10000 || moved.Y != primary.Y+origin*(primary.H-1)/10000 {
			t.Fatalf("wrong target %+v", moved)
		}
	}
	n := len(b.applied)
	b.Point(Packet{Grant: b.Grant - 1, E: Event{Button: 1}})
	for _, bad := range []Event{{X: -1}, {Y: 10001}, {Button: 4}} {
		b.Point(Packet{Grant: b.Grant, E: bad})
	}
	if len(b.applied) != n {
		t.Fatal("unauthorized panel action applied")
	}
}

func TestRejectMalformedInput(t *testing.T) {
	b := newTestPeer(false, true)
	b.Mode = "receiving"
	for _, e := range []Event{{Kind: "move", X: 999999}, {Kind: "key", Key: 41}, {Kind: "key", Key: 255}, {Kind: "button", Button: -1}, {Kind: "wheel", DY: 121}, {Kind: "unknown"}} {
		if b.Receive(Packet{Op: "input", Grant: b.Grant, E: e}) {
			t.Fatalf("accepted invalid packet %+v", e)
		}
	}
	if len(b.applied) != 0 {
		t.Fatal("injected invalid input")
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

func TestFailClosedOnLockOrInjectionFailure(t *testing.T) {
	p := newTestPeer(true, true)
	if used, stop := p.Physical(Event{Kind: "stop"}); used || !stop {
		t.Fatal("lock did not request stop")
	}
	p.Stop()
	p.expectLocal(t, p.start(45, 0))
	p.Grant = 70
	p.Remote = 0
	p.expectLocal(t, p.start(45, 0))
	p.Remote = 71
	p.sendOne(t, p.start(45, 0), "enter")
	p.Apply = func(Event) bool { return false }
	if _, stop := p.Physical(Event{Kind: "move", DX: -6}); !stop {
		t.Fatal("failed home landing retained control")
	}
	if p.Point(Packet{Grant: p.Grant, E: Event{X: 5000, Y: 5000, Button: 1}}) {
		t.Fatal("viewer accepted failed move")
	}
}

func TestInboundRequiresHandoffAndValidInput(t *testing.T) {
	p := newTestPeer(false, true)
	wrong := Packet{Grant: p.Grant, Op: "input", E: Event{Kind: "button", Button: 1, Down: true}}
	p.Receive(wrong)
	if len(p.applied) != 0 {
		t.Fatal("button accepted without entering")
	}
	p.expectLocal(t, Event{Kind: "key", Key: 4, Down: true})
	enter := Packet{Grant: p.Grant, Op: "enter", E: Event{Kind: "move", X: 3, Y: 30}}
	if p.Receive(enter) || len(p.applied) != 0 {
		t.Fatal("local held key lost priority")
	}
	p.expectLocal(t, Event{Kind: "key", Key: 4, Down: false})
	if !p.Receive(enter) {
		t.Fatal("valid enter rejected")
	}
	p.Point(Packet{Grant: p.Grant, E: Event{Button: 1}})
	if len(p.applied) != 1 {
		t.Fatal("viewer stole the active controller")
	}
	if p.Receive(Packet{Grant: p.Grant, Op: "unknown"}) {
		t.Fatal("unrecognized operation accepted")
	}
	for _, e := range []Event{{Kind: "button", Button: 3, Down: true}, {Kind: "button", Button: 3}, {Kind: "wheel", DY: -1}} {
		if !p.Receive(Packet{Grant: p.Grant, Op: "input", E: e}) || p.applied[len(p.applied)-1] != e {
			t.Fatal("missing button or wheel input")
		}
	}
	if used, stop := p.Physical(Event{Kind: "move"}); used || stop {
		t.Fatal("zero-delta movement revoked active input")
	}
}
