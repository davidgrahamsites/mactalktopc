package platform

import (
	"errors"
	"testing"
	"time"
)

func TestWindowsPixelsAndSignedMotion(t *testing.T) {
	const base = -3840
	for _, size := range []int{1, 1366, 2560, 7680, 32769, 49000, 65536} {
		for index := 0; index < size; index++ {
			tick, ok := normalizePixel(base+index, base, size)
			if !ok || tick < 0 || tick > 65535 || int(tick)*size/65536 != index {
				t.Fatalf("wrong pixel %d on width %d", index, size)
			}
		}
	}
	if _, ok := normalizePixel(0, base, 65537); ok {
		t.Fatal("accepted unrepresentable desktop")
	}
	// A consumed right-edge step keeps the source one unit inside.
	for _, tc := range []struct{ x, dx int }{{-1, 1}, {-1, 1}, {-3, -1}, {11, 13}} {
		move := windowsMove(tc.x, -8, -2, 12)
		if move.DX != tc.dx || move.DY != -20 {
			t.Fatal("lost motion at negative screen edge")
		}
	}
}

func TestHoldChangesOnlyOnTransitions(t *testing.T) {
	s := senderState{wake: make(chan struct{}, 1)}
	if s.set(false) || !s.set(true) {
		t.Fatal("bad initial hold")
	}
	first := s.hold.Load()
	if first == nil || s.set(true) || first != s.hold.Load() {
		t.Fatal("repeated hold changed owner")
	}
	first.returning.Store(true)
	if s.set(true) || !s.hold.Load().returning.Load() {
		t.Fatal("repeated hold canceled landing")
	}
	if !s.set(false) || s.set(false) || s.hold.Load() != nil {
		t.Fatal("hold was not released once")
	}
	if !s.set(true) || first == s.hold.Load() || s.hold.Load().returning.Load() {
		t.Fatal("reused old hold")
	}
}

func TestSourceDrift(t *testing.T) {
	for _, behavior := range []string{"drift", "read failure", "return", "cancel", "new trip"} {
		t.Run(behavior, func(t *testing.T) {
			s := senderState{wake: make(chan struct{}, 1)}
			s.set(true)
			done := make(chan struct{})
			reads, stops := 0, 0
			read := func() (pointerPosition, bool) {
				reads++
				if reads == 1 {
					return pointerPosition{-435.5, 69}, true
				}
				switch behavior {
				case "return":
					s.hold.Load().returning.Store(true)
				case "cancel":
					s.set(false)
				case "new trip":
					s.set(false)
					s.set(true)
				}
				if reads == 2 {
					close(done)
				}
				return pointerPosition{-435.25, 69}, behavior != "read failure"
			}
			finished := make(chan struct{})
			go func() {
				defer close(finished)
				s.watch(done, read, func() { stops++ })
			}()
			select {
			case <-finished:
			case <-time.After(time.Second):
				t.Fatal("observer did not stop")
			}
			want := 0
			if behavior == "drift" || behavior == "read failure" {
				want = 1
			}
			if stops != want {
				t.Errorf("stopped %d times, want %d", stops, want)
			}
		})
	}
}

func TestVerifiedMove(t *testing.T) {
	target := Event{Kind: "move", X: -42, Y: 271}
	match := pointerPosition{-42, 271}
	miss := pointerPosition{-41, 271}
	for _, tc := range []struct {
		name      string
		positions []pointerPosition
		err       error
		success   bool
	}{
		{"late", []pointerPosition{miss, match, match}, nil, true},
		{"clipped", []pointerPosition{miss}, nil, false},
		{"brief match", []pointerPosition{match, miss}, nil, false},
		{"read failure", nil, nil, false},
		{"injection refused", []pointerPosition{match}, errors.New("denied"), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			posts, reads := 0, 0
			err := confirmMove(target, func(e Event) error {
				posts++
				if e != target {
					t.Fatal("altered target")
				}
				return tc.err
			}, func() (pointerPosition, bool) {
				reads++
				if len(tc.positions) == 0 {
					return pointerPosition{}, false
				}
				return tc.positions[min(reads, len(tc.positions))-1], true
			})
			if posts != 1 || (err == nil) != tc.success || tc.err != nil && reads > 0 {
				t.Fatalf("posted %d times, read %d, error %v", posts, reads, err)
			}
		})
	}
}

func TestInvalidRecoveryNeverTouchesDesktop(t *testing.T) {
	for _, e := range []Event{{Kind: "key", Key: -1}, {Kind: "button", Button: 4}, {Kind: "move"}, {Kind: "key", Key: 4, Down: true}} {
		if Released(e) {
			t.Errorf("confirmed invalid recovery event %+v", e)
		}
	}
	if InjectVerified(Event{Kind: "button", Button: 1, Down: true}) == nil {
		t.Fatal("non-move passed verification")
	}
}
