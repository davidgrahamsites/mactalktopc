package parcels

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

var partError = errors.New("check access to the partial file or retry")
var writeError = errors.New("check free space and write access to the Glidepair Inbox")

func (m *Manager) partDir() string       { return filepath.Join(m.inbox, ".glidepair-parts") }
func (m *Manager) part(r *record) string { return filepath.Join(m.partDir(), r.Part+".part") }

// Each path is random and private. Refuse symlinks and verify the file's OS
// identity on every reopen, including deletion after Cancel and recovery.
func (m *Manager) openPart(r *record, flags int) (*os.File, error) {
	if !isHex(r.Part, 32) {
		return nil, partError
	}
	dir, err := os.Lstat(m.partDir())
	if err != nil || !dir.IsDir() {
		return nil, partError
	}
	name := m.part(r)
	st, err := os.Lstat(name)
	if err != nil || !st.Mode().IsRegular() {
		return nil, partError
	}
	f, err := os.OpenFile(name, flags, 0)
	if err != nil {
		return nil, partError
	}
	id, err := identity(f)
	if err != nil || id != r.Identity || (flags != os.O_RDONLY && !exclusive(f)) {
		f.Close()
		return nil, partError
	}
	return f, nil
}

func (m *Manager) removePart(r *record) {
	if r.Part == "" {
		return
	}
	f, err := m.openPart(r, os.O_RDONLY)
	if err == nil {
		f.Close()
		_ = os.Remove(m.part(r))
	}
}

func (m *Manager) reserve(r *record) error {
	if os.MkdirAll(m.partDir(), 0700) != nil {
		return writeError
	}
	dir, err := os.Lstat(m.partDir())
	if err != nil || !dir.IsDir() {
		return writeError
	}
	free, err := available(m.partDir())
	if err != nil || free < uint64(r.Offer.Size-r.Done) {
		return writeError
	}
	if r.Part != "" {
		return nil
	}
	next := *r
	next.Part = ticket()
	f, err := os.OpenFile(m.part(&next), os.O_CREATE|os.O_EXCL|os.O_RDWR, 0600)
	if err != nil {
		return writeError
	}
	id, err := identity(f)
	f.Close()
	if err != nil {
		os.Remove(f.Name())
		return writeError
	}
	next.Identity = id
	if err = m.commit(r, next); err != nil {
		m.removePart(&next)
	}
	return err
}

func (m *Manager) linked(r *record) bool {
	f, err := m.openPart(r, os.O_RDONLY)
	if err != nil {
		return false
	}
	defer f.Close()
	src, err := f.Stat()
	if err != nil {
		return false
	}
	dest, err := os.Lstat(filepath.Join(m.inbox, r.Target))
	return err == nil && os.SameFile(src, dest)
}

// The same Manager lock serializes this operation and both Cancel paths.
// Journal the target before creating a link. A crash can leave both names, but
// cannot overwrite another file. A moved result needs an explicit decision.
func (m *Manager) publish(r *record) error {
	f, err := m.openPart(r, os.O_RDONLY)
	if err != nil {
		return partError
	}
	defer f.Close()
	for n := 0; n < 1000; n++ {
		next := *r
		next.Target = r.Offer.Name
		if n > 0 {
			next.Target = fmt.Sprintf("(%d) %s", n, r.Offer.Name)
		}
		dest := filepath.Join(m.inbox, next.Target)
		if _, err := os.Lstat(dest); err == nil {
			continue
		} else if !os.IsNotExist(err) {
			return writeError
		}
		if err := m.commit(r, next); err != nil {
			return err
		}
		err := os.Link(m.part(r), dest)
		if os.IsExist(err) {
			continue
		}
		if err != nil {
			return errors.New("cannot publish the file. Check the destination supports hard links")
		}
		f.Close()
		return m.finish(r, "saved")
	}
	return errors.New("too many files with the same name")
}
