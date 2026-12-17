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

// Move through adjacent displays. For a horizontal sweep, walk every
// intervening seam at the destination row. An overshoot lands on the last
// reachable pixel. A gap, even a one-pixel gap, ends the sweep.
func move(ds []Display, x, y, dx, dy int) (int, int) {
	cur := ds[0]
	for _, d := range ds {
		if inside(d, x, y) {
			cur = d
			break
		}
	}
	nx, ny := x+dx, y+dy
	if ny < cur.Y || ny >= cur.Y+cur.H {
		// Vertical or diagonal move into another row of the desktop.
		for _, d := range ds {
			if inside(d, nx, ny) {
				return nx, ny
			}
		}
	} else {
		for !inside(cur, nx, ny) {
			// Every step advances strictly towards nx, even on mirrored layouts.
			nextX := cur.X - 1
			if nx >= cur.X+cur.W {
				nextX = cur.X + cur.W
			}
			found := false
			for _, d := range ds {
				if inside(d, nextX, ny) {
					cur = d
					found = true
					break
				}
			}
			if !found {
				break
			}
		}
	}
	return clamp(nx, cur.X, cur.X+cur.W-1), clamp(ny, cur.Y, cur.Y+cur.H-1)
}
