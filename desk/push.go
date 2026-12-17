package desk

import "time"

// Count movement, never dwell or hardware force. One quick outward stroke
// may reach the threshold. A pause, reversal, key or click breaks the push.
const (
	FirmPush   = 6
	pushWindow = 180 * time.Millisecond
)

type edgePush struct {
	contact bool
	at      time.Time
	units   int
}

func outward(dx int, right bool) int {
	if right {
		return dx
	}
	return -dx
}

func (p *edgePush) add(n, limit int, now time.Time) bool {
	if limit <= 0 {
		return true
	}
	if n <= 0 || p.at.IsZero() || now.Sub(p.at) > pushWindow {
		p.at = now
		p.units = 0
	}
	p.units += clamp(n, 0, limit)
	if p.units < limit {
		return false
	}
	*p = edgePush{}
	return true
}

// macOS reports physical deltas even at a fixed edge. The Windows hook
// runs before the cursor moves. Consume its proposed contact to keep an
// interior reference for clipped deltas until the push finishes or breaks.
func (p *edgePush) local(e Event, d Display, right, mac bool, limit int, now time.Time) (enter, consume bool) {
	touch := crossing(d, right, e.X, e.Y, e.DX)
	if limit <= 0 {
		return touch, false
	}
	n := outward(e.DX, right)
	// Only Windows can propose a point just inside the edge after contact.
	// Confine the follow-through to the same display and the same window.
	follow := !mac && p.contact && now.Sub(p.at) <= pushWindow && inside(d, e.X, e.Y) && n > 0
	if !touch && !follow {
		*p = edgePush{}
		return false, false
	}
	if !p.contact || (!mac && now.Sub(p.at) > pushWindow) {
		*p = edgePush{contact: true, at: now}
		return false, !mac
	}
	return p.add(n, limit, now), !mac
}
