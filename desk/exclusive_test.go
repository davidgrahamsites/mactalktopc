package desk

import (
	"slices"
	"testing"
	"time"
)

func expectHold(t *testing.T, a *testPeer, e Event) {
	t.Helper()
	before := len(a.sent)
	used, stop := a.Physical(e)
	if !used || stop || len(a.sent) != before || !a.Origin() || !slices.Equal(a.switches, []bool{true}) {
		t.Fatalf("source escaped on %+v: used=%v stop=%v mode=%s hold=%v", e, used, stop, a.Mode, a.switches)
	}
}

// The physical mouse can travel farther than the entire Mac desktop while
// returning across Windows. Only relative deltas matter after edge entry.
func TestExclusiveLongReversal(t *testing.T) {
	for _, left := range []bool{false, true} {
		a, b := leftPair()
		a.Left, b.Left = left, left
		step := 1
		if left {
			step = -1
		}
		a.PushDistance = FirmPush
		edge := a.start(424, 0)
		if used, stop := a.Physical(edge); used || stop || a.Mode != "local" {
			t.Fatal("contact switched")
		}
		edge.DX = -step * FirmPush
		b.take(t, a.sendOne(t, edge, "enter"))
		accept := b.lastPacket(t, "accept")
		for _, dx := range []int{-1000, 200, -5000, 100} {
			expectHold(t, a, Event{Kind: "move", DX: dx * step, X: edge.X, Y: edge.Y})
		}
		a.take(t, accept)
		a.take(t, accept)
		b.take(t, a.lastPacket(t, "input"))
		far := side(b.Here[0], left)
		if b.X != far+100*step || len(a.sent) != 2 {
			t.Fatal("overshoot accumulated beyond the far edge or acceptance replayed", b.X)
		}
		for offset := 101; offset < 2559; offset++ {
			// Absolute source coordinates would be clamped midway through this trip.
			x := clamp(edge.X+offset*step, 0, 1311)
			b.take(t, a.sendOne(t, Event{Kind: "move", DX: step, X: x, Y: 424}, "input"))
			if b.X != far+step*offset || len(a.applied) != 0 || !slices.Equal(a.switches, []bool{true}) {
				t.Fatal("source moved before return at offset", offset)
			}
		}
		b.take(t, a.sendOne(t, Event{Kind: "move", DX: step}, "input"))
		if b.X != side(b.Here[0], !left) || a.Mode != "sending" || len(a.applied) != 0 {
			t.Fatal("touch released at last pixel")
		}
		b.take(t, a.sendOne(t, Event{Kind: "move", DX: step * (FirmPush - 1)}, "input"))
		if !a.Origin() || a.Mode != "sending" {
			t.Fatal("released on light push")
		}
		boundary := returnPair(t, a, b, Event{Kind: "move", DX: step})
		if boundary.E.X != side(b.Here[0], !left) || !slices.Equal(a.switches, []bool{true, false}) {
			t.Fatal("failed to return exactly once at the last pixel", boundary.E, a.switches)
		}
	}
}

func TestExclusiveReturnWaitsThroughReversal(t *testing.T) {
	for _, left := range []bool{false, true} {
		a, b := leftPair()
		a.Left, b.Left = left, left
		edge := a.start(424, 0)
		enterPair(t, a, b, edge)
		remote, local := delay(b), delay(a)
		b.take(t, a.sendOne(t, Event{Kind: "move", DX: -2 * edge.DX}, "leave"))
		expectHold(t, a, edge)
		if local.done != nil || len(a.applied) != 0 {
			t.Fatal("Mac moved before Windows confirmed")
		}
		remote.done(true)
		expectHold(t, a, edge)
		leftReply := b.lastPacket(t, "left")
		a.take(t, leftReply)
		expectHold(t, a, edge)
		a.take(t, leftReply)
		local.done(true)
		b.take(t, a.lastPacket(t, "home"))
		if !slices.Equal(a.switches, []bool{true, false}) {
			t.Fatal("released more than once")
		}
		b.take(t, a.sendOne(t, edge, "enter"))
		remote.done(true)
		a.take(t, b.lastPacket(t, "accept"))
		b.take(t, a.sendOne(t, Event{Kind: "move", DX: -2 * edge.DX}, "leave"))
		a.take(t, leftReply)
		if a.Mode != "returning" || a.trip.verifying || !slices.Equal(a.switches, []bool{true, false, true}) {
			t.Fatal("old acknowledgement released next hold")
		}
		a.trip.deadline = time.Now().Add(-time.Second)
		if !a.Expired(time.Now()) {
			t.Fatal("missing reply did not expire")
		}
		a.Stop()
		a.Stop()
		remote.done(true)
		a.take(t, b.lastPacket(t, "left"))
		if !slices.Equal(a.switches, []bool{true, false, true, false}) {
			t.Fatal("lost confirmation did not release exactly once")
		}
	}
}

func TestExclusiveLastPixelFromFastMotion(t *testing.T) {
	for _, left := range []bool{false, true} {
		a, b := leftPair()
		a.Left, b.Left = left, left
		edge := a.start(424, 0)
		enterPair(t, a, b, edge)
		got := returnPair(t, a, b, Event{Kind: "move", DX: -100 * edge.DX, DY: 2048})
		if got.E.Y != 1599 || got.E.X != side(b.Here[0], !left) {
			t.Fatal("did not reach Windows corner", got.E)
		}
	}
}

func TestExclusiveReturnAcrossWindowsSeam(t *testing.T) {
	for _, left := range []bool{false, true} {
		a, b := newTestPeer(true, left), newTestPeer(false, left)
		edge := a.start(500, 0)
		enterPair(t, a, b, edge)
		ext := outer(b.Here, !left)
		inner := outer(b.Here, left)
		midpoint := inner.X + inner.W/2
		b.take(t, a.sendOne(t, Event{Kind: "move", DX: midpoint - b.X, DY: 400 - b.Y}, "input"))
		if b.X != midpoint || a.Mode != "sending" {
			t.Fatal("local seam returned early")
		}
		want := side(ext, !left)
		got := returnPair(t, a, b, Event{Kind: "move", DX: want - b.X - 100*edge.DX})
		if got.E.X != want || got.E.Y != 400 {
			t.Fatal("wrong outer edge", got.E)
		}
	}
}

func TestExclusivePendingPressNeedsRelease(t *testing.T) {
	for _, press := range []Event{{Kind: "button", Button: 1, Down: true}, {Kind: "key", Key: 225, Down: true}} {
		a, b := leftPair()
		b.take(t, a.sendOne(t, a.start(424, 0), "enter"))
		expectHold(t, a, press)
		a.take(t, b.lastPacket(t, "accept"))
		b.take(t, a.sendOne(t, Event{Kind: "move", DX: 10}, "input"))
		if a.Mode != "sending" || len(b.applied) != 2 {
			t.Fatal("return while still held")
		}
		press.Down = false
		expectHold(t, a, press)
		returnPair(t, a, b, Event{Kind: "move", DX: 1})
	}
}

// A physical event may arrive after the deadline but before the next tick.
// It must request a stop without activating whatever is under the Mac cursor.
func TestExclusiveTimeoutNoStrayClick(t *testing.T) {
	for _, phase := range []string{"pending", "returning"} {
		a, b := leftPair()
		b.take(t, a.sendOne(t, a.start(424, 0), "enter"))
		if phase == "returning" {
			a.take(t, b.lastPacket(t, "accept"))
			b.take(t, a.sendOne(t, Event{Kind: "move", DX: 2}, "leave"))
		}
		a.trip.deadline = time.Now().Add(-time.Second)
		if used, stop := a.Physical(Event{Kind: "button", Button: 1, Down: true}); !used || !stop {
			t.Fatal("click escaped while expiring", phase)
		}
		a.Stop()
		if used, stop := a.Physical(Event{Kind: "button", Button: 1}); !used || stop {
			t.Fatal("release escaped", phase)
		}
		a.expectLocal(t, Event{Kind: "move", X: 5, Y: 424, DX: 1})
	}
}

func TestExclusiveStopConsumesBothKindsOfRelease(t *testing.T) {
	a, b := leftPair()
	b.take(t, a.sendOne(t, a.start(424, 0), "enter"))
	modifier := Event{Kind: "key", Key: 225, Down: true}
	button := Event{Kind: "button", Button: 1, Down: true}
	expectHold(t, a, modifier)
	a.take(t, b.lastPacket(t, "accept"))
	b.take(t, a.sendOne(t, button, "input"))
	a.Stop()
	b.Stop()
	for _, e := range []Event{modifier, button} {
		e.Down = false
		if used, stop := a.Physical(e); !used || stop {
			t.Fatal("local unmatched release", e)
		}
	}
	if len(a.physical)+len(a.discard) != 0 {
		t.Fatal("press retained after release")
	}
}
