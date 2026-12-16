package parcels

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"hash"
	"io"
	"os"
)

type download struct {
	r             *record
	ticket        string
	pos           int64
	checking      bool
	cancel        context.CancelFunc
	file          *os.File
	digest, block hash.Hash
	expect        string
}

func (m *Manager) stop(r *record, notify bool) {
	if m.out != nil && m.out.r == r {
		m.out = nil
	}
	a := m.in
	if a == nil || a.r != r {
		return
	}
	m.in = nil
	if a.cancel != nil {
		a.cancel()
	}
	if a.file != nil {
		a.file.Close()
	}
	if notify && m.online {
		m.send(Frame{ID: r.ID, Op: "hold", Ticket: a.ticket}, false)
	}
}

func (m *Manager) fail(r *record, reason string, reset bool) {
	m.stop(r, true)
	next := *r
	next.State = "error"
	next.Error = reason
	next.Reset = reset
	if err := m.commit(r, next); err != nil {
		next.Error = err.Error()
		*r = next
	}
	m.start()
}

// Only the receiver owns consent and scheduling. At most one inbound job is
// open at a time. Window grants are independent of durable checkpoints.
func (m *Manager) start() {
	if m.closed || !m.online || m.in != nil {
		return
	}
	for _, r := range m.items {
		if _, blocked := m.pending[r.ID]; blocked || r.Out || r.State != "queued" {
			continue
		}
		if err := m.reserve(r); err != nil {
			m.fail(r, err.Error(), false)
			return
		}
		a := &download{r: r, ticket: ticket(), pos: r.Done, block: sha256.New()}
		m.in = a
		m.verify(a)
		return
	}
}

var corrupt = errors.New("the partial file changed. Retry to start the file again")

// Prefix reads and final whole-file verification can take seconds. Run them
// without the Manager lock. Check ownership again before acting on the result.
func (m *Manager) verify(a *download) {
	a.checking = true
	ctx, cancel := context.WithCancel(context.Background())
	a.cancel = cancel
	snapshot := *a.r
	m.wg.Add(1)
	go func() {
		defer m.wg.Done()
		h, err := m.verifyDisk(ctx, &snapshot)
		m.mu.Lock()
		defer m.mu.Unlock()
		r := a.r
		if m.in != a || ctx.Err() != nil {
			if terminal(r.State) {
				m.removePart(r)
			}
			return
		}
		if err != nil {
			m.fail(r, err.Error(), errors.Is(err, corrupt) || errors.Is(err, partError))
			return
		}
		if r.Done == r.Offer.Size {
			if err := m.publish(r); err != nil {
				if _, blocked := m.pending[r.ID]; blocked {
					m.start()
					return
				}
				if r.Target != "" && m.linked(r) {
					m.fail(r, "Check the destination. Retry to confirm the saved file.", false)
				} else {
					m.fail(r, err.Error(), false)
				}
			} else {
				m.start()
			}
			return
		}
		f, err := m.openPart(r, os.O_WRONLY)
		if err != nil {
			m.fail(r, err.Error(), true)
			return
		}
		a.file = f
		if f.Truncate(r.Done) != nil {
			m.fail(r, writeError.Error(), false)
			return
		}
		a.digest = h
		a.checking = false
		m.request(a)
	}()
}

func (m *Manager) verifyDisk(ctx context.Context, r *record) (hash.Hash, error) {
	f, err := m.openPart(r, os.O_RDONLY)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return nil, partError
	}
	if st.Size() < r.Done || r.Done == r.Offer.Size && st.Size() != r.Done {
		return nil, corrupt
	}
	h := sha256.New()
	buf := make([]byte, window)
	for left := r.Done; left > 0; {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		b := buf[:min(window, left)]
		if _, err := io.ReadFull(f, b); err != nil {
			return nil, partError
		}
		h.Write(b)
		left -= int64(len(b))
	}
	got := hex.EncodeToString(h.Sum(nil))
	if r.Done != 0 && got != r.Prefix || r.Done == r.Offer.Size && got != r.Offer.Hash {
		return nil, corrupt
	}
	return h, nil
}

func (m *Manager) request(a *download) {
	m.send(Frame{ID: a.r.ID, Op: "pull", Ticket: a.ticket, Offset: a.pos}, false)
}

func (m *Manager) write(a *download, f Frame) {
	r := a.r
	if f.Offset != a.pos || int64(len(f.Data)) != min(slice, r.Offer.Size-a.pos) || a.pos%Block == 0 && !isHex(f.Hash, 64) {
		m.fail(r, "Unexpected file data. Retry the transfer.", false)
		return
	}
	if a.pos%Block == 0 {
		a.expect = f.Hash
	}
	if _, err := a.file.WriteAt(f.Data, a.pos); err != nil {
		m.fail(r, writeError.Error(), false)
		return
	}
	a.block.Write(f.Data)
	a.digest.Write(f.Data)
	a.pos += int64(len(f.Data))
	if a.pos%Block == 0 || a.pos == r.Offer.Size {
		if hex.EncodeToString(a.block.Sum(nil)) != a.expect {
			m.fail(r, "Block checksum failed. Retry the transfer.", false)
			return
		}
		a.block.Reset()
		if a.file.Sync() != nil {
			m.fail(r, writeError.Error(), false)
			return
		}
		next := *r
		next.Done = a.pos
		next.Prefix = hex.EncodeToString(a.digest.Sum(nil))
		if err := m.commit(r, next); err != nil {
			m.fail(r, err.Error(), false)
			return
		}
	}
	if a.pos == r.Offer.Size {
		a.file.Close()
		a.file = nil
		m.verify(a)
	} else if a.pos%window == 0 {
		m.request(a)
	}
}
