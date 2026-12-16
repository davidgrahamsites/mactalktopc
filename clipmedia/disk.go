package clipmedia

import (
	"os"
	"path/filepath"
	"strings"
)

type diskFile struct {
	path string
	info os.FileInfo
}

// Walk from the volume down so a link in a parent cannot silently redirect
// access. Only the caller-owned receiver cache may create missing folders.
func directory(dir string, create bool) bool {
	parent := filepath.Dir(dir)
	if parent != dir && !directory(parent, create) {
		return false
	}
	st, err := os.Lstat(dir)
	if create && os.IsNotExist(err) {
		if os.Mkdir(dir, 0700) != nil {
			return false
		}
		st, err = os.Lstat(dir)
	}
	return err == nil && st.IsDir() && plain(st)
}

func pathOK(p string) bool {
	return filepath.IsAbs(p) && filepath.Clean(p) == p && !strings.HasPrefix(p, "//") && !strings.HasPrefix(p, "\\\\") && localVolume(p)
}

func (f diskFile) matches(st os.FileInfo) bool {
	return st != nil && f.info != nil && st.Mode().IsRegular() && plain(st) && os.SameFile(st, f.info) && st.Size() == f.info.Size() && st.ModTime().Equal(f.info.ModTime())
}

func (f diskFile) unchanged() bool {
	if !directory(filepath.Dir(f.path), false) {
		return false
	}
	st, err := os.Lstat(f.path)
	return err == nil && f.matches(st)
}

// Snapshot IDs now. On Windows os.Lstat can defer looking them up until
// os.SameFile runs. Waiting for the first pull would admit a replacement.
func pin(st os.FileInfo) bool { return os.SameFile(st, st) }

func (j *job) selectSources(item Item) error {
	if len(item.PNG) > 0 {
		if len(item.Files) > 0 || !validPNG(item.PNG) {
			return errPNG
		}
		j.image = item.PNG
		j.offer.Image = true
		j.offer.Entries = []Entry{{Name: "image.png", Size: int64(len(item.PNG))}}
		return nil
	}
	if len(item.Files) < 1 || len(item.Files) > MaxFiles {
		return errSelection
	}
	for _, original := range item.Files {
		p := nativePath(original)
		if !pathOK(p) || !directory(filepath.Dir(p), false) {
			return errSelection
		}
		st, err := os.Lstat(p)
		if err != nil || !st.Mode().IsRegular() || !plain(st) || !pin(st) || !spaceOnLocalVolume(p, 0) {
			return errSelection
		}
		j.files = append(j.files, diskFile{p, st})
		j.offer.Entries = append(j.offer.Entries, Entry{Name: filepath.Base(p), Size: st.Size()})
	}
	if j.offer.Total() < 0 {
		return errSelection
	}
	if !j.offer.ValidOffer() {
		return errName
	}
	return nil
}

func (j *job) openSource() error {
	f := j.files[j.index]
	if !f.unchanged() {
		return errChanged
	}
	r, err := openRead(f.path)
	if err != nil {
		return errChanged
	}
	st, err := r.Stat()
	if err != nil || !f.matches(st) {
		r.Close()
		return errChanged
	}
	j.current = r
	return nil
}

func (j *job) closeSource() bool {
	st, err := j.current.Stat()
	ce := j.current.Close()
	j.current = nil
	f := j.files[j.index]
	return err == nil && ce == nil && f.matches(st) && f.unchanged()
}

func (j *job) prepare(root string) error {
	if j.offer.Image {
		j.image = make([]byte, j.offer.Total())
		return nil
	}
	root = nativePath(root)
	if !pathOK(root) || !directory(root, true) || !spaceOnLocalVolume(root, uint64(j.offer.Total())) {
		return errDisk
	}
	dir := filepath.Join(root, j.offer.ID)
	if os.Mkdir(dir, 0700) != nil {
		return errDisk
	}
	st, err := os.Lstat(dir)
	if err != nil || !st.IsDir() || !plain(st) || !pin(st) {
		return errDisk
	}
	j.dir = dir
	j.dirInfo = st
	return j.marker.start(dir, j.offer.ID)
}

func (j *job) ownsDir() bool {
	if j.dirInfo == nil || !directory(j.dir, false) {
		return false
	}
	st, err := os.Lstat(j.dir)
	return err == nil && os.SameFile(st, j.dirInfo)
}

func (j *job) createPart() error {
	if !j.ownsDir() {
		return errDisk
	}
	p := filepath.Join(j.dir, j.offer.Entries[j.index].Name)
	w, err := os.OpenFile(p, os.O_CREATE|os.O_EXCL|os.O_WRONLY|noFollow, 0600)
	if err != nil {
		return errDisk
	}
	j.current = w
	st, err := w.Stat()
	if err != nil {
		return errDisk
	}
	j.files = append(j.files, diskFile{p, st})
	j.currentKey = fileKey(w)
	return j.marker.add(record{Name: filepath.Base(p), Key: j.currentKey})
}

func (j *job) sealPart() error {
	if j.current.Sync() != nil {
		return errDisk
	}
	st, err := j.current.Stat()
	if err != nil || st.Size() != j.offer.Entries[j.index].Size {
		return errDisk
	}
	err = j.current.Close()
	j.current = nil
	if err != nil {
		return errDisk
	}
	// Windows may defer the last-write timestamp until the handle closes.
	f := &j.files[j.index]
	closed, err := os.Lstat(f.path)
	if err != nil || !plain(closed) || !os.SameFile(st, closed) || closed.Size() != st.Size() {
		return errDisk
	}
	f.info = closed
	return j.marker.add(record{Name: filepath.Base(f.path), Key: j.currentKey, Size: closed.Size(), Modified: closed.ModTime().UnixNano(), Sealed: true})
}

func (j *job) result() (Item, error) {
	if j.offer.Image {
		if !validPNG(j.image) {
			return Item{}, errPNG
		}
		return Item{PNG: j.image}, nil
	}
	if j.marker.close() != nil || !j.ownsDir() {
		return Item{}, errDisk
	}
	var paths []string
	for _, f := range j.files {
		if !f.unchanged() {
			return Item{}, errDisk
		}
		paths = append(paths, f.path)
	}
	return Item{Files: paths}, nil
}

// Never recurse through a clipboard directory. A file inserted or substituted
// by another application is not ours to remove.
func (j *job) discard() {
	if !j.ownsDir() {
		return
	}
	for _, f := range j.files {
		removeOwned(f)
	}
	if j.marker.file.info != nil {
		removeOwned(j.marker.file)
	}
	os.Remove(j.dir)
}
