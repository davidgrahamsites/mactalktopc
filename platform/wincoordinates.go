package platform

// Windows maps an absolute tick to floor(tick * size / 65536). Choose
// the midpoint of the integer ticks for this pixel. Rounding the continuous
// midpoint down can hit the previous pixel on desktops wider than 32768.
func normalizePixel(v, base, size int) (int32, bool) {
	if size < 1 || size > 65536 || v < base || v >= base+size {
		return 0, false
	}
	start := ((v-base)*65536 + size - 1) / size
	end := ((v-base+1)*65536 + size - 1) / size
	return int32((start + end) / 2), true
}

// The low-level hook receives a proposed point before the physical cursor
// moves. Preserve signed deltas even across negative desktop coordinates.
func windowsMove(x, y, oldX, oldY int) Event {
	return Event{Kind: "move", X: x, Y: y, DX: x - oldX, DY: y - oldY}
}
