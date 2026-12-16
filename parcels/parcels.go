// Package parcels transfers one attachment per conversation post. The session
// owner routes frames only inside the approved pairing generation.
package parcels

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"edges/exchange"
)

const (
	Max     = 8 << 30
	Block   = 4 << 20
	window  = 256 << 10
	slice   = 16 << 10
	maxLive = 8
)

var ErrFull = errors.New("finish one of the eight open transfers first")

type Offer struct {
	Name string
	Size int64
	Hash string
}

func (o Offer) Valid() bool {
	if !exchange.Safe(o.Name) || o.Size < 0 || o.Size > Max || !isHex(o.Hash, 64) {
		return false
	}
	// Additional Windows device aliases must be rejected on the Mac too.
	base := strings.TrimSpace(strings.ToUpper(strings.SplitN(o.Name, ".", 2)[0]))
	base = strings.NewReplacer("¹", "1", "²", "2", "³", "3").Replace(base)
	return base != "CONIN$" && base != "CONOUT$" && exchange.Safe(base)
}

func isHex(s string, n int) bool {
	if len(s) != n || strings.ToLower(s) != s {
		return false
	}
	_, err := hex.DecodeString(s)
	return err == nil
}
func ticket() string {
	var b [16]byte
	rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

type Status struct {
	State string
	Done  int64
	Error string
}

// A receiver authorizes one window at a time. A fresh random ticket excludes
// delayed data from an earlier attempt after Pause, Cancel or a reconnect.
type Frame struct {
	ID, Op string
	Ticket string `json:",omitempty"`
	Offset int64  `json:",omitempty"`
	Hash   string `json:",omitempty"`
	Data   []byte `json:",omitempty"`
}

type Manager struct {
	mu             sync.Mutex
	wg             sync.WaitGroup
	dir, inbox     string
	items          map[string]*record
	pending        map[string]record
	scheduled      map[string]bool
	notices        []string
	send           func(Frame, bool) bool
	online, closed bool
	in             *download
	out            *upload
}

// Open owns dir exclusively until Close or Forget. The callback sends on the
// active peer. It must not call back into this Manager or block a session lock.
func Open(dir, inbox string, send func(Frame, bool) bool) (*Manager, error) {
	m := &Manager{dir: dir, inbox: inbox, send: send, items: make(map[string]*record), pending: make(map[string]record), scheduled: make(map[string]bool)}
	if dir == "" || inbox == "" || send == nil {
		return nil, errors.New("missing transfer settings")
	}
	if err := m.load(); err != nil {
		return nil, err
	}
	return m, nil
}

// Add registers a durable offer. Outgoing sources are app-owned staging files,
// never the user's originals. Replay after a lost acknowledgement is harmless.
func (m *Manager) Add(id string, o Offer, source string, blocks []string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	outgoing := source != ""
	if m.closed || !isHex(id, 32) || !o.Valid() || outgoing && source != m.source(id) {
		return errors.New("check the attachment name and size")
	}
	if r := m.items[id]; r != nil {
		if o != r.Offer || outgoing != r.Out {
			return errors.New("conflicting attachment ID")
		}
		return nil
	}
	n := 0
	for _, r := range m.items {
		if r.Out == outgoing && !terminal(r.State) {
			n++
		}
	}
	if n >= maxLive {
		return ErrFull
	}
	r := &record{ID: id, Offer: o, Out: outgoing, State: "offered"}
	if outgoing {
		if !validBlocks(o, blocks) {
			return errors.New("invalid attachment manifest")
		}
		f, err := os.Lstat(source)
		if err != nil || !f.Mode().IsRegular() || f.Size() != o.Size {
			return errors.New("attachment staging file unavailable")
		}
		r.Blocks = append([]string(nil), blocks...)
		r.State = "waiting"
	}
	if err := m.commit(r, *r); err != nil {
		return err
	}
	m.items[id] = r
	if !outgoing && m.online {
		m.send(Frame{ID: id, Op: "seen"}, false)
	}
	return nil
}

func validBlocks(o Offer, blocks []string) bool {
	if int64(len(blocks)) != (o.Size+Block-1)/Block {
		return false
	}
	for _, b := range blocks {
		if !isHex(b, 64) {
			return false
		}
	}
	return true
}
func (m *Manager) source(id string) string { return filepath.Join(m.dir, id+".source") }

func (m *Manager) Status(id string) Status {
	m.mu.Lock()
	defer m.mu.Unlock()
	r := m.items[id]
	if r == nil {
		return Status{}
	}
	if _, blocked := m.pending[id]; blocked {
		return Status{State: "error", Done: r.Done, Error: journalErr.Error()}
	}
	s := Status{State: r.State, Done: r.Done, Error: r.Error}
	if a := m.in; a != nil && a.r == r {
		s.State = "receiving"
		if a.checking {
			s.State = "checking"
		}
		s.Done = a.pos
	}
	if u := m.out; u != nil && u.r == r {
		s.State = "sending"
		s.Done = u.next
	}
	return s
}

func (m *Manager) Action(id, action string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	r := m.items[id]
	if m.closed || r == nil {
		return errors.New("attachment unavailable")
	}
	defer m.start()
	if next, blocked := m.pending[id]; blocked {
		if err := m.transition(r, next); err != nil {
			return err
		}
	}
	if terminal(r.State) {
		return nil
	}
	if action == "cancel" {
		return m.cancel(r)
	}
	invalid := errors.New("attachment action unavailable")
	if r.Out {
		return invalid
	}
	next := *r
	switch action {
	case "decline":
		if r.State != "offered" {
			return invalid
		}
		return m.finish(r, "declined")
	case "save":
		if r.State != "offered" {
			return nil
		}
		next.State = "queued"
	case "pause":
		if r.State != "queued" {
			return invalid
		}
		next.State = "paused"
	case "resume":
		if r.State != "paused" {
			return invalid
		}
		next.State = "queued"
	case "retry":
		if r.State != "error" {
			return invalid
		}
		if r.Target != "" && m.linked(r) {
			return m.finish(r, "saved")
		}
		next.Target = ""
		if r.Reset {
			next.Part, next.Identity, next.Prefix = "", "", ""
			next.Done = 0
			next.Reset = false
		}
		next.State = "queued"
		next.Error = ""
	default:
		return invalid
	}
	prev := *r
	if err := m.commit(r, next); err != nil {
		return err
	}
	if prev.Reset && !r.Reset {
		m.removePart(&prev)
	}
	if action == "pause" {
		m.stop(r, true)
	}
	return nil
}

// Online resets volatile authorizations. The only replayable consent is the
// receiver's own committed Save. Queued downloads recheck the durable prefix.
func (m *Manager) Online(on bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed || m.online == on {
		return
	}
	m.online = on
	if !on {
		if a := m.in; a != nil && !(a.checking && a.pos == a.r.Offer.Size) {
			m.stop(a.r, false)
		}
		m.out = nil
		return
	}
	m.retryReceipts()
	m.start()
}

func (m *Manager) Receive(f Frame) {
	m.mu.Lock()
	defer m.mu.Unlock()
	r := m.items[f.ID]
	if m.closed || !m.online || r == nil {
		return
	}
	if next, blocked := m.pending[r.ID]; blocked {
		if err := m.transition(r, next); err != nil {
			return
		}
		// A successful retry just issued the requested acknowledgement.
		if r.Out && r.Ack || !r.Out && f.Op == "cancel" && terminal(r.State) {
			return
		}
	}
	if r.Out {
		if terminal(f.Op) {
			m.acceptReceipt(r, f.Op)
		} else if terminal(r.State) {
			m.notify(r)
		} else if f.Op == "pull" {
			m.pull(r, f)
		} else if f.Op == "hold" && m.out != nil && m.out.r == r && m.out.ticket == f.Ticket {
			m.out = nil
		}
		return
	}
	switch f.Op {
	case "cancel":
		if terminal(r.State) {
			m.notify(r)
		} else {
			defer m.start()
			if err := m.cancel(r); err != nil {
				return
			}
		}
	case "receipt":
		if terminal(r.State) && !r.Ack {
			next := *r
			next.Ack = true
			if err := m.transition(r, next); err != nil {
				return
			}
		}
	case "data", "failed":
		if a := m.in; a != nil && !a.checking && a.r == r && a.ticket == f.Ticket {
			if f.Op == "failed" {
				m.fail(r, "The sender could not read the file. Retry or request a new copy.", false)
			} else {
				m.write(a, f)
			}
		}
	}
}

func (m *Manager) Close()  { m.shutdown(false) }
func (m *Manager) Forget() { m.shutdown(true) }
func (m *Manager) shutdown(forget bool) {
	m.mu.Lock()
	m.closed = true
	m.online = false
	if m.in != nil {
		m.stop(m.in.r, false)
	}
	m.out = nil
	m.mu.Unlock()
	m.wg.Wait()
	if forget {
		m.mu.Lock()
		defer m.mu.Unlock()
		for _, r := range m.items {
			if !terminal(r.State) {
				_ = m.cancel(r)
			}
			m.cleanup(r)
		}
	}
}
