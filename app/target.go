package app

import (
	"crypto/rand"
	"crypto/sha256"
	"edges/desk"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"strconv"
	"strings"
	"time"
)

type clickRequest struct {
	Frame string
	X, Y  int
}
type frameStamp struct {
	id string
	at time.Time
}

func (f frameStamp) valid(id string) bool {
	return id != "" && f.id == id && time.Since(f.at) < 5*time.Second
}

type targetSession struct {
	issued, received frameStamp
	hash             [32]byte
	executing        bool
	request          clickRequest
	sent             time.Time
}

func (t *targetSession) expired() bool { return !t.sent.IsZero() && time.Since(t.sent) > 2*time.Second }

func (s *Session) screensReady() bool {
	return s.view.Online && s.view.Ready && !s.view.Recovery && s.view.PointerMode == screensMode &&
		s.view.PeerMode == screensMode && s.pointer.screenGrant != 0 && s.pointer.peerGrant != 0 && s.Desk.Mode == "local"
}

// Stamp only an image captured under the same grants. A changed image,
// permission, connection or share invalidates the previous click target.
func (s *Session) stamp(share, grant, peer uint64, h [32]byte) string {
	t := &s.pointer.screens
	if !s.screensReady() || share == 0 || share != s.sharing || s.watch != 0 || grant != s.pointer.screenGrant || peer != s.pointer.peerGrant {
		return ""
	}
	if t.issued.id == "" || t.hash != h {
		var nonce [16]byte
		rand.Read(nonce[:])
		t.hash = h
		t.issued.id = stampPrefix(peer) + hex.EncodeToString(nonce[:])
	}
	t.issued.at = time.Now()
	return t.issued.id
}

func (s *Session) captured(share, grant, peer uint64, data []byte) string {
	h := sha256.Sum256(data)
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.stamp(share, grant, peer, h)
}

func (s *Session) frameToken() string {
	t := &s.pointer.screens
	if s.screensReady() && s.watch != 0 && s.sharing == 0 && t.sent.IsZero() && t.received.valid(t.received.id) {
		return t.received.id
	}
	return ""
}

func (s *Session) point(dec *json.Decoder) error {
	// Reject the old stream of pointer, button and drag events.
	var r struct {
		Frame string
		X, Y  *int
	}
	dec.DisallowUnknownFields()
	if dec.Decode(&r) != nil || dec.Decode(&struct{}{}) != io.EOF || r.X == nil || r.Y == nil || *r.X < 0 || *r.X > 10000 || *r.Y < 0 || *r.Y > 10000 {
		return errors.New("select one point on the shared screen")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if r.Frame == "" || r.Frame != s.frameToken() {
		if s.screensReady() && s.watch != 0 && !s.clickPending() && strings.HasPrefix(r.Frame, stampPrefix(s.pointer.screenGrant)) {
			s.disarm()
			s.view.Notice = clickRefused
			s.publish()
		}
		return errors.New("screen changed or control is off. Check both approvals")
	}
	if s.peer == nil || !s.peer.Send(message{T: "target", Share: s.watch, Target: &clickRequest{r.Frame, *r.X, *r.Y}, TargetGrant: s.pointer.peerGrant, SourceGrant: s.pointer.screenGrant}, false) {
		s.disarm()
		s.view.Notice = clickUnconfirmed
		s.publish()
		return errors.New("the other computer is unavailable")
	}
	s.pointer.screens.sent = time.Now()
	s.pointer.screens.request = clickRequest{r.Frame, *r.X, *r.Y}
	s.view.Notice = "Waiting for the other computer to confirm one click."
	return nil
}

const (
	clickRefused     = "Click refused. No press was sent. Allow one click again on both computers."
	clickUnconfirmed = "Click unconfirmed. Check the other screen before trying again."
)

func stampPrefix(grant uint64) string { return strconv.FormatUint(grant, 16) + "-" }
func (s *Session) clickPending() bool { return !s.pointer.screens.sent.IsZero() }

type clickReceipt struct{ reply message }

func clickNotice(id string) string {
	switch id {
	case "ok":
		return "Click confirmed. The other computer accepted the press and release."
	case "refused":
		return clickRefused
	default:
		return clickUnconfirmed
	}
}

func (s *Session) clickResult(m message) {
	t := &s.pointer.screens
	if !s.screensReady() || !s.clickPending() || t.executing || s.watch == 0 || s.watch != m.Share || m.Target == nil || *m.Target != t.request || m.SourceGrant != s.pointer.screenGrant || m.TargetGrant != s.pointer.peerGrant {
		return
	}
	s.disarm()
	s.view.Notice = clickNotice(m.ID)
	s.publish()
}

// Retain one receipt in memory for this connection. Replays do not affect
// the next approvals. The reserved pair of grants admits only one target.
func (s *Session) finishClick(m message, id string) {
	reply := message{T: "target-result", ID: id, Share: m.Share, Target: m.Target, TargetGrant: m.TargetGrant, SourceGrant: m.SourceGrant}
	s.pointer.lastClick = clickReceipt{reply}
	s.disarm()
	s.send(reply)
	s.view.Notice = clickNotice(id)
	if id == "ok" {
		s.view.Notice = "One click applied. Screen control is off."
	}
	s.publish()
}

func (s *Session) receiveClick(m message) {
	t := &s.pointer.screens
	if m.Target == nil {
		return
	}
	prev := s.pointer.lastClick.reply
	if prev.Target != nil && prev.Share == m.Share && prev.TargetGrant == m.TargetGrant && prev.SourceGrant == m.SourceGrant && *prev.Target == *m.Target {
		s.send(prev)
		return
	}
	current := func() bool {
		return s.screensReady() && s.sharing != 0 && s.watch == 0 && m.Share == s.sharing &&
			m.TargetGrant == s.pointer.screenGrant && m.SourceGrant == s.pointer.peerGrant
	}
	if !current() || s.clickPending() {
		return
	}
	point, ok := desk.Target(s.Desk.Here, m.Target.X, m.Target.Y)
	if !ok || !t.issued.valid(m.Target.Frame) {
		s.finishClick(m, "refused")
		return
	}
	t.executing = true
	t.sent = time.Now()
	// The worker samples the OS without holding the session lock. Recheck the
	// session after the sample and the frame after the verified landing.
	checked, pressing := false, false
	allowed := func() bool {
		if !s.pointer.neutral() {
			return false
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		if !current() || !t.executing || t.expired() || !t.issued.valid(m.Target.Frame) {
			return false
		}
		pressing = checked
		checked = true
		return true
	}
	if !s.pointer.inject.ClickIf(point, allowed, func(success bool) {
		s.mu.Lock()
		defer s.mu.Unlock()
		if !current() || !t.executing {
			return
		}
		id := "refused"
		if success {
			id = "ok"
		} else if pressing {
			id = "unknown"
		}
		s.finishClick(m, id)
	}) {
		s.finishClick(m, "refused")
	}
}
