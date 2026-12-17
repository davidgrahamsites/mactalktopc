package desk

import (
	"slices"
	"testing"
	"time"
)

func leftPair() (*testPeer, *testPeer) {
	a, b := newTestPeer(true, false), newTestPeer(false, false)
	a.Here = []Display{{ID: "Mac", W: 1312, H: 848, Scale: 200, Primary: true}}
	b.Here = []Display{{ID: "Windows", W: 2560, H: 1600, Scale: 150, Primary: true}}
	a.There = slices.Clone(b.Here)
	b.There = slices.Clone(a.Here)
	return a, b
}

type pendingMove struct {
	target Event
	done   func(bool)
}

func delay(p *testPeer) *pendingMove {
	check := &pendingMove{}
	p.Verify = func(e Event, done func(bool)) bool {
		check.target = e
		check.done = done
		return true
	}
	return check
}

func TestMacLeftWindowsRightVerifiedPositions(t *testing.T) {
	a, b := leftPair()
	local, remote := delay(a), delay(b)
	a.expectLocal(t, Event{Kind: "move", X: 1311, Y: 424, DX: 1})
	b.take(t, a.sendOne(t, a.start(424, 0), "enter"))
	if a.Mode != "pending" || b.Mode != "pending" || len(b.sent) > 0 || remote.target != (Event{Kind: "move", X: 2557, Y: 800}) {
		t.Fatal("accepted before landing or wrong target", remote.target)
	}
	remote.done(true)
	a.take(t, b.lastPacket(t, "accept"))
	if a.Mode != "sending" || b.Mode != "receiving" {
		t.Fatal("no active handoff")
	}
	unit := Event{Kind: "move", DX: 1}
	b.take(t, a.sendOne(t, unit, "input"))
	if len(b.applied) != 1 || b.applied[0].X != 2558 || b.Mode != "receiving" || len(a.applied) != 0 {
		t.Fatal("one-unit reversal returned early")
	}
	b.take(t, a.sendOne(t, unit, "leave"))
	if remote.target != (Event{Kind: "move", X: 2559, Y: 800}) || local.done != nil || len(b.sent) != 1 {
		t.Fatal("did not wait at the boundary")
	}
	remote.done(true)
	if b.resets == 0 {
		t.Fatal("did not clear remote work")
	}
	a.take(t, b.lastPacket(t, "left"))
	if a.Mode != "returning" || b.Mode != "returning" || local.target != (Event{Kind: "move", X: 2, Y: 424}) {
		t.Fatal("wrong source inset", local.target)
	}
	local.done(true)
	b.take(t, a.lastPacket(t, "home"))
	if a.Mode != "local" || b.Mode != "local" || !slices.Equal(a.switches, []bool{true, false}) || len(b.switches) > 0 {
		t.Fatal("failed to restore input ownership")
	}
}

func TestPendingAggregatesOnce(t *testing.T) {
	a, b := leftPair()
	b.take(t, a.sendOne(t, a.start(424, 0), "enter"))
	accept := b.lastPacket(t, "accept")
	for range 40 {
		if used, stop := a.Physical(Event{Kind: "move", DX: -10, DY: 1}); !used || stop {
			t.Fatal("did not hold source")
		}
	}
	if len(a.sent) != 1 || len(a.applied) != 0 {
		t.Fatal("motion before acceptance")
	}
	a.take(t, accept)
	a.take(t, accept)
	if len(a.sent) != 2 {
		t.Fatal("replayed pending movement")
	}
	b.take(t, a.lastPacket(t, "input"))
	if b.X != 2157 || b.Y != 840 {
		t.Fatal("lost motion", b.X, b.Y)
	}
	returnPair(t, a, b, Event{Kind: "move", DX: 402, DY: -40})
	if a.X != 2 || a.Y != 424 {
		t.Fatal("wrong return point")
	}
	a.sendOne(t, a.start(424, 0), "enter")
	for range 100 {
		a.Physical(Event{Kind: "move", DX: -8000, DY: 1000})
	}
	if a.X+a.trip.dx != 0 || a.Y+a.trip.dy != 1599 {
		t.Fatal("pending movement escaped the desktop")
	}
}

func TestPendingActionsNeverReplay(t *testing.T) {
	for _, action := range []Event{{Kind: "key", Key: 4, Down: true}, {Kind: "button", Button: 1, Down: true}, {Kind: "wheel", DY: -1}} {
		a, b := leftPair()
		b.take(t, a.sendOne(t, a.start(424, 0), "enter"))
		accept := b.lastPacket(t, "accept")
		expectHold(t, a, Event{Kind: "move", DX: -400})
		expectHold(t, a, action)
		if action.Down {
			expectHold(t, a, action)
			action.Down = false
			expectHold(t, a, action)
		}
		a.take(t, accept)
		b.take(t, a.lastPacket(t, "input"))
		if len(a.sent) != 2 || len(b.applied) != 2 || b.applied[1] != (Event{Kind: "move", X: 2157, Y: 800}) {
			t.Fatal("an unconfirmed action reached the destination")
		}
		returnPair(t, a, b, Event{Kind: "move", DX: 402})
	}
}

func TestOldTripAndPacketsCannotMoveNewTrip(t *testing.T) {
	a, b := leftPair()
	gate := delay(b)
	old := a.sendOne(t, a.start(424, 0), "enter")
	b.take(t, old)
	oldCallback := gate.done
	a.cancel()
	cancel := a.lastPacket(t, "cancel")
	b.take(t, cancel)
	b.take(t, a.sendOne(t, a.start(424, 0), "enter"))
	oldCallback(true)
	if len(b.sent) != 0 {
		t.Fatal("accepted canceled move")
	}
	gate.done(true)
	a.take(t, b.lastPacket(t, "accept"))
	b.take(t, old)
	b.take(t, cancel)
	press := a.sendOne(t, Event{Kind: "button", Button: 1, Down: true}, "input")
	for _, change := range []func(*Packet){
		func(p *Packet) { p.Grant++ }, func(p *Packet) { p.Source++ }, func(p *Packet) { p.ID++ }, func(p *Packet) { p.Layout++ }, func(p *Packet) { p.FromMac = !p.FromMac },
	} {
		bad := press
		change(&bad)
		b.take(t, bad)
	}
	if len(b.applied) != 0 {
		t.Fatal("accepted a mismatched grant, ID, layout or direction")
	}
	b.take(t, press)
	b.take(t, press)
	if len(b.applied) != 1 {
		t.Fatal("duplicate button press")
	}
	press.Seq += 2
	if b.Receive(press) {
		t.Fatal("accepted sequence gap")
	}
}

func TestPendingTimeoutAndFailedVerification(t *testing.T) {
	for _, which := range []string{"timeout", "landing", "boundary", "inset"} {
		a, b := leftPair()
		gate := delay(b)
		b.take(t, a.sendOne(t, a.start(424, 0), "enter"))
		if !a.Expired(time.Now().Add(250*time.Millisecond)) || a.Expired(time.Now().Add(-time.Second)) {
			t.Fatal("wrong pending timeout")
		}
		failing := b
		if which == "boundary" || which == "inset" {
			gate.done(true)
			a.take(t, b.lastPacket(t, "accept"))
			if a.Expired(time.Now().Add(time.Hour)) || b.Expired(time.Now().Add(time.Hour)) {
				t.Fatal("timeout while active")
			}
			b.take(t, a.sendOne(t, Event{Kind: "move", DX: 2}, "leave"))
			if which == "inset" {
				gate.done(true)
				gate = delay(a)
				failing = a
				a.take(t, b.lastPacket(t, "left"))
			}
		}
		if which == "timeout" {
			b.trip.deadline = time.Now().Add(-time.Second)
		}
		gate.done(which == "timeout")
		if failing.Active() || failing.Mode != "local" || failing.failures != 1 {
			t.Fatal("failed verification left input enabled", which)
		}
		failing.lastPacket(t, "cancel")
	}
}

func TestTakeoverDuringHandoff(t *testing.T) {
	for _, action := range []Event{{Kind: "move", DX: 1}, {Kind: "button", Button: 2, Down: true}, {Kind: "wheel", DY: -1}, {Kind: "key", Key: 5, Down: true}} {
		for _, mode := range []string{"pending", "receiving", "returning"} {
			a, b := leftPair()
			check := delay(b)
			b.take(t, a.sendOne(t, a.start(424, 0), "enter"))
			if mode != "pending" {
				check.done(true)
				a.take(t, b.lastPacket(t, "accept"))
				if mode == "returning" {
					b.take(t, a.sendOne(t, Event{Kind: "move", DX: 2}, "leave"))
				}
			}
			if used, stop := b.Physical(Event{Kind: "move"}); used || stop {
				t.Fatal("stationary event revoked control")
			}
			if used, stop := b.Physical(action); used || !stop {
				t.Fatal("remote owner blocked local takeover", mode, action.Kind)
			}
			b.Stop()
			before := len(b.sent)
			check.done(true)
			if b.Active() || len(b.sent) != before {
				t.Fatal("late confirmation after Stop")
			}
		}
	}
}

func TestFailClosedOnLockOrInjectionFailure(t *testing.T) {
	a, b := leftPair()
	if used, stop := a.Physical(Event{Kind: "stop"}); used || !stop {
		t.Fatal("lock did not request stop")
	}
	a.Stop()
	a.expectLocal(t, a.start(45, 0))
	a.Grant = 7
	a.Remote = 0
	a.expectLocal(t, a.start(45, 0))
	a.Remote, b.Remote = b.Grant, a.Grant
	b.Verify = func(Event, func(bool)) bool { return false }
	if b.Receive(a.sendOne(t, a.start(424, 0), "enter")) || len(b.sent) != 0 {
		t.Fatal("rejected injection queue left an acceptance")
	}
	b.Stop()
	if b.Active() {
		t.Fatal("grant retained after failed queue")
	}
}

func TestInboundRequiresHandoffAndValidInput(t *testing.T) {
	a, b := leftPair()
	b.take(t, Packet{Op: "input", Grant: b.Grant, E: Event{Kind: "button", Button: 1, Down: true}})
	b.expectLocal(t, Event{Kind: "key", Key: 4, Down: true})
	if b.Receive(a.sendOne(t, a.start(10, 0), "enter")) || len(b.applied) > 0 {
		t.Fatal("held local key lost priority")
	}
	b.expectLocal(t, Event{Kind: "key", Key: 4, Down: false})
	a.Home()
	enterPair(t, a, b, a.start(10, 0))
	for _, e := range []Event{{Kind: "button", Button: 3, Down: true}, {Kind: "button", Button: 3}, {Kind: "wheel", DY: -1}} {
		b.take(t, a.sendOne(t, e, "input"))
		if b.applied[len(b.applied)-1] != e {
			t.Fatal("missing button or wheel")
		}
	}
	a.send("unknown", Event{})
	if b.Receive(a.sent[len(a.sent)-1]) {
		t.Fatal("unknown operation accepted")
	}
}

func TestLayoutAndGrantInvalidation(t *testing.T) {
	for _, change := range []func(*testPeer){func(p *testPeer) { p.Left = !p.Left }, func(p *testPeer) { p.Here[0].Scale++ }, func(p *testPeer) { p.There[0].W++ }, func(p *testPeer) { p.Grant++ }, func(p *testPeer) { p.Remote++ }} {
		a, b := leftPair()
		gate := delay(b)
		b.take(t, a.sendOne(t, a.start(424, 0), "enter"))
		change(b)
		gate.done(true)
		if b.Mode != "local" || len(b.sent) > 0 {
			t.Fatal("stale completion survived grant or map change")
		}
	}
}

func TestCanceledReturnDiscardsLateBoundaryAndInset(t *testing.T) {
	for _, atSource := range []bool{false, true} {
		a, b := leftPair()
		enterPair(t, a, b, a.start(424, 0))
		gate := delay(b)
		b.take(t, a.sendOne(t, Event{Kind: "move", DX: 9}, "leave"))
		if atSource {
			gate.done(true)
			gate = delay(a)
			a.take(t, b.lastPacket(t, "left"))
		}
		if used, stop := a.Physical(Event{Kind: "move", DX: 5}); !used || stop {
			t.Fatal("additional outward move escaped")
		}
		expectHold(t, a, Event{Kind: "button", Button: 1, Down: true})
		if used, stop := a.Physical(Event{Kind: "key", Key: 41, Down: true}); !used || !stop {
			t.Fatal("Escape did not stop the pending return")
		}
		a.Stop()
		b.Stop()
		before := len(a.sent) + len(b.sent)
		gate.done(true)
		if a.Mode != "local" || b.Mode != "local" || len(a.sent)+len(b.sent) != before {
			t.Fatal("late completion after return cancellation")
		}
		if used, stop := a.Physical(Event{Kind: "button", Button: 1}); !used || stop {
			t.Fatal("unmatched release after return cancellation")
		}
		a.expectLocal(t, Event{Kind: "move", X: 25, Y: 360, DX: 12})
	}
}

func TestStaleLandingCallbackDuringBoundaryCheck(t *testing.T) {
	a, b := leftPair()
	gate := delay(b)
	b.take(t, a.sendOne(t, a.start(424, 0), "enter"))
	landing := gate.done
	landing(true)
	a.take(t, b.lastPacket(t, "accept"))
	b.take(t, a.sendOne(t, Event{Kind: "move", DX: 2}, "leave"))
	landing(false)
	if b.Mode != "returning" || len(b.sent) != 1 || b.failures != 0 {
		t.Fatal("stale verification changed a later phase")
	}
	gate.done(true)
	a.take(t, b.lastPacket(t, "left"))
	b.take(t, a.lastPacket(t, "home"))
}

func TestSimultaneousEarlyRetry(t *testing.T) {
	a, b := leftPair()
	x := a.sendOne(t, a.start(61, 0), "enter")
	y := b.sendOne(t, b.start(61, 0), "enter")
	a.take(t, y)
	b.take(t, x)
	a.expectLocal(t, Event{Kind: "move", X: 10, Y: 61, DX: 10})
	b.take(t, a.sendOne(t, a.start(61, 0), "enter"))
	a.take(t, b.lastPacket(t, "cancel"))
	a.expectLocal(t, a.start(61, 0))
	if len(b.applied) > 0 || !a.Active() || !b.Active() {
		t.Fatal("early retry overwrote a conflict or disarmed")
	}
}
