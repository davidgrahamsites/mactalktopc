package app

import (
	"os"
	"path/filepath"
	"time"

	"edges/clipmedia"
	"edges/platform"
)

type mediaPacket struct {
	ticket clipTicket
	order  uint64
	frame  clipmedia.Frame
}

// These helpers run under the session lock. The application never puts names,
// local paths, image bytes or clipboard previews in a View.
func (s *Session) mediaAllowed(t clipTicket) bool {
	return t.peer != nil && t == s.clipTicket() && s.view.CanMedia && s.view.ShareMedia && s.view.OtherMedia
}

func (s *Session) clearMediaStatus() {
	s.view.MediaID, s.view.MediaStatus = "", ""
	s.view.MediaDone, s.view.MediaTotal = 0, 0
}

func clipboardCache() string {
	root, err := os.UserCacheDir()
	if err != nil || !filepath.IsAbs(root) {
		return "" // The transfer layer rejects relative paths.
	}
	return filepath.Join(root, "Glidepair", "Clipboard")
}

// Only the clipboard loop owns this worker. Transport callbacks may block on
// the bulk queue, so no native, disk or transfer call holds the session lock.
type mediaWorker struct {
	session         *Session
	root            string
	transfer        *clipmedia.Transfer
	ticket          clipTicket
	order           uint64
	local           bool
	expected        int64
	id              string
	lastFrame       time.Time
	nextSweep       time.Time
	selected        string
	selectedVersion int64
}

func newMediaWorker(s *Session, root string) *mediaWorker {
	w := &mediaWorker{session: s, root: root}
	w.transfer = clipmedia.New(root, w.send)
	return w
}

func (w *mediaWorker) currentLocked() bool {
	s := w.session
	return s.mediaAllowed(w.ticket) && s.clipOrder == w.order && s.localCopy == w.local
}
func (w *mediaWorker) current() bool {
	w.session.mu.Lock()
	defer w.session.mu.Unlock()
	return w.currentLocked()
}

func (w *mediaWorker) send(f clipmedia.Frame, bulk bool) bool {
	if f.Op == "offer" {
		w.id = f.ID
	}
	if f.ID != w.id || !w.current() {
		return false
	}
	t := w.ticket
	return t.peer.Send(message{T: "clipmedia", ClipGrant: t.local, ClipTarget: t.remote, ClipOrder: w.order, Media: &f}, bulk)
}

func (w *mediaWorker) status(note string) {
	done, total := w.transfer.Progress()
	active := w.transfer.Active()
	s := w.session
	s.mu.Lock()
	defer s.mu.Unlock()
	if !w.currentLocked() {
		return
	}
	s.clearMediaStatus()
	s.view.MediaStatus = note
	if active {
		s.view.MediaID, s.view.MediaDone, s.view.MediaTotal = w.id, done, total
	}
}

func (w *mediaWorker) changed(version int64) {
	if version != w.selectedVersion {
		w.selected = ""
	}
	if w.transfer.Active() && w.expected != version {
		w.transfer.Reset()
		w.status("")
	}
}

func (w *mediaWorker) poll(c *clipboard) {
	now := time.Now()
	if w.transfer.Active() {
		switch {
		case c.ticket != w.ticket || !w.current() || c.last != w.expected:
			w.transfer.Reset()
			w.status("")
		case now.Sub(w.lastFrame) > 30*time.Second:
			w.transfer.Reset()
			w.status("Transfer timed out. Copy again.")
		}
		return
	}
	if now.Before(w.nextSweep) {
		return
	}
	if w.selected != "" {
		if version := c.version(); version >= 0 && version != w.selectedVersion {
			w.selected = ""
		}
	}
	clipmedia.Sweep(w.root, w.selected, now)
	w.nextSweep = now.Add(time.Minute)
}

func (w *mediaWorker) offer(t clipTicket, n int64, item platform.ClipboardItem) {
	w.transfer.Reset()
	s := w.session
	s.mu.Lock()
	if !s.mediaAllowed(t) {
		s.mu.Unlock()
		return
	}
	s.clipOrder++
	s.localCopy = true
	s.clearMediaStatus()
	w.ticket, w.order, w.local, w.expected = t, s.clipOrder, true, n
	s.mu.Unlock()
	w.lastFrame = time.Now()
	if err := w.transfer.Offer(clipmedia.Item(item)); err != nil {
		w.status(err.Error())
		return
	}
	w.status("Sending to the other computer…")
}

func (w *mediaWorker) start(c *clipboard, e edit, n int64) {
	w.ticket, w.order, w.local, w.expected = e.ticket, e.order, false, n
	w.id = e.offer.ID
	w.receive(c, mediaPacket{e.ticket, e.order, *e.offer})
}

func (w *mediaWorker) receive(c *clipboard, p mediaPacket) {
	if w.ticket != p.ticket || w.order != p.order || p.frame.ID != w.id ||
		!w.current() || (!w.transfer.Active() && p.frame.Op != "offer") {
		return
	}
	w.lastFrame = time.Now()
	item, err := w.transfer.Receive(p.frame)
	if err != nil {
		w.status(err.Error())
		return
	}
	if w.local {
		if w.transfer.Active() {
			w.status("Sending to the other computer…")
		} else {
			w.status("Ready to paste on the other computer.")
		}
		return
	}
	if len(item.PNG) == 0 && len(item.Files) == 0 {
		w.status("Receiving a copy…")
		return
	}
	// Recheck the native version at commit, even if no timer tick ran during
	// the entire transfer. Each adapter checks it again while writing.
	ok := c.writeMedia != nil && c.version() == w.expected && c.unlocked() && w.current() &&
		c.writeMedia(platform.ClipboardItem(item), w.expected)
	w.transfer.Finish(ok)
	if !ok {
		w.status("Clipboard changed or busy. Copy again.")
		return
	}
	if len(item.Files) > 0 {
		w.selected, w.selectedVersion = w.id, c.version()
		w.nextSweep = time.Time{}
	}
	w.status("Ready to paste here.")
	// Consume the native origin marker. A simultaneous local edit still wins.
	w.session.sample(c)
}
