package platform

import (
	"errors"
	"sync/atomic"
	"time"
)

// A unique token lets the observer reject a sample from an earlier trip.
// Return to the source is the only allowed motion while it is still held.
type pointerHold struct {
	returning atomic.Bool
}

type senderState struct {
	hold atomic.Pointer[pointerHold]
	wake chan struct{}
}

var sender = senderState{wake: make(chan struct{}, 1)}

// SetForwarding is safe during a session transition. Never wait for the
// native event loop or sample a cursor while the session lock is held.
func SetForwarding(active bool) {
	if sender.set(active) {
		refreshForwarding()
	}
}

func (s *senderState) set(active bool) bool {
	if !active {
		return s.hold.Swap(nil) != nil
	}
	if s.hold.Load() != nil || !s.hold.CompareAndSwap(nil, &pointerHold{}) {
		return false
	}
	select {
	case s.wake <- struct{}{}:
	default:
	}
	return true
}

type pointerPosition struct{ x, y float64 }
type pointerRead func() (pointerPosition, bool)

// Run the sampler on a worker only while a pointer is away. Never move or
// clip the source to conceal drift. A failed read also returns control.
func (s *senderState) watch(done <-chan struct{}, read pointerRead, stop func()) {
	for {
		select {
		case <-done:
			return
		case <-s.wake:
		}
		held := s.hold.Load()
		if held == nil || held.returning.Load() {
			continue
		}
		start, ok := read()
		tick := time.NewTicker(12 * time.Millisecond)
		for ok && s.hold.Load() == held && !held.returning.Load() {
			select {
			case <-done:
				tick.Stop()
				return
			case <-tick.C:
			}
			if s.hold.Load() != held || held.returning.Load() {
				break
			}
			pos, valid := read()
			ok = valid && pos == start
		}
		tick.Stop()
		if !ok && !held.returning.Load() && s.hold.Load() == held {
			stop()
		}
	}
}

func watchSource(handle func(Event) bool) func() {
	done := make(chan struct{})
	go sender.watch(done, readPointer, func() { handle(Event{Kind: "stop"}) })
	return func() {
		close(done)
		SetForwarding(false)
	}
}

// InjectVerified runs on the destination worker, never in an input hook.
// One move only. Do not press buttons, retry injection or override a clip.
func InjectVerified(e Event) error {
	if e.Kind != "move" || !Ready() || !Unlocked() || !canLand(e) {
		return errors.New("Pointer destination unavailable.")
	}
	if held := sender.hold.Load(); held != nil {
		held.returning.Store(true)
	}
	return confirmMove(e, Inject, readPointer)
}

func confirmMove(e Event, inject func(Event) error, read pointerRead) error {
	if err := inject(e); err != nil {
		return err
	}
	want := pointerPosition{float64(e.X), float64(e.Y)}
	deadline := time.Now().Add(60 * time.Millisecond)
	matched := false
	for time.Now().Before(deadline) {
		got, ok := read()
		if !ok || !time.Now().Before(deadline) {
			break
		}
		if got == want && matched {
			return nil
		}
		matched = got == want
		time.Sleep(2 * time.Millisecond)
	}
	return errors.New("The pointer did not reach its requested position.")
}
