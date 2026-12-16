package desk

type Packet struct {
	Op    string
	Grant uint64
	E     Event
}
type Control struct {
	Mac, Left         bool
	Here, There       []Display
	Grant, Remote     uint64
	Mode              string
	Send              func(Packet)
	Apply             func(Event) bool
	Reset             func()
	fresh             bool
	X, Y              int
	physical, forward map[int]bool
}

func (c *Control) right() bool { return c.Mac == c.Left }
func (c *Control) Active() bool {
	return c.Grant != 0 && c.Remote != 0 && Valid(c.Here) && Valid(c.There)
}
func (c *Control) Home() {
	c.Mode = "local"
	c.forward = nil
	c.Reset()
}
func (c *Control) Stop()                   { c.Grant = 0; c.physical = nil; c.Home() }
func (c *Control) send(op string, e Event) { c.Send(Packet{op, c.Remote, e}) }
func held(m map[int]bool, e Event) map[int]bool {
	if m == nil {
		m = make(map[int]bool)
	}
	k := e.Key
	if e.Kind == "button" {
		k = -e.Button
	} else if e.Kind != "key" {
		return m
	}
	if e.Down {
		m[k] = true
	} else {
		delete(m, k)
	}
	return m
}
func (c *Control) Physical(e Event) (consume, stop bool) {
	if e.Kind == "stop" {
		return false, true
	}
	if !c.Active() {
		c.physical = nil
		return false, false
	}
	c.physical = held(c.physical, e)
	if e.Kind == "key" && e.Key == 41 && e.Down && c.Mode != "local" {
		return true, true
	}
	if c.Mode == "receiving" {
		if e.Kind == "button" || e.Kind == "key" || e.Kind == "move" && (e.DX != 0 || e.DY != 0) {
			return false, true
		}
		return false, false
	}
	local := outer(c.Here, c.right())
	remote := outer(c.There, !c.right())
	if c.Mode == "local" {
		if e.Kind != "move" || len(c.physical) > 0 || !crossing(local, c.right(), e.X, e.Y, e.DX) {
			return false, false
		}
		c.X, c.Y = landing(local, remote, e.Y, !c.right())
		c.fresh = true
		c.Mode = "sending"
		c.send("enter", Event{Kind: "move", X: c.X, Y: c.Y})
		return true, false
	}
	if e.Kind == "move" {
		dx, dy := clamp(e.DX, -8192, 8192), clamp(e.DY, -8192, 8192)
		reverse := c.fresh && ((c.right() && dx < 0) || (!c.right() && dx > 0))
		if dx != 0 {
			c.fresh = false
		}
		if len(c.forward) == 0 && inside(remote, c.X, c.Y) && (reverse || crossing(remote, !c.right(), c.X+dx, c.Y+dy, dx)) {
			x, y := landing(remote, local, c.Y+dy, c.right())
			c.send("leave", Event{})
			c.Home()
			if !c.Apply(Event{Kind: "move", X: x, Y: y}) {
				return false, true
			}
			return true, false
		}
		c.X, c.Y = move(c.There, c.X, c.Y, dx, dy)
		e.X = c.X
		e.Y = c.Y
	} else if e.Kind == "key" || e.Kind == "button" {
		c.forward = held(c.forward, e)
	}
	c.send("input", e)
	return true, false
}
func (c *Control) Receive(p Packet) bool {
	if !c.Active() || p.Grant != c.Grant {
		return true
	}
	switch p.Op {
	case "enter":
		if c.Mode == "sending" && c.Mac {
			return true
		}
		if p.E.Kind != "move" || len(c.physical) > 0 {
			return false
		}
		c.Home()
		c.Mode = "receiving"
	case "leave":
		if c.Mode == "receiving" {
			c.Home()
		}
		return true
	case "input":
		if c.Mode != "receiving" {
			return true
		}
	default:
		return false
	}
	return c.deliver(p.E)
}
func (c *Control) deliver(e Event) bool {
	switch e.Kind {
	case "move":
		for _, d := range c.Here {
			if inside(d, e.X, e.Y) {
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
	return c.Apply(e)
}

// Point accepts normalized panel coordinates only for the primary screen.
func (c *Control) Point(p Packet) bool {
	if !c.Active() || p.Grant != c.Grant || c.Mode != "local" {
		return true
	}
	e := p.E
	if e.X < 0 || e.X > 10000 || e.Y < 0 || e.Y > 10000 || e.Button < 0 || e.Button > 3 {
		return false
	}
	for _, d := range c.Here {
		if d.Primary {
			if !c.deliver(Event{Kind: "move", X: d.X + e.X*(d.W-1)/10000, Y: d.Y + e.Y*(d.H-1)/10000}) {
				return false
			}
			if e.Button != 0 {
				return c.deliver(Event{Kind: "button", Button: e.Button, Down: e.Down})
			}
			return true
		}
	}
	return false
}
