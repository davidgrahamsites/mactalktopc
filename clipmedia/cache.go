package clipmedia

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"sort"
	"time"
)

const markerName = ".glidepair-cache-v1"
const maxMarker = 64 << 10

// Record the filesystem identity of each exclusive creation immediately.
// A second record on close protects user edits made after a successful copy.
// Only the cache has this private sidecar. Its path never enters the clipboard.
type record struct {
	Name, Key      string
	Size, Modified int64
	Sealed         bool
}

type manifest struct {
	writer *os.File
	file   diskFile
}

func (m *manifest) start(dir, id string) error {
	p := filepath.Join(dir, markerName)
	w, err := os.OpenFile(p, os.O_CREATE|os.O_EXCL|os.O_WRONLY|noFollow, 0600)
	if err != nil {
		return errDisk
	}
	m.writer = w
	info, err := w.Stat()
	if err != nil {
		return errDisk
	}
	m.file = diskFile{p, info}
	return m.add(record{Name: id, Key: fileKey(w)})
}

func (m *manifest) add(r record) error {
	if r.Key == "" || json.NewEncoder(m.writer).Encode(r) != nil {
		return errDisk
	}
	return nil
}

func (m *manifest) close() error {
	if m.writer == nil {
		return nil
	}
	err := m.writer.Close()
	m.writer = nil
	if err != nil {
		return errDisk
	}
	return nil
}

type cacheEntry struct {
	dir    string
	info   os.FileInfo
	marker diskFile
	files  map[string]record
}

func readEntry(dir string) (cacheEntry, bool) {
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() || !plain(info) || !pin(info) || !spaceOnLocalVolume(dir, 0) {
		return cacheEntry{}, false
	}
	marker := filepath.Join(dir, markerName)
	src, st, ok := openRegular(marker)
	if !ok {
		return cacheEntry{}, false
	}
	defer src.Close()
	if st.Size() > maxMarker {
		return cacheEntry{}, false
	}
	decoder := json.NewDecoder(io.LimitReader(src, maxMarker))
	var head record
	if decoder.Decode(&head) != nil || head.Name != filepath.Base(dir) || head.Key == "" || fileKey(src) != head.Key {
		return cacheEntry{}, false
	}
	files := make(map[string]record)
	for i := 0; ; i++ {
		var r record
		err := decoder.Decode(&r)
		if err == io.EOF {
			break
		}
		if i >= 2*MaxFiles || err != nil || r.Key == "" || !safeName(r.Name) {
			return cacheEntry{}, false
		}
		files[r.Name] = r
	}
	return cacheEntry{dir, info, diskFile{marker, st}, files}, true
}

func (e cacheEntry) remove() {
	st, err := os.Lstat(e.dir)
	if err != nil || !plain(st) || !os.SameFile(st, e.info) || !e.marker.unchanged() {
		return
	}
	for _, r := range e.files {
		path := filepath.Join(e.dir, r.Name)
		in, info, ok := openRegular(path)
		if !ok {
			// Retry on a later sweep if a file is locked or replaced by a link.
			if _, err := os.Lstat(path); !os.IsNotExist(err) {
				return
			}
			continue
		}
		same := fileKey(in) == r.Key
		in.Close()
		if same && (!r.Sealed || (info.Size() == r.Size && info.ModTime().UnixNano() == r.Modified)) {
			if !removeOwned(diskFile{path, info}) {
				return
			}
		}
	}
	if removeOwned(e.marker) {
		os.Remove(e.dir)
	}
}

func openRegular(path string) (*os.File, os.FileInfo, bool) {
	st, err := os.Lstat(path)
	if err != nil || !plain(st) || !st.Mode().IsRegular() || !pin(st) {
		return nil, nil, false
	}
	r, err := openRead(path)
	if err != nil {
		return nil, nil, false
	}
	now, err := r.Stat()
	if err != nil || !plain(now) || !now.Mode().IsRegular() || !os.SameFile(now, st) {
		r.Close()
		return nil, nil, false
	}
	return r, now, true
}

func removeOwned(f diskFile) bool {
	st, err := os.Lstat(f.path)
	return err == nil && st.Mode().IsRegular() && plain(st) && os.SameFile(st, f.info) && os.Remove(f.path) == nil
}

// Sweep runs only while the worker is idle. Retain the current selection,
// plus at most three other copies less than an hour old. Never recurse.
func Sweep(root, keepID string, now time.Time) {
	root = nativePath(root)
	if !pathOK(root) || !directory(root, false) || !spaceOnLocalVolume(root, 0) {
		return
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return
	}
	var candidates []cacheEntry
	for _, entry := range entries {
		id := entry.Name()
		if !validID(id) || id == keepID || !entry.IsDir() {
			continue
		}
		if e, ok := readEntry(filepath.Join(root, id)); ok {
			candidates = append(candidates, e)
		}
	}
	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].marker.info.ModTime().After(candidates[j].marker.info.ModTime())
	})
	for i, e := range candidates {
		if i >= 3 || now.Sub(e.marker.info.ModTime()) >= time.Hour {
			e.remove()
		}
	}
}
