package app

import (
	"edges/exchange"
	"edges/link"
	"edges/platform"
	"errors"
	"os"
	"time"
)

func (s *Session) offer(it *exchange.Item) error {
	if !s.view.Online || !it.Valid() {
		return errors.New("check the connection, file name or size")
	}
	if s.outgoing != nil {
		return errors.New("finish the current offer first")
	}
	s.outgoing = it
	s.view.Notice = "Waiting for acceptance"
	s.send(message{T: "offer", Offer: &it.Offer})
	return nil
}
func (s *Session) decide(id string, accept bool) error {
	it := s.incoming
	if it == nil || it.ID != id || it.Accepted {
		return errors.New("offer expired")
	}
	if !accept || exchange.Reserve(s.receipts, it.Offer) != nil {
		s.send(message{T: "declined", ID: id})
		s.incoming = nil
		s.view.Notice = "Offer declined"
		return nil
	}
	it.Accepted = true
	s.view.Notice = "Receiving " + it.Name
	s.send(message{T: "accepted", ID: id})
	return nil
}
func (s *Session) transfer(m message) bool {
	switch m.T {
	case "refresh":
		s.publish()
	case "offer":
		if m.Offer == nil || !m.Offer.Valid() {
			return false
		}
		if s.incoming != nil {
			s.send(message{T: "declined", ID: m.Offer.ID})
			return true
		}
		s.incoming = &exchange.Item{Offer: *m.Offer}
	case "accepted":
		it := s.outgoing
		if it == nil || it.ID != m.ID || it.Accepted {
			return false
		}
		it.Accepted = true
		s.view.Notice = "Sending " + it.Name
		go chunks(s.peer, message{T: "data", ID: it.ID}, it.Data, nil)
	case "declined", "received":
		if it := s.outgoing; it != nil && it.ID == m.ID {
			s.view.Notice = "Item declined or could not be saved"
			if m.T == "received" {
				s.view.Notice = "Received on the other computer"
			}
			s.outgoing = nil
		}
	case "data":
		it := s.incoming
		if it == nil || !it.Accepted || it.ID != m.ID || len(it.Data)+len(m.Data) > it.Size {
			return false
		}
		it.Data = append(it.Data, m.Data...)
		if m.Final {
			if len(it.Data) != it.Size {
				return false
			}
			s.incoming = nil
			go s.finish(s.peer, it)
		}
	default:
		return false
	}
	return true
}
func (s *Session) finish(p *link.Peer, it *exchange.Item) {
	var err error
	var note string
	switch it.Kind {
	case "file":
		var name string
		name, err = exchange.Save(s.inbox, it.Offer, it.Data)
		note = "Saved in Glidepair Inbox • " + name
	case "text":
		note = "Text received"
	case "action":
		note = it.Name
		if it.Name == "Open inbox" {
			if err = os.MkdirAll(s.inbox, 0700); err == nil {
				err = platform.Open(s.inbox)
			}
		} else {
			err = platform.Open(s.url)
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.peer != p {
		return
	}
	if err != nil {
		s.view.Notice = err.Error()
		s.send(message{T: "declined", ID: it.ID})
		return
	}
	if it.Kind == "text" {
		s.view.Text = string(it.Data)
	}
	s.view.Notice = note
	s.send(message{T: "received", ID: it.ID})
}
func chunks(p *link.Peer, m message, b []byte, active func() bool) {
	for {
		if active != nil && !active() {
			return
		}
		n := min(len(b), 16384)
		m.Data = b[:n]
		b = b[n:]
		m.Final = len(b) == 0
		if !p.Send(m, true) || m.Final {
			return
		}
		time.Sleep(2 * time.Millisecond)
	}
}
func (s *Session) capture(p *link.Peer, epoch uint64) {
	active := func() bool { s.mu.Lock(); defer s.mu.Unlock(); return s.peer == p && s.sharing == epoch }
	for active() {
		s.mu.Lock()
		grant, peerGrant := s.pointer.screenGrant, s.pointer.peerGrant
		s.mu.Unlock()
		b, e := platform.Capture()
		if e != nil || len(b) > 4<<20 || len(b) == 0 {
			s.mu.Lock()
			if s.peer == p && s.sharing == epoch {
				s.stop("Screen capture unavailable. Check screen recording permission.")
			}
			s.mu.Unlock()
			return
		}
		id := s.captured(epoch, grant, peerGrant, b)
		chunks(p, message{T: "frame", Share: epoch, Frame: id}, b, active)
		time.Sleep(90 * time.Millisecond)
	}
}
