package desk

import "time"

// The session serializes all calls, including the completion passed to Verify.
// Apply queues ordinary input. Verify queues a move and reports whether the
// adapter actually reached its destination. Neither blocks the physical hook.
type Control struct {
	Mac, Left     bool
	Here, There   []Display
	Grant, Remote uint64
	Mode          string
	Send          func(Packet)
	Apply         func(Event) bool
	Verify        func(Event, func(bool)) bool
	Reset         func()
	Forward       func(bool)
	Fail          func()
	X, Y          int

	physical, forward, discard map[int]bool
	trip                       *handoff
	next, last, lastGrant      uint64
	blocked                    bool
}

func (c *Control) right() bool { return c.Mac == c.Left }

func (c *Control) Active() bool {
	return c.Grant != 0 && c.Remote != 0 && Valid(c.Here) && Valid(c.There)
}

func (c *Control) Origin() bool { return c.trip != nil && c.trip.outbound }

func (c *Control) Expired(now time.Time) bool {
	t := c.trip
	return t != nil && !t.deadline.IsZero() && !now.Before(t.deadline)
}

func (c *Control) Home() {
	sending := c.Origin()
	if sending && len(c.forward) > 0 {
		// The destination owns these releases. Reset releases them there.
		// Their physical repeats and ups must not leak into a local app.
		c.discard = c.forward
	}
	c.trip = nil
	c.forward = nil
	c.Mode = "local"
	if sending && c.Forward != nil {
		c.Forward(false)
	}
	if c.Reset != nil {
		c.Reset()
	}
}

func (c *Control) Stop() {
	c.Grant = 0
	c.Home()
}

func code(e Event) int {
	switch e.Kind {
	case "key":
		return e.Key
	case "button":
		return -e.Button
	}
	return 0
}

func held(m map[int]bool, e Event) map[int]bool {
	if k := code(e); k != 0 {
		if e.Down {
			if m == nil {
				m = make(map[int]bool)
			}
			m[k] = true
		} else {
			delete(m, k)
		}
	}
	return m
}

func (c *Control) Physical(e Event) (consume, stop bool) {
	if e.Kind == "stop" {
		return false, true
	}
	// Physical state outlives a grant. In particular, arming during a drag
	// must not invent a new press on the destination.
	c.physical = held(c.physical, e)
	if k := code(e); c.discard[k] {
		if !e.Down {
			delete(c.discard, k)
		}
		return true, false
	}
	if !c.Active() {
		return false, c.trip != nil
	}
	if e.Kind == "key" && e.Key == 41 && e.Down && c.Mode != "local" {
		return true, true
	}
	if c.Mode == "local" {
		return c.local(e)
	}
	if !c.current() || c.Expired(time.Now()) {
		return false, true
	}
	if !c.Origin() {
		// A real action at the destination has priority. Tagged events
		// never enter this path. Ignore zero movement from a stationary mouse.
		return false, e.Kind != "move" || e.DX != 0 || e.DY != 0
	}
	switch c.Mode {
	case "pending", "returning":
		return c.wait(e)
	case "sending":
		if e.Kind == "move" {
			c.motion(e.DX, e.DY)
		} else {
			c.forward = held(c.forward, e)
			c.send("input", e)
		}
		return true, false
	}
	return false, true
}

func (c *Control) local(e Event) (bool, bool) {
	if e.Kind != "move" {
		return false, false
	}
	right := c.right()
	d := outer(c.Here, right)
	if c.blocked {
		// Two simultaneous attempts must meet a fresh edge, even if
		// the OS continues reporting clamped coordinates at the old edge.
		if right && e.X < side(d, true) || !right && e.X > d.X {
			c.blocked = false
		}
		return false, false
	}
	if len(c.physical) != 0 || !crossing(d, right, e.X, e.Y, e.DX) {
		return false, false
	}
	c.next++
	c.begin(c.next, true)
	c.X, c.Y = landing(d, outer(c.There, !right), e.Y, !right)
	if c.Forward != nil {
		c.Forward(true)
	}
	c.send("enter", c.position())
	return true, false
}

func (c *Control) wait(e Event) (bool, bool) {
	outboundRight := c.right()
	returning := c.Mode == "returning"
	if returning {
		outboundRight = !outboundRight
	}
	if e.Kind != "move" || outboundRight && e.DX < 0 || !outboundRight && e.DX > 0 {
		c.cancel()
		// A click, wheel, key or reversal stays local. A canceled return
		// has already handed off control and requires fresh grants.
		return false, returning
	}
	if !returning {
		t := c.trip
		t.dx = clamp(t.dx+clamp(e.DX, -8192, 8192), -8192, 8192)
		t.dy = clamp(t.dy+clamp(e.DY, -8192, 8192), -8192, 8192)
	}
	return true, false
}

func (c *Control) position() Event { return Event{Kind: "move", X: c.X, Y: c.Y} }

func (c *Control) motion(dx, dy int) {
	dx, dy = clamp(dx, -8192, 8192), clamp(dy, -8192, 8192)
	right := !c.right()
	remote := outer(c.There, right)
	if len(c.forward) == 0 && inside(remote, c.X, c.Y) && crossing(remote, right, c.X+dx, c.Y+dy, dx) {
		c.X, c.Y = side(remote, right), c.Y+dy
		c.Mode = "returning"
		c.trip.deadline = time.Now().Add(transitionLimit)
		c.send("leave", c.position())
		return
	}
	c.X, c.Y = move(c.There, c.X, c.Y, dx, dy)
	c.send("input", c.position())
}

func (c *Control) deliver(e Event) bool {
	switch e.Kind {
	case "move":
		for _, d := range c.Here {
			if inside(d, e.X, e.Y) {
				c.X, c.Y = e.X, e.Y
				return c.Apply(e)
			}
		}
		return false
	case "key":
		if e.Key < 4 || e.Key > 231 || e.Key == 41 {
			return false
		}
	case "button":
		if e.Button < 1 || e.Button > 3 {
			return false
		}
	case "wheel":
		if e.DY < -120 || e.DY > 120 {
			return false
		}
	default:
		return false
	}
	c.forward = held(c.forward, e)
	return c.Apply(e)
}

// Point refuses the legacy viewer route. Target only maps coordinates.
// The app owns the separate single-use confirmation and click.
func (c *Control) Point(Packet) bool { return false }

func Target(displays []Display, x, y int) (Event, bool) {
	if !Valid(displays) || x < 0 || x > 10000 || y < 0 || y > 10000 {
		return Event{}, false
	}
	for _, d := range displays {
		if d.Primary {
			return Event{Kind: "move", X: d.X + x*(d.W-1)/10000, Y: d.Y + y*(d.H-1)/10000}, true
		}
	}
	return Event{}, false
}
