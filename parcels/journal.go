package parcels

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

type record struct {
	ID                     string
	Offer                  Offer
	Out                    bool
	State                  string
	Error                  string   `json:",omitempty"`
	Blocks                 []string `json:",omitempty"`
	Part, Identity, Target string   `json:",omitempty"`
	Done                   int64
	Prefix                 string `json:",omitempty"`
	PreCanceled            bool   `json:",omitempty"`
	Ack, Reset             bool   `json:",omitempty"`
}

var journalErr = errors.New("cannot update the transfer journal. Check local storage")

func (m *Manager) commit(r *record, next record) error {
	tmp, err := os.CreateTemp(m.dir, ".parcel-")
	if err != nil {
		return journalErr
	}
	path := tmp.Name()
	defer os.Remove(path)
	err = json.NewEncoder(tmp).Encode(next)
	if err == nil {
		err = tmp.Sync()
	}
	closeErr := tmp.Close()
	if err != nil || closeErr != nil || os.Rename(path, m.path(next.ID)) != nil {
		return journalErr
	}
	*r = next
	return nil
}

func (m *Manager) path(id string) string { return filepath.Join(m.dir, id+".parcel") }
func (m *Manager) load() error {
	if err := os.MkdirAll(m.dir, 0700); err != nil {
		return err
	}
	list, err := os.ReadDir(m.dir)
	if err != nil {
		return err
	}
	for _, p := range list {
		id, ok := strings.CutSuffix(p.Name(), ".parcel")
		if !ok || !isHex(id, 32) {
			continue
		}
		b, err := os.ReadFile(m.path(id))
		if err != nil {
			return err
		}
		r := &record{}
		if json.Unmarshal(b, r) != nil || r.ID != id || !r.valid() {
			return errors.New("cannot read a transfer journal")
		}
		m.items[id] = r
		if terminal(r.State) {
			if !r.Ack {
				m.schedule(r.ID)
			}
			m.cleanup(r)
			continue
		}
		if r.Target != "" {
			if m.linked(r) {
				if err := m.finish(r, "saved"); err != nil {
					// The file exists. Keep the journal transition visible and retryable.
					continue
				}
			} else {
				next := *r
				next.State = "error"
				next.Error = "Check the destination first. Retry only if the file was not saved."
				if err := m.transition(r, next); err != nil {
					continue
				}
			}
		}
	}
	return nil
}

func (r *record) valid() bool {
	if !r.Offer.Valid() || r.Done < 0 || r.Done > r.Offer.Size || (r.Done != r.Offer.Size && r.Done%Block != 0) {
		return false
	}
	if r.Part != "" && (!isHex(r.Part, 32) || r.Identity == "") {
		return false
	}
	if r.Target != "" && (!filepath.IsLocal(r.Target) || filepath.Base(r.Target) != r.Target || strings.ContainsAny(r.Target, "/\\:")) {
		return false
	}
	if terminal(r.State) {
		return true
	}
	if r.Out {
		return r.Part == "" && r.State == "waiting" && validBlocks(r.Offer, r.Blocks)
	}
	if r.Done != 0 && (!isHex(r.Prefix, 64) || r.Part == "") {
		return false
	}
	return r.State == "queued" || r.State == "offered" || r.State == "error" || r.State == "paused"
}

func (m *Manager) cleanup(r *record) {
	if r.Out {
		// No user-selected path is ever used for removal.
		_ = os.Remove(m.source(r.ID))
	} else {
		m.removePart(r)
	}
}

// Reconcile repairs a crash between recording an offer and committing its
// parent message. Call before going online. The message owner subsequently
// discards any staged uploads that have no associated journal.
func (m *Manager) Reconcile(known func(string) bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.online || m.closed || known == nil {
		return errors.New("check transfer journals before connecting")
	}
	for id := range m.items {
		if !known(id) {
			if err := m.rollback(id); err != nil {
				return err
			}
		}
	}
	return nil
}

// Rollback releases an unpublished offer after the message transaction fails.
// The caller retains the staged file for retry or explicit discard.
func (m *Manager) Rollback(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return errors.New("transfer journal closed")
	}
	return m.rollback(id)
}

func (m *Manager) rollback(id string) error {
	r := m.items[id]
	if r == nil {
		return nil
	}
	if (r.State != "waiting" && r.State != "offered" && !(r.PreCanceled && !r.Out && r.State == "canceled")) || r.Part != "" || (m.out != nil && m.out.r == r) {
		return errors.New("cannot drop an active transfer")
	}
	if err := os.Remove(m.path(id)); err != nil && !os.IsNotExist(err) {
		return journalErr
	}
	delete(m.pending, id)
	delete(m.items, id)
	return nil
}
