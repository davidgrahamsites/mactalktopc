package app

import (
	"edges/desk"
	"edges/platform"
	"errors"
	"slices"
	"time"
)

const (
	edgeMode    = "edge"
	localMode   = "local"
	screensMode = "screens"
)

type pointerSession struct {
	peerGrant, screenGrant uint64
	failed                 []desk.Event
	inject                 *desk.Injector
	neutral                func() bool
	released               func(desk.Event) bool
	screens                targetSession
	lastClick              clickReceipt
}

func (s *Session) bindPointer(apply, verify func(desk.Event) error, forward func(bool), neutral func() bool) {
	s.pointer.neutral = neutral
	s.pointer.released = platform.Released
	i := desk.NewVerifiedInjector(apply, verify, func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.stop("Input unavailable. Check desktop permissions.")
	}, func(failed []desk.Event) {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.pointer.failed = append(s.pointer.failed, failed...)
		s.view.Recovery = true
		s.stop("Recovery required. Unlock this computer and release all keys and mouse buttons.")
	})
	s.pointer.inject = i
	s.Desk.Reset = i.Reset
	s.Desk.Apply = i.Push
	s.Desk.Forward = forward
	s.Desk.Fail = func() { s.stop("Could not verify the pointer position. Local control restored.") }
	s.Desk.Verify = func(e desk.Event, done func(bool)) bool {
		return i.Verify(e, func(ok bool) {
			s.mu.Lock()
			defer s.mu.Unlock()
			done(ok)
		})
	}
}

func (s *Session) grant() uint64 {
	if s.view.PointerMode == screensMode {
		return s.pointer.screenGrant
	}
	if s.view.PointerMode == edgeMode {
		return s.Desk.Grant
	}
	return 0
}

func (s *Session) disarm() {
	s.Desk.Stop()
	s.pointer.screenGrant = 0
	s.pointer.screens = targetSession{}
}

func (s *Session) changeMode(v string) error {
	if v != edgeMode && v != localMode && v != screensMode {
		return errors.New("unknown pointer mode")
	}
	if v == s.view.PointerMode {
		return nil
	}
	s.disarm()
	s.view.PointerMode = v
	s.view.Notice = ""
	if v == localMode {
		s.view.Notice = "Local only. Each computer controls its own desktop."
	}
	s.publish()
	return nil
}

func (s *Session) arm() error {
	if !s.view.Online || !s.view.Ready || !desk.Valid(s.Desk.Here) || !desk.Valid(s.Desk.There) {
		return errors.New("check connection, screens and input permissions")
	}
	if s.view.Recovery {
		return errors.New("release all keys and buttons before allowing control")
	}
	if !s.view.PointerCapable {
		return errors.New("update Glidepair on both computers first")
	}
	if s.view.PointerMode == localMode {
		return errors.New("choose Edge switching or Screens first")
	}
	if s.grant() != 0 {
		return nil
	}
	s.Desk.Home()
	s.epoch++
	if s.view.PointerMode == screensMode {
		s.pointer.screenGrant = s.epoch
	} else {
		s.Desk.Grant = s.epoch
	}
	s.view.Notice = ""
	s.publish()
	return nil
}

// The Mac owns orientation. No layout or mode change is allowed to turn
// a previous input grant into a different kind of permission.
func (s *Session) peerPointer(m message) {
	oldGrant, oldMode := s.pointer.peerGrant, s.view.PeerMode
	compatible := m.PointerMode == edgeMode || m.PointerMode == localMode || m.PointerMode == screensMode
	changed := len(s.Desk.There) > 0 && !slices.Equal(s.Desk.There, m.Displays) || !s.view.Mac && s.Desk.Left != m.Left
	if !s.view.Mac {
		s.Desk.Left = m.Left
	}
	s.Desk.There = m.Displays
	s.view.PointerCapable = compatible
	s.view.PeerMode = m.PointerMode
	if !compatible || m.PointerMode == localMode {
		m.Grant = 0
	}
	s.pointer.peerGrant = m.Grant
	wasPaired := oldGrant != 0 && oldMode == s.view.PointerMode && s.grant() != 0
	lost := wasPaired && (oldGrant != m.Grant || oldMode != m.PointerMode)
	if m.PointerMode != edgeMode {
		s.Desk.Remote = 0
	} else {
		s.Desk.Remote = m.Grant
	}
	if m.Share != s.watch {
		if s.watch != 0 && s.pointer.screenGrant != 0 {
			lost = true
		}
		s.frame = nil
		s.buffer = nil
		s.watch = m.Share
		s.pointer.screens.received = frameStamp{}
	}
	if changed {
		s.stop("Layout changed. Check the displays.")
	} else if lost || !compatible && s.grant() != 0 {
		s.view.Notice = "Control is off. Allow control on both computers to start again."
		if s.clickPending() {
			s.view.Notice = clickUnconfirmed
		}
		s.disarm()
		s.publish()
	}
}

func (s *Session) physical(e platform.Event) bool {
	if e.Kind == "hold-failed" {
		if s.Desk.Origin() {
			s.stop("Could not hold the pointer at this edge. Control is local. Check input access and allow control again.")
		}
		return true
	}
	if e.Kind == "key" && e.Key == 41 && e.Down && (s.sharing != 0 || s.watch != 0 || s.grant() != 0 || s.Desk.Mode != "local") {
		s.stop("Stopped locally.")
		s.send(message{T: "halt"})
		return true
	}
	if s.pointer.screens.executing && (e.Kind != "move" || e.DX != 0 || e.DY != 0) {
		s.stop("Local control restored.")
	}
	used, stop := s.Desk.Physical(e)
	if stop {
		s.stop("Local control restored.")
	}
	return used
}

func (s *Session) pointerClock() {
	// Do not wait for the slower network heartbeat to cancel a transition.
	ticker := time.NewTicker(20 * time.Millisecond)
	defer ticker.Stop()
	for range ticker.C {
		s.mu.Lock()
		if s.closing {
			s.mu.Unlock()
			return
		}
		if s.Desk.Expired(time.Now()) || s.pointer.screens.expired() {
			s.stop("The pointer did not arrive in time. Local control restored.")
		}
		s.mu.Unlock()
	}
}

// A newer failed release must not be cleared by an earlier check.
// Sample the operating system outside the session lock.
func (s *Session) checkRecovery(ready bool) {
	if !ready {
		return
	}
	s.mu.Lock()
	failed := slices.Clone(s.pointer.failed)
	s.mu.Unlock()
	if len(failed) == 0 || !s.pointer.neutral() {
		return
	}
	for _, up := range failed {
		if !s.pointer.released(up) {
			return
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.view.Recovery && slices.Equal(failed, s.pointer.failed) {
		s.pointer.failed = nil
		s.view.Recovery = false
		s.view.Notice = "Input released. Allow control again when ready."
	}
}
