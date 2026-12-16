package parcels

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
)

// Only the current block is retained. The staged path cannot come from a
// network frame. Read and hash the same bytes that will be handed to Send.
type upload struct {
	r      *record
	ticket string
	next   int64
	block  []byte
}

func digest(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }

func (m *Manager) pull(r *record, f Frame) {
	if !isHex(f.Ticket, 32) || f.Offset < 0 || f.Offset >= r.Offer.Size || f.Offset%window != 0 {
		return
	}
	u := m.out
	if u == nil || u.r != r || u.ticket != f.Ticket {
		if f.Offset%Block != 0 {
			return
		}
		u = &upload{r: r, ticket: f.Ticket, next: f.Offset}
		m.out = u
	}
	if f.Offset != u.next {
		return
	}
	hash := r.Blocks[f.Offset/Block]
	if f.Offset%Block == 0 {
		b := make([]byte, min(Block, r.Offer.Size-f.Offset))
		src, err := os.Open(m.source(r.ID))
		if err == nil {
			_, err = src.ReadAt(b, f.Offset)
			src.Close()
		}
		if err != nil || digest(b) != hash {
			m.out = nil
			m.send(Frame{ID: r.ID, Op: "failed", Ticket: u.ticket}, false)
			return
		}
		u.block = b
	}
	stop := min(f.Offset+window, r.Offer.Size)
	for u.next < stop {
		off := u.next % Block
		n := min(slice, stop-u.next)
		chunk := Frame{ID: r.ID, Op: "data", Ticket: u.ticket, Offset: u.next, Data: u.block[off : off+n]}
		if off == 0 {
			chunk.Hash = hash
		}
		if !m.send(chunk, true) {
			return
		}
		u.next += n
	}
	if u.next == r.Offer.Size || u.next%Block == 0 {
		u.block = nil
	}
}
