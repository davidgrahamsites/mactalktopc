package desk

import (
	"errors"
	"testing"
	"time"
)

// A synthetic adapter pauses one operation so reset can invalidate the rest
// of its queue. All held input must be released before the next grant.
func TestInjectorDropsStaleEventsAndReleasesHeldInput(t *testing.T) {
	entered := make(chan struct{})
	resume := make(chan struct{})
	defer func() {
		select {
		case <-resume:
		default:
			close(resume)
		}
	}()
	events := make(chan Event, 16)
	failures := make(chan struct{}, 1)
	inj := NewInjector(func(e Event) error {
		if e.Kind == "move" && e.X == 50 {
			close(entered)
			<-resume
		}
		if e.Kind == "move" && e.X == 75 {
			return errors.New("synthetic failure")
		}
		events <- e
		return nil
	}, func() { failures <- struct{}{} })
	send := func(e Event) {
		t.Helper()
		if !inj.Push(e) {
			t.Fatal("fixture queue full")
		}
	}
	next := func() Event {
		t.Helper()
		select {
		case e := <-events:
			return e
		case <-time.After(3 * time.Second):
			t.Fatal("injection timeout")
			return Event{}
		}
	}
	key := Event{Kind: "key", Key: 224, Down: true}
	button := Event{Kind: "button", Button: 1, Down: true}
	send(key)
	send(button)
	if next() != key || next() != button {
		t.Fatal("unordered held inputs")
	}
	inFlight := Event{Kind: "move", X: 50}
	send(inFlight)
	select {
	case <-entered:
	case <-time.After(3 * time.Second):
		t.Fatal("fixture failed to pause")
	}
	send(Event{Kind: "move", X: 51})
	send(Event{Kind: "key", Key: 4, Down: true})
	inj.Reset()
	fresh := Event{Kind: "move", X: 85}
	send(fresh)
	close(resume)
	if next() != inFlight {
		t.Fatal("in-flight operation was reordered")
	}
	upKey, upButton := key, button
	upKey.Down, upButton.Down = false, false
	x, y := next(), next()
	if !((x == upKey && y == upButton) || (x == upButton && y == upKey)) || next() != fresh {
		t.Fatal("missing release, stale input or out-of-order restart")
	}
	send(key)
	if next() != key {
		t.Fatal("lost key after restart")
	}
	send(Event{Kind: "move", X: 75})
	select {
	case <-failures:
	case <-time.After(3 * time.Second):
		t.Fatal("missing failure signal")
	}
	if next() != upKey {
		t.Fatal("failure left modifier held")
	}
}
