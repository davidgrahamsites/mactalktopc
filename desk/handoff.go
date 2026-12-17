package desk

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"slices"
	"time"
)

const transitionLimit = 250 * time.Millisecond

// Grant names the recipient's grant, Source the sender's. FromMac names
// the initiator throughout the trip. Seq increases in each direction over
// the session's ordered connection, including replies and cancellation.
type Packet struct {
	Op                             string
	Grant, Source, ID, Seq, Layout uint64
	FromMac                        bool
	E                              Event
}

type handoff struct {
	id, layout, grant, remote, sent, received uint64
	here, there                               []Display
	outbound, left, verifying                 bool
	dx, dy                                    int
	deadline                                  time.Time
}

// Number the layout in Mac, Windows order on both ends. Hash only at the
// transition. Ordinary motion compares the small local snapshots directly.
func (c *Control) layout() uint64 {
	mac, pc := c.Here, c.There
	if !c.Mac {
		mac, pc = pc, mac
	}
	b, _ := json.Marshal(struct {
		Mac, Windows []Display
		Left         bool
	}{mac, pc, c.Left})
	h := sha256.Sum256(b)
	return binary.BigEndian.Uint64(h[:])
}

func (c *Control) begin(id uint64, outbound bool) {
	c.push = edgePush{}
	c.Mode = "pending"
	c.trip = &handoff{id: id, outbound: outbound, grant: c.Grant, remote: c.Remote,
		here: slices.Clone(c.Here), there: slices.Clone(c.There), left: c.Left,
		layout: c.layout(), deadline: time.Now().Add(transitionLimit)}
}

func (c *Control) current() bool {
	t := c.trip
	return t != nil && t.grant == c.Grant && t.remote == c.Remote && t.left == c.Left &&
		slices.Equal(t.here, c.Here) && slices.Equal(t.there, c.There)
}

func (c *Control) send(op string, e Event) {
	t := c.trip
	t.sent++
	c.Send(Packet{Op: op, Grant: t.remote, Source: t.grant, ID: t.id, Layout: t.layout, Seq: t.sent, FromMac: c.Mac == t.outbound, E: e})
}

func (c *Control) cancel() {
	c.send("cancel", Event{})
	c.Home()
}

// Verify may finish after Stop, a replaced grant, or even another crossing.
// Capture the trip itself so a late callback can never acknowledge a new one.
func (c *Control) verify(e Event, done func()) bool {
	t := c.trip
	if c.Verify == nil || t.verifying {
		return false
	}
	phase := c.Mode
	t.verifying = true
	return c.Verify(e, func(ok bool) {
		if c.trip != t || c.Mode != phase || !t.verifying {
			return
		}
		t.verifying = false
		if !c.current() {
			c.Home()
			return
		}
		if !ok || c.Expired(time.Now()) {
			c.cancel()
			c.Grant = 0
			if c.Fail != nil {
				c.Fail()
			}
			return
		}
		c.X, c.Y = e.X, e.Y
		done()
	})
}

func (c *Control) Receive(p Packet) bool {
	if !c.Active() || p.Grant != c.Grant || p.Source != c.Remote {
		return true
	}
	if p.ID == 0 || p.Seq == 0 {
		return false
	}
	if c.trip != nil && (!c.current() || c.Expired(time.Now())) {
		return false
	}
	if p.Op == "enter" {
		return c.enter(p)
	}
	t := c.trip
	if t == nil || t.id != p.ID || p.FromMac != (c.Mac == t.outbound) || p.Layout != t.layout || p.Seq <= t.received {
		return true
	}
	if p.Seq != t.received+1 {
		return false
	}
	t.received = p.Seq
	if p.Op == "cancel" {
		if c.Origin() && c.Mode == "pending" {
			c.blocked = true
		}
		c.Home()
		return true
	}
	if t.outbound {
		return c.reply(p)
	}
	switch p.Op {
	case "input":
		return c.Mode == "receiving" && c.deliver(p.E)
	case "leave":
		if c.Mode != "receiving" || len(c.forward) != 0 || !c.atEdge(p.E, 0) {
			return false
		}
		c.Mode = "returning"
		t.deadline = time.Now().Add(transitionLimit)
		return c.verify(p.E, func() {
			// All earlier input, including any releases, was ahead of
			// the boundary check on the same serial injection queue.
			if c.Reset != nil {
				c.Reset()
			}
			c.send("left", c.position())
		})
	case "home":
		if c.Mode != "returning" || t.verifying {
			return false
		}
		c.Home()
		return true
	}
	return false
}

func (c *Control) atEdge(e Event, inset int) bool {
	right := c.right()
	d := outer(c.Here, right)
	if right {
		inset = -inset
	}
	return e.Kind == "move" && inside(d, e.X, e.Y) && e.X == side(d, right)+inset
}

func (c *Control) enter(p Packet) bool {
	if p.FromMac == c.Mac || p.Seq != 1 {
		return false
	}
	if c.lastGrant != c.Grant {
		c.last, c.lastGrant = 0, c.Grant
	}
	if p.ID <= c.last {
		return true
	}
	if p.Layout != c.layout() || !c.atEdge(p.E, 2) {
		return false
	}
	c.last = p.ID
	if c.Origin() && c.Mode == "pending" {
		c.blocked = true
		c.cancel()
		return true
	}
	if c.Mode == "local" && c.blocked {
		// The other source left the edge first. Reject its retry without
		// disarming either device while this pointer is still at the edge.
		c.begin(p.ID, false)
		c.cancel()
		return true
	}
	if c.Mode != "local" || len(c.physical) != 0 {
		return false
	}
	c.begin(p.ID, false)
	c.trip.received = p.Seq
	return c.verify(p.E, func() {
		c.Mode = "receiving"
		c.trip.deadline = time.Time{}
		c.send("accept", c.position())
	})
}

func (c *Control) reply(p Packet) bool {
	if p.E != c.position() {
		return false
	}
	switch p.Op {
	case "accept":
		if c.Mode != "pending" {
			return false
		}
		c.Mode = "sending"
		t := c.trip
		t.deadline = time.Time{}
		if t.dx != 0 || t.dy != 0 {
			c.motion(t.dx, t.dy)
		}
		return true
	case "left":
		if c.Mode != "returning" {
			return false
		}
		x, y := landing(outer(c.There, !c.right()), outer(c.Here, c.right()), p.E.Y, c.right())
		return c.verify(Event{Kind: "move", X: x, Y: y}, func() {
			c.send("home", Event{})
			c.Home()
		})
	}
	return false
}
