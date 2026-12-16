package messages

import (
	"edges/parcels"
	"errors"
	"fmt"
	"hash/fnv"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

var errPair = errors.New("connect both updated computers before sending")

type Sender func(Frame, bool) bool
type Hub struct {
	retry                                 time.Time
	mu                                    sync.Mutex
	root, inbox, dir, gen, author, notice string
	b                                     *book
	files                                 *parcels.Manager
	uploads                               map[string]*upload
	writer                                atomic.Pointer[Sender]
	unread                                atomic.Int64
}

func New(root, inbox string, mac bool) *Hub {
	h := &Hub{root: root, inbox: inbox, author: "Windows", notice: "Connect both computers to start a conversation."}
	if mac {
		h.author = "Mac"
	}
	return h
}
func (h *Hub) Unread() int { return int(h.unread.Load()) }
func (h *Hub) release() {
	if h.b != nil {
		h.unread.Store(int64(h.b.unread))
	} else {
		h.unread.Store(0)
	}
	h.mu.Unlock()
}
func (h *Hub) Open(gen string) error {
	h.mu.Lock()
	defer h.release()
	if !ValidID(gen) {
		return errPair
	}
	if h.gen == gen && h.b != nil {
		return nil
	}
	h.close(false)
	h.notice = "Cannot open Messages. Check local storage."
	dir := filepath.Join(h.root, gen)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	b, err := openBook(dir, h.author)
	if err != nil {
		return err
	}
	m, err := parcels.Open(dir, h.inbox, func(f parcels.Frame, bulk bool) bool {
		w := h.writer.Load()
		return w != nil && (*w)(Frame{Generation: gen, Parcel: &f}, bulk)
	})
	if err != nil {
		b.store.Close()
		return err
	}
	// Incomplete picker uploads ended with the previous process. Only remove
	// our own unregistered temporary files. Registered sources belong to parcels.
	if err := m.Reconcile(func(id string) bool { r, ok := b.byID[id]; return ok && r.File != nil }); err != nil {
		m.Close()
		b.store.Close()
		return err
	}
	entries, _ := os.ReadDir(dir)
	for _, entry := range entries {
		id, ok := strings.CutSuffix(entry.Name(), ".source")
		if _, registered := b.byID[id]; ok && ValidID(id) && !registered && m.Status(id).State == "" {
			os.Remove(filepath.Join(dir, entry.Name()))
		}
	}
	h.b, h.files, h.dir, h.gen, h.notice = b, m, dir, gen, ""
	h.uploads = map[string]*upload{}
	return nil
}
func (h *Hub) close(forget bool) {
	h.writer.Store(nil)
	h.clearUploads(true)
	if h.files != nil {
		if forget {
			h.files.Forget()
		} else {
			h.files.Close()
		}
	}
	if h.b != nil {
		h.b.store.Close()
	}
	h.files = nil
	h.b = nil
	h.gen = ""
}
func (h *Hub) Close(forget bool) {
	h.mu.Lock()
	defer h.release()
	h.close(forget)
	h.notice = "Connect both computers to start a conversation."
}
func (h *Hub) Offline(notice string) {
	h.mu.Lock()
	defer h.release()
	h.writer.Store(nil)
	if h.files != nil {
		h.files.Online(false)
	}
	h.notice = notice
	if h.b == nil && notice == "" {
		h.notice = "Connect both computers to start a conversation."
	}
}
func (h *Hub) Online(gen string, w Sender) error {
	if err := h.Open(gen); err != nil {
		return err
	}
	h.mu.Lock()
	defer h.release()
	if h.gen != gen || h.b == nil {
		return errPair
	}
	h.writer.Store(&w)
	h.notice = ""
	h.files.Online(true)
	for id := range h.b.pending {
		h.b.pending[id] = attempt{}
	}
	h.flush(time.Now())
	return nil
}
func (h *Hub) Tick() {
	h.mu.Lock()
	defer h.release()
	h.clearUploads(false)
	now := time.Now()
	if h.files != nil && !now.Before(h.retry) {
		h.files.RetryReceipts()
		h.retry = now.Add(2 * time.Second)
	}
	h.flush(now)
}

// Keep a reconnect from filling the keyboard queue with a long outbox.
func (h *Hub) flush(now time.Time) {
	w := h.writer.Load()
	if w == nil || h.b == nil {
		return
	}
	sent := 0
	for id, a := range h.b.pending {
		if now.Before(a.next) {
			continue
		}
		r := h.b.byID[id]
		canceled := false
		if r.File != nil {
			state := h.files.Status(id).State
			if state == "" {
				continue
			}
			canceled = state == "canceled"
		}
		if !(*w)(Frame{Generation: h.gen, Post: &r.Post, Canceled: canceled}, false) {
			return
		}
		a.backoff = min(15*time.Second, max(time.Second, a.backoff*2))
		a.next = now.Add(a.backoff)
		h.b.pending[id] = a
		sent++
		if sent == 8 {
			return
		}
	}
}

func (h *Hub) Receive(f Frame) error {
	h.mu.Lock()
	defer h.release()
	w := h.writer.Load()
	b := h.b
	if b == nil || w == nil || f.Generation != h.gen {
		return errPair
	}
	switch {
	case f.Parcel != nil && f.Ack == nil && f.Post == nil:
		if r, ok := b.byID[f.Parcel.ID]; ok && r.File != nil {
			if f.Parcel.Op == "pull" && h.files.Status(f.Parcel.ID).State == "" {
				(*w)(Frame{Generation: h.gen, Parcel: &parcels.Frame{ID: f.Parcel.ID, Op: "failed", Ticket: f.Parcel.Ticket}}, false)
			} else {
				h.files.Receive(*f.Parcel)
			}
		}
	case f.Ack != nil && f.Post == nil && f.Parcel == nil:
		if err := b.receipt(*f.Ack); err != nil {
			h.notice = "Could not store delivery status. Check disk space. Retrying automatically."
		}
		return nil
	case f.Post != nil && f.Ack == nil && f.Parcel == nil:
		p := *f.Post
		if p.Author == h.author || b.check(p, false) != nil || f.Canceled && p.File == nil {
			return errors.New("invalid post")
		}
		if old, ok := b.byID[p.ID]; ok {
			if !reflect.DeepEqual(old.Post, p) {
				return errors.New("conflicting post")
			}
			if f.Canceled {
				h.files.Receive(parcels.Frame{ID: p.ID, Op: "cancel"})
			}
		} else {
			if p.File != nil {
				var e error
				if f.Canceled {
					e = h.files.AddCanceled(p.ID, *p.File)
				} else {
					e = h.files.Add(p.ID, *p.File, "", nil)
				}
				if e != nil {
					if errors.Is(e, parcels.ErrFull) {
						h.notice = "Finish a pending file to receive more offers."
					} else {
						h.notice = "Could not store this offer. Check disk space. Retrying automatically."
					}
					return nil
				}
			}
			if err := b.commit(max(b.clock, p.Clock)+1, Record{Post: p, Delivered: true}); err != nil {
				if p.File != nil {
					_ = h.files.Rollback(p.ID)
				}
				h.notice = "Could not store a message. Check disk space. Retrying automatically."
				return nil
			}
		}
		h.notice = ""
		(*w)(Frame{Generation: h.gen, Ack: &Ack{ID: p.ID, Thread: p.Thread, Author: p.Author}}, false)
	default:
		return errors.New("unknown message")
	}
	return nil
}

func (h *Hub) Action(c Command) error {
	h.mu.Lock()
	defer h.release()
	b := h.b
	if b == nil || c.Generation != h.gen || !ValidID(c.ID) {
		return errPair
	}
	switch c.Action {
	case "read":
		return b.read(c.Thread, c.ID)
	case "send":
		return h.send(c)
	case "discard":
		if u := h.uploads[c.ID]; u != nil && h.files.Status(c.ID).State == "" {
			os.Remove(u.path)
			delete(h.uploads, c.ID)
		}
		return nil
	}
	if r, ok := b.byID[c.ID]; !ok || r.File == nil {
		return errors.New("attachment unavailable")
	}
	if c.Action == "folder" {
		if h.files.Status(c.ID).State != "saved" || b.byID[c.ID].Author == h.author {
			return errors.New("save the file first")
		}
		return nil
	}
	return h.files.Action(c.ID, c.Action)
}

func (h *Hub) send(c Command) error {
	b := h.b
	p := Post{ID: c.ID, Thread: c.Thread, Title: strings.TrimSpace(c.Title), Creator: h.author, Author: h.author, Text: c.Text, Reply: c.Reply, At: time.Now().UnixMilli(), Clock: b.clock + 1}
	if t, ok := b.threads[p.Thread]; ok {
		p.Creator = t.Creator
	}
	if old, ok := b.byID[p.ID]; ok {
		if old.Author != p.Author || old.Thread != p.Thread || old.Title != p.Title || old.Text != p.Text || old.Reply != p.Reply || (old.File != nil) != c.Attach {
			return errors.New("message ID already used")
		}
		return nil
	}
	u := h.uploads[c.ID]
	if c.Attach {
		if u == nil || u.offset != u.offer.Size {
			return errors.New("finish preparing the attachment first")
		}
		o := u.offer
		p.File = &o
	}
	if err := b.check(p, true); err != nil {
		return err
	}
	if p.File != nil {
		if err := h.files.Add(c.ID, *p.File, u.path, u.blocks); err != nil {
			return err
		}
	}
	if err := b.commit(p.Clock, Record{Post: p, Read: true}); err != nil {
		if p.File != nil {
			_ = h.files.Rollback(p.ID)
		}
		return err
	}
	if c.Attach {
		delete(h.uploads, c.ID)
	}
	h.flush(time.Now())
	return nil
}

func (h *Hub) Snapshot(revision string) Snapshot {
	h.mu.Lock()
	defer h.mu.Unlock()
	v := Snapshot{Mac: h.author == "Mac", Ready: h.b != nil, Online: h.writer.Load() != nil, Generation: h.gen, Notice: h.notice, Posts: []Row{}}
	hash := fnv.New64a()
	fmt.Fprint(hash, v.Mac, v.Ready, v.Online, v.Generation, v.Notice)
	statuses := map[string]parcels.Status{}
	if b := h.b; b != nil {
		v.Unread = b.unread
		fmt.Fprint(hash, b.version)
		for _, id := range b.order {
			if b.byID[id].File != nil {
				st := h.files.Status(id)
				if st.State == "" {
					st = parcels.Status{State: "unavailable", Error: "Transfer record missing. Send the file again."}
				}
				statuses[id] = st
				fmt.Fprint(hash, id, st)
			}
		}
	}
	v.Revision = fmt.Sprintf("%x", hash.Sum64())
	if h.b != nil && v.Revision != revision {
		for _, id := range h.b.order {
			v.Posts = append(v.Posts, Row{Record: h.b.byID[id], Status: statuses[id]})
		}
	}
	return v
}
