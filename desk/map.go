// Package desk handles outer-edge selection and exclusive input ownership.
package desk

import "edges/platform"

type Display = platform.Display
type Event = platform.Event

func Valid(ds []Display) bool {
	if len(ds) < 1 || len(ds) > 64 {
		return false
	}
	for _, d := range ds {
		if d.W < 8 || d.H < 8 || d.W > 65536 || d.H > 65536 || d.X < -1000000 || d.X > 1000000 || d.Y < -1000000 || d.Y > 1000000 {
			return false
		}
	}
	return true
}
func side(d Display, right bool) int {
	if right {
		return d.X + d.W - 1
	}
	return d.X
}
func outer(ds []Display, right bool) Display {
	a := ds[0]
	for _, d := range ds[1:] {
		x, y := side(d, right), side(a, right)
		if (right && x > y) || (!right && x < y) || (x == y && ((d.Primary && !a.Primary) || (d.Primary == a.Primary && d.ID < a.ID))) {
			a = d
		}
	}
	return a
}
func inside(d Display, x, y int) bool { return x >= d.X && x < d.X+d.W && y >= d.Y && y < d.Y+d.H }
func clamp(n, low, high int) int      { return min(max(n, low), high) }
func landing(from, to Display, y int, right bool) (int, int) {
	offset := clamp(y-from.Y, 0, from.H-1)
	x := to.X + 2
	if right {
		x = to.X + to.W - 3
	}
	return x, to.Y + (offset*(to.H-1)+(from.H-1)/2)/(from.H-1)
}
func crossing(d Display, right bool, x, y, dx int) bool {
	if y < d.Y || y >= d.Y+d.H {
		return false
	}
	return (right && x >= side(d, true) && dx > 0) || (!right && x <= d.X && dx < 0)
}

// Move across adjacent local monitors. Clamp to the current monitor if the path ends in a gap.
func move(ds []Display, x, y, dx, dy int) (int, int) {
	var cur = ds[0]
	for _, d := range ds {
		if inside(d, x+dx, y+dy) {
			return x + dx, y + dy
		}
		if inside(d, x, y) {
			cur = d
		}
	}
	return clamp(x+dx, cur.X, cur.X+cur.W-1), clamp(y+dy, cur.Y, cur.Y+cur.H-1)
}
