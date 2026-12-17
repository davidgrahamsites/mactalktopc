package desk

import (
	"testing"
	"time"
)

func TestFirmPushHasShortWindow(t *testing.T) {
	now := time.Unix(1, 0)
	for _, mac := range []bool{true, false} {
		for _, right := range []bool{true, false} {
			p := edgePush{}
			d := Display{X: -100, Y: -25, W: 100, H: 80}
			contact := side(d, right)
			step := func(ms, delta int, enter, consume bool) {
				t.Helper()
				e := Event{Kind: "move", X: contact, Y: 12, DX: outward(delta, right)}
				got, used := p.local(e, d, right, mac, FirmPush, now.Add(time.Duration(ms)*time.Millisecond))
				if got != enter || used != consume {
					t.Fatalf("mac %v right %v at %d got %v,%v", mac, right, ms, got, used)
				}
			}
			step(0, 90, false, !mac)
			step(15, 5, false, !mac)
			step(220, 1, false, !mac)
			step(224, -1, false, false)
			step(235, 8, false, !mac)
			step(245, 4, false, !mac)
			step(247, 0, false, false)
			step(250, 1, false, !mac)
			step(255, 3, false, !mac)
			step(265, 3, true, !mac)
		}
	}
}

func TestFirmReturnClearsOnReversalAndButton(t *testing.T) {
	a, b := leftPair()
	a.PushDistance = FirmPush
	edge := a.start(424, 0)
	a.Physical(edge)
	edge.DX = -FirmPush
	enterPair(t, a, b, edge)
	motion := func(dx int) { b.take(t, a.sendOne(t, Event{Kind: "move", DX: dx}, "input")) }
	motion(7) // Last two units reach the edge. Five remain.
	motion(-1)
	motion(2)
	down := Event{Kind: "button", Button: 1, Down: true}
	b.take(t, a.sendOne(t, down, "input"))
	motion(400)
	down.Down = false
	b.take(t, a.sendOne(t, down, "input"))
	motion(5)
	if b.X != 2559 || !a.Origin() || a.Mode != "sending" {
		t.Fatal("left early")
	}
	returnPair(t, a, b, Event{Kind: "move", DX: 1})
}

func TestFastPushCountsOnlyOvershoot(t *testing.T) {
	a, b := leftPair()
	a.PushDistance = FirmPush
	edge := a.start(424, 0)
	a.Physical(edge)
	edge.DX = -FirmPush
	enterPair(t, a, b, edge)
	b.take(t, a.sendOne(t, Event{Kind: "move", DX: -2000}, "input"))
	b.take(t, a.sendOne(t, Event{Kind: "move", DX: 2001}, "input"))
	if b.X != 2558 || !a.Origin() {
		t.Fatal("premature pressure")
	}
	returnPair(t, a, b, Event{Kind: "move", DX: 1 + FirmPush})
}
