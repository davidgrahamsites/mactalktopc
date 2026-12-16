package app

import (
	"crypto/rand"
	"encoding/hex"
	"path/filepath"
	"time"

	"edges/messages"
	"edges/state"
)

// send and receive transport callbacks never acquire a session lock from
// inside the file or history workers. A disconnect invalidates the old peer.
type mailbox struct {
	retry     func() error // worker only
	nextRetry time.Time
	hub       *messages.Hub
	work      chan func()
	done      chan struct{}
	active    string // guarded by Session.mu
}

func (s *Session) enableMessages() {
	h := messages.New(filepath.Join(filepath.Dir(s.receipts), "Messages"), s.inbox, s.view.Mac)
	m := &mailbox{hub: h, work: make(chan func(), 128), done: make(chan struct{})}
	s.mail = m
	c := s.Store.Get()
	if c.Pin != "" && c.ChatConfirmed {
		_ = h.Open(messages.Generation(s.view.Mac, c.ChatLocal, c.ChatRemote))
	}
	go func() {
		defer close(m.done)
		tick := time.NewTicker(350 * time.Millisecond)
		defer tick.Stop()
		for {
			select {
			case fn, ok := <-m.work:
				if !ok {
					h.Close(false)
					return
				}
				fn()
			case <-tick.C:
				if m.retry != nil && time.Now().After(m.nextRetry) {
					if m.retry() == nil {
						m.retry = nil
					}
					m.nextRetry = time.Now().Add(4 * time.Second)
				}
				h.Tick()
			}
		}
	}()
}
func (s *Session) unread() int {
	if s.mail == nil {
		return 0
	}
	return s.mail.hub.Unread()
}
func (s *Session) chatState(m *message) {
	if s.mail != nil {
		c := s.Store.Get()
		m.Messages, m.Echo = c.ChatLocal, c.ChatRemote
	}
}
func (s *Session) approveChat(c *state.Settings) {
	if c.Pin != s.peer.Pin {
		c.ShareText, c.ShareMedia = false, false
		s.view.Clipboard, s.view.ShareMedia = false, false
	}
	if s.mail != nil && (!messages.ValidID(c.ChatLocal) || c.Pin != s.peer.Pin) {
		var nonce [16]byte
		rand.Read(nonce[:])
		c.ChatLocal = hex.EncodeToString(nonce[:])
		c.ChatRemote = ""
		c.ChatConfirmed = false
	}
}
func (s *Session) forgetChat() error {
	s.view.Clipboard, s.view.ShareMedia = false, false
	s.resetClipboard()
	err := s.Store.Change(func(c *state.Settings) {
		c.ShareText, c.ShareMedia = false, false
		c.Pin = ""
		c.ChatLocal = ""
		c.ChatRemote = ""
		c.ChatConfirmed = false
	})
	if err == nil && s.mail != nil {
		s.mail.active = ""
		s.mail.work <- func() { s.mail.retry = nil; s.mail.hub.Close(true) }
	}
	return err
}
func (s *Session) agree(m message) bool {
	box := s.mail
	if box == nil {
		return true
	}
	if m.Messages == "" {
		if box.active != "" {
			return false
		}
		return box.submit(func() { box.hub.Offline("Update Glidepair on the other computer to use Messages.") })
	}
	if !messages.ValidID(m.Messages) || m.Echo != "" && !messages.ValidID(m.Echo) {
		return false
	}
	c := s.Store.Get()
	if c.ChatRemote != "" && m.Messages != c.ChatRemote || m.Echo != "" && m.Echo != c.ChatLocal {
		// A previous peer forgot this pairing. Neither old outbox may be replayed.
		s.view.Notice = "Pairing changed. Compare the new codes on both computers."
		_ = s.forgetChat()
		return false
	}
	confirmed := m.Echo == c.ChatLocal
	if c.ChatRemote == "" || confirmed && !c.ChatConfirmed {
		if s.Store.Change(func(v *state.Settings) {
			v.ChatRemote = m.Messages
			if confirmed {
				v.ChatConfirmed = true
			}
		}) != nil {
			return false
		}
		s.publish()
	}
	if confirmed && box.active == "" {
		gen := messages.Generation(s.view.Mac, c.ChatLocal, m.Messages)
		if gen == "" {
			return false
		}
		box.active = gen
		peer := s.peer
		return box.submit(func() {
			connect := func() error {
				return box.hub.Online(gen, func(f messages.Frame, bulk bool) bool {
					return peer.Send(message{T: "messages", Chat: &f}, bulk)
				})
			}
			if connect() != nil {
				box.retry = connect
				box.nextRetry = time.Now().Add(4 * time.Second)
			}
		})
	}
	return true
}
func (b *mailbox) submit(fn func()) bool {
	select {
	case b.work <- fn:
		return true
	default:
		return false
	}
}
func (s *Session) chat(f *messages.Frame) bool {
	b := s.mail
	if b == nil || b.active == "" || f == nil || b.active != f.Generation {
		return false
	}
	peer := s.peer
	return b.submit(func() {
		if b.retry != nil {
			return
		}
		if err := b.hub.Receive(*f); err != nil {
			peer.Close()
		}
	})
}
func (s *Session) endChat() {
	if box := s.mail; box != nil {
		box.active = ""
		box.work <- func() { box.retry = nil; box.hub.Offline("") }
	}
}
