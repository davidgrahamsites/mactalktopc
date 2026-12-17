package desk

import "sync/atomic"

type queued struct {
	epoch    uint64
	e        Event
	done     func(bool)
	canClick func() bool
}

type Injector struct {
	epoch         atomic.Uint64
	queue         chan queued
	reset         chan struct{}
	apply, verify func(Event) error
	failure       func()
	releaseFailed func([]Event)
}

func NewInjector(apply func(Event) error, failure func()) *Injector {
	return NewVerifiedInjector(apply, apply, failure, func([]Event) { failure() })
}

// NewVerifiedInjector serializes normal events, verified landings and one-shot
// clicks. The worker never runs on an OS hook or owns the session lock.
func NewVerifiedInjector(apply, verify func(Event) error, failure func(), releaseFailed func([]Event)) *Injector {
	i := &Injector{queue: make(chan queued, 256), reset: make(chan struct{}, 1),
		apply: apply, verify: verify, failure: failure, releaseFailed: releaseFailed}
	go i.run()
	return i
}

func (i *Injector) enqueue(q queued) bool {
	q.epoch = i.epoch.Load()
	select {
	case i.queue <- q:
		return true
	default:
		return false
	}
}

func (i *Injector) Push(e Event) bool { return i.enqueue(queued{e: e}) }
func (i *Injector) Verify(e Event, done func(bool)) bool {
	return e.Kind == "move" && done != nil && i.enqueue(queued{e: e, done: done})
}
func (i *Injector) Click(e Event, done func(bool)) bool {
	return i.ClickIf(e, func() bool { return true }, done)
}

// Check before moving and again immediately before pressing. A reset can
// cancel a queued or verifying click but never suppress its release.
func (i *Injector) ClickIf(e Event, allowed func() bool, done func(bool)) bool {
	return e.Kind == "move" && allowed != nil && done != nil && i.enqueue(queued{e: e, done: done, canClick: allowed})
}

func (i *Injector) Reset() {
	i.epoch.Add(1)
	select {
	case i.reset <- struct{}{}:
	default:
	}
}

// Do not silently forget a held button or key when the desktop refuses a
// release. Recovery requires a neutral desktop, never a replay of old input.
func (i *Injector) release(keys map[int]bool) {
	var failed []Event
	for id := range keys {
		up := Event{Kind: "key", Key: id}
		if id < 0 {
			up = Event{Kind: "button", Button: -id}
		}
		if i.apply(up) != nil {
			failed = append(failed, up)
		}
	}
	if len(failed) > 0 {
		i.releaseFailed(failed)
	}
}

func (i *Injector) run() {
	var keys map[int]bool
	var epoch uint64
	reset := func() {
		if epoch != i.epoch.Load() {
			i.release(keys)
			keys = nil
			epoch = i.epoch.Load()
		}
	}
	for {
		select {
		case <-i.reset:
			reset()
		case q := <-i.queue:
			reset()
			if q.epoch != i.epoch.Load() {
				continue
			}
			if q.done != nil {
				ok := (q.canClick == nil || q.canClick()) && q.epoch == i.epoch.Load() && i.verify(q.e) == nil
				if ok && q.canClick != nil {
					ok = q.canClick()
				}
				if q.epoch != i.epoch.Load() {
					continue
				}
				if ok && q.canClick != nil {
					down := Event{Kind: "button", Button: 1, Down: true}
					ok = i.apply(down) == nil
					// Even a failed call can leave the outcome uncertain.
					up := Event{Kind: "button", Button: 1}
					if i.apply(up) != nil {
						ok = false
						i.releaseFailed([]Event{up})
					}
				}
				if q.epoch == i.epoch.Load() {
					q.done(ok)
				}
				continue
			}
			if i.apply(q.e) != nil {
				i.Reset()
				reset()
				i.failure()
				continue
			}
			keys = held(keys, q.e)
		}
	}
}
