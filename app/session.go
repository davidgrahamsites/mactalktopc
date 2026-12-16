package app

import (
	"edges/clipmedia"
	"edges/desk"
	"edges/download"
	"edges/exchange"
	"edges/link"
	"edges/messages"
	"edges/platform"
	"edges/state"
	"edges/updater"
	"slices"
	"sync"
	"time"
)

type View struct {
	Update                                                                      updater.Status
	InputStatus                                                                 string
	CanMedia, ShareMedia, OtherMedia                                            bool
	MediaStatus, MediaID                                                        string
	MediaDone, MediaTotal                                                       int64
	Clipboard, OtherClipboard, CanClipboard                                     bool
	Unread                                                                      int
	DownloadAvailable                                                           bool
	DownloadURL, DownloadHash                                                   string
	Mac, Mine, Paired, Online, Ready, Armed, OtherArmed, Left, Sharing, Viewing bool
	Addr, Peer, Code, Status, Mode, Label, OtherLabel, Text, Notice             string
	Displays, Other                                                             []platform.Display
	Offer                                                                       *exchange.Offer
	Latency                                                                     int64
}
type Session struct {
	Updates               *updater.Manager
	closePanel            func() error
	closing, restart      bool
	mediaIn               chan mediaPacket
	clipOrder             uint64
	localCopy             bool
	clipLocked            bool
	clipLocal, clipRemote uint64
	copies                chan edit
	mail                  *mailbox
	Download              *download.Share
	mu                    sync.Mutex
	view                  View
	Store                 *state.Store
	Desk                  desk.Control
	Network               link.Service
	peer                  *link.Peer
	mine, theirs          bool
	epoch                 uint64
	remoteTime, timeStart time.Time
	frame, buffer         []byte
	incoming, outgoing    *exchange.Item
	url, inbox, receipts  string
	sharing               uint64
	watch                 uint64
	viewerDown            time.Time
	Quit                  chan struct{}
}
type message struct {
	MediaCap, MediaGrant  bool             `json:",omitempty"`
	Media                 *clipmedia.Frame `json:",omitempty"`
	ClipOrder             uint64           `json:",omitempty"`
	ClipBoth              bool             `json:",omitempty"`
	ClipGrant, ClipTarget uint64           `json:",omitempty"`
	ClipText              string           `json:",omitempty"`
	Messages, Echo        string           `json:",omitempty"`
	Chat                  *messages.Frame  `json:",omitempty"`
	T                     string
	Input                 *desk.Packet       `json:",omitempty"`
	Displays              []platform.Display `json:",omitempty"`
	Grant, Share          uint64             `json:",omitempty"`
	Left                  bool               `json:",omitempty"`
	ID, Label             string             `json:",omitempty"`
	Offer                 *exchange.Offer    `json:",omitempty"`
	Data                  []byte             `json:",omitempty"`
	Final                 bool               `json:",omitempty"`
	Ping                  int64              `json:",omitempty"`
}

func New(d *state.Store, mac bool, inbox, receipts string) *Session {
	s := &Session{clipLocal: 1, mediaIn: make(chan mediaPacket, 48), copies: make(chan edit, 1), Store: d, inbox: inbox, receipts: receipts, Quit: make(chan struct{}, 1)}
	s.Network = link.Service{Mac: mac, Store: d, Dial: make(chan string, 1), Serve: s.serve, Report: s.report}
	i := desk.NewInjector(platform.Inject, func() { s.mu.Lock(); defer s.mu.Unlock(); s.stop("Input unavailable. Check desktop permissions.") })
	s.Desk = desk.Control{Mac: mac, Left: !d.Get().Flip, Mode: "local", Reset: i.Reset, Apply: i.Push, Send: func(p desk.Packet) { s.send(message{T: "control", Input: &p}) }}
	settings := d.Get()
	s.view = View{ShareMedia: settings.Pin != "" && settings.ShareText && settings.ShareMedia, Clipboard: settings.Pin != "" && settings.ShareText, Mac: mac, Status: "Looking for your other computer", Label: d.Get().Label}
	return s
}
func (s *Session) report(text string) { s.mu.Lock(); defer s.mu.Unlock(); s.view.Status = text }
func (s *Session) send(m message) {
	if s.peer != nil {
		s.peer.Send(m, false)
	}
}
func (s *Session) publish() {
	if s.view.Online {
		m := message{T: "state", Displays: s.Desk.Here, Grant: s.Desk.Grant, Share: s.sharing, Left: s.Desk.Left, Label: s.view.Label}
		s.chatState(&m)
		s.clipState(&m)
		s.send(m)
	}
}
func (s *Session) stop(note string) {
	s.Desk.Stop()
	s.viewerDown = time.Time{}
	s.sharing = 0
	s.view.Notice = note
	s.publish()
}
func (s *Session) Physical(e platform.Event) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if e.Kind == "key" && e.Key == 41 && e.Down && (s.sharing != 0 || !s.viewerDown.IsZero()) {
		s.stop("Sharing stopped locally.")
		return true
	}
	consume, stop := s.Desk.Physical(e)
	if stop {
		s.stop("Local control restored.")
	}
	return consume
}
func (s *Session) serve(p *link.Peer) {
	s.mu.Lock()
	if s.closing {
		s.mu.Unlock()
		return
	}
	s.peer = p
	s.view.Peer = p.Addr
	s.view.Code = p.Code
	s.view.Status = "Compare codes on both computers"
	s.theirs = false
	s.mine = s.Store.Get().Pin == p.Pin
	s.timeStart = time.Now()
	s.remoteTime = time.Now()
	if s.mine {
		s.send(message{T: "approved"})
	}
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.resetClipboard()
		s.endChat()
		s.peer = nil
		s.view.Online = false
		s.mine = false
		s.theirs = false
		s.view.Code = ""
		s.view.OtherLabel = ""
		s.view.Peer = ""
		s.view.Latency = 0
		s.view.Text = ""
		s.frame = nil
		s.buffer = nil
		s.watch = 0
		s.outgoing = nil
		s.incoming = nil
		s.Desk.Remote = 0
		s.Desk.There = nil
		s.stop("Connection ended. Input and sharing are off.")
		s.view.Status = "Looking for your other computer"
	}()
	for {
		var m message
		if e := p.Read(&m); e != nil {
			return
		}
		s.mu.Lock()
		ok := s.receive(m)
		s.mu.Unlock()
		if !ok {
			return
		}
	}
}
func (s *Session) authorize() bool {
	if !s.mine || !s.theirs {
		return true
	}
	if s.view.Online {
		return true
	}
	if s.Store.Change(func(c *state.Settings) { s.approveChat(c); c.Pin = s.peer.Pin }) != nil {
		return false
	}
	s.view.Online = true
	s.view.Code = ""
	s.view.Status = "Connected"
	s.view.Notice = ""
	s.publish()
	return true
}
func (s *Session) receive(m message) bool {
	if m.T == "ping" {
		s.send(message{T: "pong", Ping: m.Ping})
		return true
	}
	if m.T == "pong" {
		if m.Ping > 0 && m.Ping <= time.Since(s.timeStart).Microseconds() {
			s.view.Latency = (time.Since(s.timeStart).Microseconds() - m.Ping + 500) / 1000
			s.remoteTime = time.Now()
		}
		return true
	}
	if m.T == "approved" {
		s.theirs = true
		return s.authorize()
	}
	if !s.view.Online {
		return false
	}
	switch m.T {
	case "halt":
		s.stop("Stopped by the other computer.")
		return true
	case "clipboard", "clipmedia":
		return s.acceptClip(m)
	case "messages":
		return s.chat(m.Chat)
	case "state":
		if !s.agree(m) {
			return false
		}
		if len(m.Label) > 120 || len(m.Displays) > 0 && !desk.Valid(m.Displays) {
			return false
		}
		s.view.CanClipboard = m.ClipBoth
		s.view.OtherClipboard = m.ClipBoth && m.ClipGrant > 0
		s.view.CanMedia = m.ClipBoth && m.MediaCap
		otherMedia := s.view.CanMedia && m.MediaGrant && s.view.OtherClipboard
		if s.clipRemote != m.ClipGrant || !m.ClipBoth || s.view.OtherMedia != otherMedia {
			s.clearClipboardOrder()
		}
		s.view.OtherMedia = otherMedia
		s.clipRemote = m.ClipGrant
		s.view.OtherLabel = m.Label
		if (len(s.Desk.There) > 0 && !slices.Equal(s.Desk.There, m.Displays)) || (!s.view.Mac && s.Desk.Left != m.Left) {
			if !s.view.Mac {
				s.Desk.Left = m.Left
			}
			s.stop("Layout changed. Check the displays.")
		}
		if s.Desk.Remote != m.Grant {
			s.viewerDown = time.Time{}
			s.Desk.Home()
		}
		s.Desk.Remote = m.Grant
		s.Desk.There = m.Displays
		if s.watch != m.Share {
			s.frame = nil
			s.buffer = nil
			s.watch = m.Share
		}
		return true
	case "control":
		if m.Input == nil {
			return false
		}
		if !s.Desk.Receive(*m.Input) {
			s.stop("Control paused.")
		}
		return true
	case "point":
		if m.Input == nil {
			return false
		}
		if s.sharing != 0 && s.sharing == m.Share && m.Input.Grant == s.Desk.Grant && s.Desk.Active() && s.Desk.Mode == "local" {
			if m.Input.E.Button != 0 {
				if m.Input.E.Down {
					s.viewerDown = time.Now()
				} else {
					s.viewerDown = time.Time{}
				}
			} else if !s.viewerDown.IsZero() {
				s.viewerDown = time.Now()
			}
		}
		if s.sharing != 0 && s.sharing == m.Share && !s.Desk.Point(*m.Input) {
			s.stop("Control paused.")
		}
		return true
	case "frame":
		if m.Share == 0 || m.Share != s.watch {
			return true
		}
		if len(s.buffer)+len(m.Data) > 4<<20 {
			return false
		}
		s.buffer = append(s.buffer, m.Data...)
		if m.Final {
			s.frame = s.buffer
			s.buffer = nil
		}
		return true
	default:
		return s.transfer(m)
	}
}
func (s *Session) Tick() {
	for range time.Tick(250 * time.Millisecond) {
		ds := platform.Displays()
		unlocked := platform.Unlocked()
		inputStatus := platform.InputStatus()
		ready := unlocked && inputStatus == "ready" && platform.Ready()
		s.mu.Lock()
		if !slices.Equal(ds, s.Desk.Here) {
			s.Desk.Here = ds
			s.Desk.Remote = 0
			if s.view.Online {
				s.stop("Display layout changed. Check it before allowing control.")
				s.send(message{T: "refresh"})
			}
		}
		s.view.InputStatus = inputStatus
		s.view.Ready = ready
		s.clipLock(!unlocked)
		if !s.viewerDown.IsZero() && time.Since(s.viewerDown) > 2*time.Second {
			s.stop("Viewer drag timed out. Local control restored.")
		}
		platform.Unread(s.unread())
		platform.Indicator(s.Desk.Grant != 0, s.sharing != 0)
		if (!ready && s.Desk.Grant != 0) || (!unlocked && s.sharing != 0) {
			s.stop("Control paused. Check lock and permissions.")
		}
		if s.peer != nil {
			s.send(message{T: "ping", Ping: time.Since(s.timeStart).Microseconds()})
			if time.Since(s.remoteTime) > 1250*time.Millisecond || !s.view.Online && time.Since(s.timeStart) > 2*time.Minute {
				s.stop("Connection timed out.")
				go s.peer.Close()
			}
		}
		s.mu.Unlock()
	}
}
