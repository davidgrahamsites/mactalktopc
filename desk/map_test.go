package desk

import (
	"math"
	"testing"
)

func testSetup() ([]Display, []Display) {
	mac := []Display{
		{ID: "internal", Primary: true, W: 1440, H: 900, Scale: 200},
		{ID: "HDMI", X: 1440, Y: -260, W: 1920, H: 1080, Scale: 100},
	}
	windows := []Display{
		{ID: "primary", Primary: true, W: 3840, H: 2160, Scale: 150},
		{ID: "portrait", X: -1080, Y: -720, W: 1080, H: 1920, Scale: 125},
	}
	return mac, windows
}

func TestDisplayValidation(t *testing.T) {
	a, b := testSetup()
	if !Valid(a) || !Valid(b) {
		t.Fatal("rejected real monitor sizes")
	}
	for i, ds := range [][]Display{nil, {}, {{W: 0, H: 80}}, {{W: 80, H: -1}}, {{W: 20000000, H: 10}}, {{W: 1920, H: 1080, X: -9000000}}, make([]Display, 65)} {
		if Valid(ds) {
			t.Errorf("accepted invalid fixture %d", i)
		}
	}
}

func TestOutsideMonitorSelection(t *testing.T) {
	a, b := testSetup()
	if outer(a, true).ID != "HDMI" || outer(a, false).ID != "internal" ||
		outer(b, true).ID != "primary" || outer(b, false).ID != "portrait" {
		t.Fatal("selected a local seam")
	}
	mirror := a[0]
	mirror.ID = "mirror"
	mirror.Primary = false
	for _, order := range [][]Display{{a[0], mirror}, {mirror, a[0]}} {
		for _, right := range []bool{false, true} {
			if !outer(order, right).Primary {
				t.Fatal("mirrored display displaced primary")
			}
		}
	}
	stacked := []Display{a[1], a[1]}
	stacked[1].ID = "A"
	stacked[1].Y -= stacked[1].H
	if outer(stacked, true).ID != "A" {
		t.Fatal("edge tie changed with enumeration order")
	}
	// Disconnect the external display. The internal display becomes the outer edge.
	if outer(a[:1], true).ID != "internal" {
		t.Fatal("stale HDMI edge")
	}
}

func TestHalfOpenBoundsAndGaps(t *testing.T) {
	_, b := testSetup()
	d := b[1]
	for _, pt := range []struct {
		x, y    int
		allowed bool
	}{
		{-1080, -720, true}, {-1, 1199, true}, {-1081, -720, false}, {0, -720, false}, {-1, 1200, false}, {-100, -721, false},
	} {
		if got := inside(d, pt.x, pt.y); got != pt.allowed {
			t.Errorf("inside(%d,%d)=%v", pt.x, pt.y, got)
		}
	}
	if x, y := move(b, -2, 30, 4, 2); x != 2 || y != 32 {
		t.Errorf("missed local seam, got %d,%d", x, y)
	}
	if x, y := move(b, -2, -30, 4, 2); x != -1 || y != -28 {
		t.Errorf("entered a desktop gap at %d,%d", x, y)
	}
	if x, y := move(b, 1, 1, -5000, -5000); x != 0 || y != 0 {
		t.Errorf("negative overflow ended at %d,%d", x, y)
	}
	for _, badY := range []int{d.Y - 1, d.Y + d.H} {
		if crossing(d, false, d.X, badY, -1) {
			t.Errorf("bad segment at y=%d", badY)
		}
	}
	if crossing(d, true, side(d, true), 0, -1) || crossing(d, false, d.X, 0, 0) {
		t.Fatal("backward or stationary entry")
	}
}

func TestLandingCoordinateAccuracy(t *testing.T) {
	a, b := testSetup()
	displays := append(a, b...)
	for _, from := range displays {
		for _, to := range displays {
			for _, right := range []bool{true, false} {
				for row := -1; row <= from.H; row++ {
					x, y := landing(from, to, from.Y+row, right)
					fraction := float64(max(0, min(row, from.H-1))) / float64(from.H-1)
					expected := float64(to.Y) + fraction*float64(to.H-1)
					if !inside(to, x, y) || math.Abs(float64(y)-expected) > 0.500001 || math.Abs(float64(x-side(to, right))) != 2 {
						t.Fatalf("%s to %s, row %d landed at %d,%d, expected y %.2f", from.ID, to.ID, row, x, y, expected)
					}
				}
			}
		}
	}
}

func TestHorizontalSweepStopsAtGap(t *testing.T) {
	for _, gap := range []int{0, 1} {
		displays := []Display{
			{ID: "internal", W: 200, H: 300, Primary: true},
			{ID: "HDMI", X: 200 + gap, W: 200, H: 300},
			{ID: "third", X: 400 + gap, W: 200, H: 300},
		}
		for _, delta := range []int{450, 1000} {
			x, y := move(displays, 5, 50, delta, 0)
			if gap != 0 && x != 199 || gap == 0 && x != min(599, 5+delta) || y != 50 {
				t.Fatal("right", gap, delta, x, y)
			}
			x, y = move(displays, 595, 50, -delta, 0)
			if gap != 0 && x != 201 || gap == 0 && x != max(0, 595-delta) || y != 50 {
				t.Fatal("left", gap, delta, x, y)
			}
		}
	}
}
