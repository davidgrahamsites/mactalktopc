package desk

import "sync/atomic"

type queued struct {
	epoch uint64
	e     Event
}
type Injector struct {
	epoch atomic.Uint64
	queue chan queued
	reset chan struct{}
}

func NewInjector(apply func(Event) error, failure func()) *Injector {
	i := &Injector{queue: make(chan queued, 256), reset: make(chan struct{}, 1)}
	go i.run(apply, failure)
	return i
}
func (i *Injector) Push(e Event) bool {
	select {
	case i.queue <- queued{i.epoch.Load(), e}:
		return true
	default:
		return false
	}
}
func (i *Injector) Reset() {
	i.epoch.Add(1)
	select {
	case i.reset <- struct{}{}:
	default:
	}
}
func (i *Injector) run(apply func(Event) error, failure func()) {
	var keys map[int]bool
	var epoch uint64
	release := func() {
		for id := range keys {
			if id < 0 {
				apply(Event{Kind: "button", Button: -id})
			} else {
				apply(Event{Kind: "key", Key: id})
			}
		}
		keys = nil
	}
	for {
		select {
		case <-i.reset:
			if epoch != i.epoch.Load() {
				release()
				epoch = i.epoch.Load()
			}
		case q := <-i.queue:
			if q.epoch != i.epoch.Load() {
				continue
			}
			if epoch != q.epoch {
				release()
				epoch = q.epoch
			}
			if q.epoch != i.epoch.Load() {
				continue
			}
			if err := apply(q.e); err != nil {
				release()
				failure()
				continue
			}
			keys = held(keys, q.e)
		}
	}
}
