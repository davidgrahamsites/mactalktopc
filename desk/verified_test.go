package desk

import (
	"errors"
	"sync"
	"testing"
	"time"
)

func TestCanceledClickNeverPresses(t *testing.T) {
	started, resume := make(chan struct{}), make(chan struct{})
	done := make(chan bool, 1)
	i := NewVerifiedInjector(func(e Event) error { t.Error("unexpected injection", e); return nil }, func(e Event) error {
		if e.X == 5 {
			close(started)
			<-resume
		}
		return nil
	}, func() { t.Error("failed") }, func([]Event) { t.Error("release") })
	if !i.Click(Event{Kind: "move", X: 5}, func(bool) { t.Error("stale callback") }) {
		t.Fatal("enqueue")
	}
	<-started
	i.Reset()
	close(resume)
	if !i.Verify(Event{Kind: "move", X: 6}, func(ok bool) { done <- ok }) {
		t.Fatal("verify")
	}
	select {
	case ok := <-done:
		if !ok {
			t.Fatal("verify")
		}
	case <-time.After(time.Second):
		t.Fatal("stalled")
	}
}

func TestClickAlwaysReleasesAndReportsFailure(t *testing.T) {
	for _, fail := range []bool{false, true} {
		var mu sync.Mutex
		var events []Event
		faults := make(chan []Event, 1)
		done := make(chan bool, 1)
		i := NewVerifiedInjector(func(e Event) error {
			mu.Lock()
			defer mu.Unlock()
			events = append(events, e)
			if !e.Down && fail {
				return errors.New("locked")
			}
			return nil
		}, func(Event) error { return nil }, func() { t.Error("unexpected") }, func(es []Event) { faults <- es })
		i.Click(Event{Kind: "move"}, func(ok bool) { done <- ok })
		select {
		case ok := <-done:
			if ok == fail {
				t.Fatal("wrong status")
			}
		case <-time.After(time.Second):
			t.Fatal("stalled")
		}
		mu.Lock()
		if len(events) != 2 || !events[0].Down || events[1].Down || events[0].Button != 1 || events[1].Button != 1 {
			t.Fatal(events)
		}
		mu.Unlock()
		if fail && len(faults) != 1 {
			t.Fatal("release failure lost")
		}
	}
}

func TestFailedHeldReleaseSurvivesReset(t *testing.T) {
	heldDown := make(chan struct{})
	faults := make(chan []Event, 1)
	i := NewVerifiedInjector(func(e Event) error {
		if e.Down {
			close(heldDown)
			return nil
		}
		return errors.New("locked")
	},
		func(Event) error { return nil }, func() { t.Error("unexpected") }, func(es []Event) { faults <- es })
	i.Push(Event{Kind: "key", Key: 224, Down: true})
	<-heldDown
	i.Reset()
	select {
	case es := <-faults:
		if len(es) != 1 || es[0].Key != 224 || es[0].Down {
			t.Fatal(es)
		}
	case <-time.After(time.Second):
		t.Fatal("unresolved release lost")
	}
}

func TestReleaseAfterInterruptedPress(t *testing.T) {
	for _, fail := range []bool{false, true} {
		done := make(chan Event, 1)
		var i *Injector
		i = NewVerifiedInjector(func(e Event) error {
			if e.Down {
				i.Reset()
				if fail {
					return errors.New("uncertain press")
				}
			} else {
				done <- e
			}
			return nil
		}, func(Event) error { return nil }, func() { t.Error("unexpected failure") }, func([]Event) { t.Error("release failed") })
		i.Click(Event{Kind: "move"}, func(bool) { t.Error("late completion") })
		select {
		case up := <-done:
			if up.Down || up.Kind != "button" || up.Button != 1 {
				t.Fatal(up)
			}
		case <-time.After(time.Second):
			t.Fatal("button not released")
		}
	}
}
