package app

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"edges/clipmedia"
	"edges/link"
	"edges/platform"
	"edges/state"
)

type clipTicket struct {
	peer          *link.Peer
	local, remote uint64
}
type edit struct {
	offer  *clipmedia.Frame
	ticket clipTicket
	order  uint64
	text   string
}

// Each desktop approves only its current pinned peer. Store the decision,
// never the clipboard text. The other endpoint must independently opt in.
func (s *Session) changeClipboard(v string, media bool) error {
	if media && v == "on" && (!s.view.Clipboard || !s.view.CanMedia) {
		return errors.New("enable the clipboard and update both computers first")
	}
	if v != "off" && (v != "on" || !s.view.Online || !s.view.CanClipboard || s.peer == nil || s.Store.Get().Pin != s.peer.Pin) {
		return errors.New("update and connect both computers first")
	}
	on := v == "on"
	err := s.Store.Change(func(c *state.Settings) {
		if media {
			c.ShareMedia = on
		} else {
			c.ShareText = on
			if !on {
				c.ShareMedia = false
			}
		}
	})
	if err != nil && on {
		return errors.New("could not save clipboard preference")
	}
	s.clipLocal++
	s.clearClipboardOrder()
	if media {
		s.view.ShareMedia = on
	} else {
		s.view.Clipboard = on
		if !on {
			s.view.ShareMedia = false
		}
	}
	s.publish()
	if err != nil {
		return errors.New("sharing paused. Could not save this change for next launch")
	}
	return nil
}
func (s *Session) resetClipboard() {
	s.view.OtherClipboard = false
	s.view.CanClipboard = false
	s.view.OtherMedia, s.view.CanMedia = false, false
	s.clipRemote = 0
	s.clipLocal++
	s.clearClipboardOrder()
}
func (s *Session) clearClipboardOrder() {
	s.clipOrder = 0
	s.clearMediaStatus()
	for len(s.mediaIn) > 0 {
		select {
		case <-s.mediaIn:
		default:
		}
	}
	s.localCopy = false
	select {
	case <-s.copies:
	default:
	}
}
func (s *Session) clipLock(locked bool) {
	if s.clipLocked == locked {
		return
	}
	s.clipLocked = locked
	s.clipLocal++
	s.clearClipboardOrder()
	if s.view.Clipboard {
		s.publish()
	}
}
func (s *Session) clipState(m *message) {
	// Older one-way clients ignore this flag. They must never opt into sending
	// Windows clipboard content to a Mac without an explicit two-way grant.
	m.ClipBoth = true
	m.MediaCap = true
	if s.view.Clipboard && !s.clipLocked {
		m.ClipGrant = s.clipLocal
		m.MediaGrant = s.view.ShareMedia
	}
}
func (s *Session) clipTicket() clipTicket {
	if s.clipLocked || !s.view.Online || !s.view.CanClipboard || !s.view.Clipboard || !s.view.OtherClipboard || s.peer == nil {
		return clipTicket{}
	}
	return clipTicket{s.peer, s.clipLocal, s.clipRemote}
}
func validClip(v string) bool {
	return len(v) > 0 && len(v) <= 8192 && utf8.ValidString(v) && !strings.ContainsRune(v, 0)
}
func (s *Session) acceptClip(m message) bool {
	t := s.clipTicket()
	if t.peer == nil || t.local != m.ClipTarget || t.remote != m.ClipGrant || m.ClipOrder == 0 || m.ClipOrder >= 1<<62 {
		return true
	}
	if m.T == "clipmedia" {
		if !s.mediaAllowed(t) || m.Media == nil || m.ClipText != "" {
			return true
		}
		if m.Media.Op != "offer" {
			if m.ClipOrder == s.clipOrder {
				select {
				case s.mediaIn <- mediaPacket{t, m.ClipOrder, *m.Media}:
				default:
					// A window is 16 packets. Never stall the control reader.
					s.clipLocal++
					s.clearClipboardOrder()
					s.publish()
				}
			}
			return true
		}
		if !m.Media.ValidOffer() {
			return true
		}
	} else if !validClip(m.ClipText) || m.Media != nil {
		return true
	}
	// If both systems copy at the same logical time, both keep the Mac edit.
	// Delayed or duplicate frames cannot replace a newer local edit.
	if m.ClipOrder < s.clipOrder || m.ClipOrder == s.clipOrder && (!s.localCopy || s.view.Mac) {
		return true
	}
	s.clearMediaStatus()
	s.clipOrder = m.ClipOrder
	s.localCopy = false
	select {
	case <-s.copies:
	default:
	}
	s.copies <- edit{ticket: t, order: m.ClipOrder, text: m.ClipText, offer: m.Media}
	return true
}

type clipboard struct {
	media      *mediaWorker
	readMedia  func(int64) (platform.ClipboardItem, bool)
	writeMedia func(platform.ClipboardItem, int64) bool
	unlocked   func() bool
	version    func() int64
	read       func(int64) (string, bool)
	write      func(string, int64) bool
	ticket     clipTicket
	last       int64
}

func (s *Session) sample(c *clipboard) {
	s.mu.Lock()
	t := s.clipTicket()
	media := s.mediaAllowed(t)
	s.mu.Unlock()
	if t.peer == nil || !c.unlocked() {
		c.ticket = clipTicket{}
		return
	}
	n := c.version()
	if n < 0 {
		c.ticket = clipTicket{}
		return
	}
	if c.ticket != t || c.last == n {
		c.ticket = t
		c.last = n
		return
	}
	c.last = n
	if c.media != nil {
		c.media.changed(n)
		if media && c.readMedia != nil {
			if item, ok := c.readMedia(n); ok {
				if c.unlocked() && c.version() == n {
					c.media.offer(t, n, item)
				}
				return
			}
		}
	}
	// Each native reader excludes items tagged by the opposite writer.
	v, ok := c.read(n)
	if !ok || !validClip(v) || !c.unlocked() || c.version() != n {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.clipTicket() == t {
		s.clearMediaStatus()
		s.clipOrder++
		s.localCopy = true
		s.send(message{T: "clipboard", ClipText: v, ClipGrant: t.local, ClipTarget: t.remote, ClipOrder: s.clipOrder})
	}
}
func (s *Session) currentCopy(e edit) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return e.ticket.peer != nil && s.clipTicket() == e.ticket && s.clipOrder == e.order && !s.localCopy
}
func (s *Session) applyCopy(c *clipboard, e edit) {
	if !s.currentCopy(e) || !c.unlocked() {
		return
	}
	n := c.version()
	if n < 0 {
		return
	}
	// A local copy since the last poll takes priority over queued data.
	if c.ticket == e.ticket && n != c.last {
		s.sample(c)
		return
	}
	if !c.unlocked() || !s.currentCopy(e) {
		return
	}
	if c.media != nil {
		c.media.transfer.Reset()
	}
	if e.offer != nil {
		if c.media != nil {
			c.ticket, c.last = e.ticket, n
			c.media.start(c, e, n)
		}
		return
	}
	if !c.write(e.text, n) {
		s.mu.Lock()
		if s.clipTicket() == e.ticket {
			s.view.Notice = "Clipboard changed or busy. Copy again."
		}
		s.mu.Unlock()
		return
	}
	// Consume the origin marker immediately, including during rapid copying.
	// If a local app already made a newer copy, the sampler sends that edit.
	c.ticket = e.ticket
	c.last = n
	s.sample(c)
}
func (s *Session) ClipboardLoop() {
	c := &clipboard{unlocked: platform.Unlocked, version: platform.ClipboardVersion, read: platform.ClipboardText, write: platform.SetClipboardText}
	c.readMedia, c.writeMedia = platform.ClipboardMedia, platform.SetClipboardMedia
	c.media = newMediaWorker(s, clipboardCache())
	tick := time.NewTicker(75 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-tick.C:
			s.sample(c)
			c.media.poll(c)
		case p := <-s.mediaIn:
			c.media.receive(c, p)
		case e := <-s.copies:
			s.applyCopy(c, e)
		}
	}
}
