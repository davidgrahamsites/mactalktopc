package platform

import (
	"testing"
	"time"
)

// No desktop access. Model a session tap where the OS position already
// changed before delivery, as well as a stream clamped at the screen edge.
func TestHoldRelativeMotionAtFixedPoint(t *testing.T) {
	for _, x := range []int{0, -1600, 1311} {
		point := pointerPosition{float64(x), 405}
		os := point
		corrections := 0
		s := senderState{wake: make(chan struct{}, 1), pin: func(p pointerPosition) bool {
			corrections++
			if p != point {
				t.Fatalf("anchor moved: %v", p)
			}
			os = p
			return true
		}}
		var dx, dy int
		handle := func(e Event) bool {
			if e.Kind != "move" {
				t.Fatal(e)
			}
			if s.hold.Load() == nil {
				s.set(true)
				return true
			}
			dx += e.DX
			dy += e.DY
			return true
		}
		s.motion(Event{Kind: "move", X: x, Y: 405, DX: -1}, handle)
		first := s.hold.Load()
		for _, d := range []int{-2100, 1330, 650, -120, 120, 119} {
			os = pointerPosition{float64(x + max(d, 0)), 406}
			if !s.motion(Event{Kind: "move", X: int(os.x), Y: int(os.y), DX: d, DY: 1}, handle) || os != point || s.hold.Load() != first {
				t.Fatal("lost hold on reversal", d, os)
			}
		}
		if dx != -1 || dy != 6 || corrections < 1 {
			t.Fatal(dx, dy, corrections)
		}
		if !s.beginReturn(first) {
			t.Fatal("no verified return")
		}
		os = pointerPosition{2, 500}
		s.motion(Event{Kind: "move", X: 2, Y: 500, DX: 1}, func(Event) bool { t.Fatal("delivered movement during verified return"); return true })
		if os.x != 2 || os.y != 500 {
			t.Fatal("pinned over verified landing")
		}
		s.set(false)
		if s.motion(Event{Kind: "move", X: 12, Y: 500, DX: 10}, func(Event) bool { return false }) {
			t.Fatal("local motion consumed")
		}
		s.set(true)
		if s.beginReturn(first) {
			t.Fatal("previous hold changed next crossing")
		}
		s.set(false)
	}
}

func TestPinFailureReleasesSource(t *testing.T) {
	stops, moves := 0, 0
	s := senderState{wake: make(chan struct{}, 1), pin: func(pointerPosition) bool { return false }}
	handle := func(e Event) bool {
		if e.Kind == "hold-failed" {
			s.set(false)
			stops++
			return false
		}
		moves++
		s.set(true)
		return true
	}
	if !s.motion(Event{Kind: "move", DX: -1}, handle) || stops != 1 || moves != 1 || s.hold.Load() != nil {
		t.Fatal("did not fail locally")
	}
}

func TestObserveDriftWhilePinned(t *testing.T) {
	for _, refused := range []bool{false, true} {
		done := make(chan struct{})
		moved := true
		corrected := 0
		s := senderState{wake: make(chan struct{}, 1), pin: func(p pointerPosition) bool {
			if p != (pointerPosition{20, 30}) {
				t.Fatal("wrong correction")
			}
			corrected++
			if !refused {
				moved = false
			}
			return true
		}}
		s.point = pointerPosition{20, 30}
		s.set(true)

		reads, stops := 0, 0
		s.watch(done, func() (pointerPosition, bool) {
			reads++
			if reads > 8 {
				t.Fatal("observer did not finish")
			}
			if moved {
				return pointerPosition{22, 30}, true
			}
			if reads >= 3 {
				close(done)
			}
			return pointerPosition{20, 30}, true
		}, func() { stops++; close(done) })
		if (stops != 0) != refused || corrected == 0 || corrected > 3 {
			t.Fatal("unexpected stop or correction count", stops, corrected)
		}
	}
}

func TestTransientMotionDuringCorrection(t *testing.T) {
	done := make(chan struct{})
	count := 0
	s := senderState{wake: make(chan struct{}, 1), pin: func(pointerPosition) bool { count++; return true }}
	s.set(true)
	calls := 0
	s.watch(done, func() (pointerPosition, bool) {
		calls++
		if calls < 3 {
			return pointerPosition{2, 1}, true
		}
		close(done)
		return pointerPosition{}, true
	}, func() { t.Fatal("a transient position canceled the trip") })
	if count != 1 {
		t.Fatal("unexpected correction count", count)
	}
}

func TestReturnWaitsForLastCorrection(t *testing.T) {
	started, resume, finished := make(chan struct{}), make(chan struct{}), make(chan bool, 1)
	s := senderState{wake: make(chan struct{}, 1), pin: func(pointerPosition) bool {
		close(started)
		<-resume
		return true
	}}
	s.set(true)
	h := s.hold.Load()
	go s.restore(h)
	<-started
	go func() { finished <- s.beginReturn(h) }()
	select {
	case <-finished:
		t.Fatal("landing raced a correction")
	case <-time.After(5 * time.Millisecond):
	}
	close(resume)
	if !<-finished || !s.restore(h) {
		t.Fatal("return lost")
	}
	s.set(false)
	s.set(true)
	if !s.restore(h) {
		t.Fatal("stale correction escaped")
	}
	s.set(false)
}
