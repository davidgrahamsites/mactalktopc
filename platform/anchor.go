package platform

// motion runs on the Mac event tap. Save the crossing point once. Subsequent
// absolute positions can be clamped, displaced or unchanged. Only the native
// signed deltas drive the other desktop. The corrective warp posts no event.
func (s *senderState) motion(e Event, handle func(Event) bool) bool {
	held := s.hold.Load()
	pos := pointerPosition{float64(e.X), float64(e.Y)}
	if held == nil {
		// set(true) runs synchronously during the crossing callback.
		s.point = pos
		used := handle(e)
		s.point = pointerPosition{}
		held = s.hold.Load()
		if held == nil {
			return used
		}
	} else {
		if pos != held.anchor && !s.restore(held) {
			if s.hold.Load() == held {
				handle(Event{Kind: "hold-failed"})
			}
			return true
		}
		if !held.returning.Load() && s.hold.Load() == held && (e.DX != 0 || e.DY != 0) {
			handle(e)
		}
		return true
	}
	// Place the cursor even if the OS has not committed the crossing event.
	if !s.restore(held) && s.hold.Load() == held {
		handle(Event{Kind: "hold-failed"})
	}
	return true
}

func (s *senderState) restore(h *pointerHold) bool {
	s.positionMu.Lock()
	defer s.positionMu.Unlock()
	if s.hold.Load() != h || h.returning.Load() {
		return true
	}
	return s.pin != nil && s.pin(h.anchor)
}

// Only a verified boundary reply may queue a landing while we are the source.
// Once the landing begins, no queued correction can undo it.
func (s *senderState) beginReturn(h *pointerHold) bool {
	s.positionMu.Lock()
	defer s.positionMu.Unlock()
	if s.hold.Load() != h {
		return false
	}
	return h == nil || h.returning.CompareAndSwap(false, true)
}
