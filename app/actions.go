package app

import (
	"edges/desk"
	"edges/exchange"
	"edges/link"
	"edges/platform"
	"edges/state"
	"errors"
	"strings"
	"time"
)

type Action struct{ Op, Value string }

func (s *Session) action(a Action) error {
	if a.Op == "messages" {
		return s.openMessages()
	}
	if a.Op == "download" {
		if s.Download == nil {
			return errors.New("download unavailable")
		}
		switch a.Value {
		case "start":
			return s.Download.Start(link.DownloadLAN())
		case "stop":
			s.Download.Stop()
			return nil
		}
		return errors.New("unknown download action")
	}
	if a.Op == "input-help" {
		return platform.OpenInputHelp(a.Value)
	}
	if a.Op == "permission" {
		go platform.Request()
		return nil
	}
	if a.Op == "dial" {
		if s.view.Mac {
			return errors.New("connect from the Windows PC")
		}
		ip, err := link.MacAddress(a.Value)
		if err != nil {
			return err
		}
		select {
		case s.Network.Dial <- ip:
		default:
			return errors.New("connection already pending")
		}
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closing {
		return errors.New("Glidepair is closing")
	}
	v := a.Value
	switch a.Op {
	case "update-check", "update-auto":
		if s.Updates == nil {
			return errors.New("updates unavailable")
		}
		if a.Op == "update-check" {
			s.Updates.Check()
			return nil
		}
		if v != "on" && v != "off" {
			return errors.New("choose on or off")
		}
		if err := s.Store.Change(func(c *state.Settings) { c.DisableUpdates = v == "off" }); err != nil {
			return err
		}
		s.Updates.Automatic(v == "on")
	case "clipboard":
		return s.changeClipboard(v, false)
	case "clipboard-media":
		return s.changeClipboard(v, true)
	case "media-cancel":
		if v != "" && v == s.view.MediaID {
			s.clipLocal++
			s.clearClipboardOrder()
			s.view.MediaStatus = "Transfer canceled."
			s.publish()
		}
	case "quit", "update-install":
		if a.Op == "update-install" {
			if s.Updates == nil || s.Updates.Snapshot().Phase != "ready" {
				return errors.New("wait for a verified update")
			}
			if s.view.MediaID != "" || s.incoming != nil || s.outgoing != nil {
				return errors.New("finish or cancel the transfer before restarting")
			}
			s.restart = true
		}
		s.closing = true
		s.stop("Closing")
		if s.peer != nil {
			go s.peer.Close()
		}
		time.AfterFunc(250*time.Millisecond, func() {
			select {
			case s.Quit <- struct{}{}:
			default:
			}
		})
	case "pair":
		if s.peer == nil || v == "" || s.view.Code != v || s.view.Online {
			return errors.New("check the current code")
		}
		s.mine = true
		s.send(message{T: "approved"})
		if !s.authorize() {
			return errors.New("could not save the identity")
		}
	case "forget":
		s.stop("Device forgotten")
		s.view.Online = false
		s.mine = false
		s.theirs = false
		if s.peer != nil {
			go s.peer.Close()
		}
		return s.forgetChat()
	case "label":
		if len(v) > 120 {
			return errors.New("use a shorter task name")
		}
		s.view.Label = strings.TrimSpace(v)
		s.publish()
		return s.Store.Change(func(c *state.Settings) { c.Label = s.view.Label })
	case "flip":
		if !s.view.Mac {
			return errors.New("set the layout on the Mac")
		}
		s.Desk.Left = !s.Desk.Left
		s.stop("Layout saved")
		return s.Store.Change(func(c *state.Settings) { c.Flip = !s.Desk.Left })
	case "stop":
		s.stop("Input and screen sharing stopped")
		if s.view.Online {
			s.send(message{T: "halt"})
		}
	case "arm":
		if !s.view.Online || !s.view.Ready || !desk.Valid(s.Desk.Here) || !desk.Valid(s.Desk.There) {
			return errors.New("check connection, screens and input permissions")
		}
		s.Desk.Home()
		s.epoch++
		s.Desk.Grant = s.epoch
		s.view.Notice = ""
		s.publish()
	case "share":
		if !s.view.Online {
			return errors.New("pair first")
		}
		if s.sharing != 0 {
			s.sharing = 0
			s.viewerDown = time.Time{}
			s.Desk.Home()
		} else {
			if !platform.Unlocked() {
				return errors.New("unlock the screen first")
			}
			s.epoch++
			s.sharing = s.epoch
			go s.capture(s.peer, s.sharing)
		}
		s.publish()
	case "accept", "reject":
		return s.decide(v, a.Op == "accept")
	case "text":
		return s.offer(exchange.New("text", "Plain text", []byte(v)))
	case "action":
		return s.offer(exchange.New("action", v, nil))
	default:
		return errors.New("unknown control")
	}
	return nil
}
func (s *Session) snapshot() View {
	var addr string
	if s.view.Mac {
		addr = link.Addresses()
	} else {
		addr = link.PCAddresses()
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	v := s.view
	if s.Updates != nil {
		v.Update = s.Updates.Snapshot()
	}
	v.Unread = s.unread()
	if s.Download != nil {
		v.DownloadAvailable = true
		v.DownloadURL, v.DownloadHash = s.Download.StatusFor(addr)
	}
	v.Addr = addr
	v.Paired = s.Store.Get().Pin != ""
	v.Mine = s.mine
	v.Displays = s.Desk.Here
	v.Other = s.Desk.There
	v.Mode = s.Desk.Mode
	v.Left = s.Desk.Left
	v.Sharing = s.sharing != 0
	v.Viewing = s.watch != 0
	v.Armed = s.Desk.Grant != 0
	v.OtherArmed = s.Desk.Remote != 0
	if it := s.incoming; it != nil && !it.Accepted {
		offer := it.Offer
		v.Offer = &offer
	}
	return v
}

// Menu is invoked from the system tray or the macOS menu bar.
func (s *Session) Menu(op string) {
	switch op {
	case "update-check":
		_ = s.action(Action{Op: op})
		platform.Open(s.url)
	case "open":
		platform.Open(s.url)
	case "messages":
		if err := s.openMessages(); err != nil {
			s.report(err.Error())
		}
	case "stop", "quit":
		s.action(Action{Op: op})
	}
}

// Shutdown releases single-instance and LAN ports before a replacement starts.
func (s *Session) Shutdown() error {
	s.Network.Close()
	if s.Download != nil {
		s.Download.Stop()
	}
	if s.closePanel != nil {
		_ = s.closePanel()
	}
	if s.Updates == nil {
		return nil
	}
	s.mu.Lock()
	restart := s.restart
	s.mu.Unlock()
	return s.Updates.Finish(restart)
}
