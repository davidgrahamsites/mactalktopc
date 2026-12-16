package clipmedia

import (
	"crypto/sha256"
	"encoding/hex"
	"hash"
	"io"
	"os"
	"slices"
)

// A Transfer is used from one worker, never directly in the input loop.
// send's second argument places data frames on the bounded bulk queue.
type Transfer struct {
	root string
	send func(Frame, bool) bool
	job  *job
}

type job struct {
	offer        Frame
	outgoing     bool
	files        []diskFile
	dir          string
	dirInfo      os.FileInfo
	image        []byte
	current      *os.File
	currentKey   string
	marker       manifest
	index        int
	offset, done int64
	digest       hash.Hash
}

func New(root string, send func(Frame, bool) bool) *Transfer {
	return &Transfer{root: root, send: send}
}

func (t *Transfer) Active() bool { return t.job != nil }
func (t *Transfer) Progress() (done, total int64) {
	if t.job == nil {
		return 0, 0
	}
	return t.job.done, t.job.offer.Total()
}

// Offer borrows the image bytes until completion or Reset. File selection
// reads metadata only. Open each source when the receiver requests it.
func (t *Transfer) Offer(item Item) error {
	if t.Active() {
		return errBusy
	}
	j := &job{outgoing: true, offer: Frame{ID: newID(), Op: "offer"}}
	if err := j.selectSources(item); err != nil {
		return err
	}
	t.job = j
	if !t.send(j.offer, false) {
		t.release(false)
		return errTransport
	}
	return nil
}

func (t *Transfer) release(keep bool) {
	j := t.job
	t.job = nil
	if j == nil {
		return
	}
	if j.current != nil {
		j.current.Close()
	}
	j.marker.close()
	if !keep && !j.outgoing {
		j.discard()
	}
}

// Reset cannot delete completed files. A successful Finish transferred
// ownership of that directory to the application already.
func (t *Transfer) Reset() {
	if j := t.job; j != nil {
		t.release(false)
		t.send(Frame{ID: j.offer.ID, Op: "cancel"}, false)
	}
}

// Finish is called by the receiver after checking the clipboard version
// and publishing the entire selection. Keep paths alive even if the final
// receipt is lost. A failed publication leaves no usable selection.
func (t *Transfer) Finish(ok bool) {
	j := t.job
	if j == nil {
		return
	}
	if !ok {
		t.Reset()
		return
	}
	if j.outgoing || j.index != len(j.offer.Entries) {
		return
	}
	t.release(true)
	t.send(Frame{ID: j.offer.ID, Op: "done"}, false)
}

func (t *Transfer) Receive(f Frame) (Item, error) {
	if f.Op == "offer" {
		if t.Active() {
			return Item{}, errBusy
		}
		if !f.ValidOffer() {
			return Item{}, errInvalid
		}
		// The application may recycle decoded frames after Receive returns.
		f.Entries = slices.Clone(f.Entries)
		j := &job{offer: f}
		t.job = j
		if err := j.prepare(t.root); err != nil {
			t.Reset()
			return Item{}, err
		}
		if err := t.pull(); err != nil {
			t.Reset()
			return Item{}, err
		}
		return Item{}, nil
	}
	j := t.job
	if j == nil || j.offer.ID != f.ID {
		return Item{}, nil
	}
	control := !f.Image && len(f.Entries) == 0 && len(f.Data) == 0 && f.Hash == "" && f.Index == 0 && f.Offset == 0
	if control && f.Op == "cancel" {
		t.release(false)
		return Item{}, ErrCanceled
	}
	if control && f.Op == "done" && j.outgoing && j.index == len(j.offer.Entries) {
		t.release(true)
		return Item{}, nil
	}
	var result Item
	err := errInvalid
	if !f.Image && len(f.Entries) == 0 && j.index < len(j.offer.Entries) && f.Index == j.index && f.Offset == j.offset {
		switch {
		case f.Op == "pull" && j.outgoing && len(f.Data) == 0 && f.Hash == "":
			err = t.sendWindow()
		case f.Op == "data" && !j.outgoing:
			result, err = t.write(f)
		}
	}
	if err != nil {
		t.Reset()
	}
	return result, err
}

func (t *Transfer) pull() error {
	j := t.job
	if !t.send(Frame{ID: j.offer.ID, Op: "pull", Index: j.index, Offset: j.offset}, false) {
		return errTransport
	}
	return nil
}

func (j *job) advance() {
	j.index++
	j.offset = 0
	j.digest = nil
}

// Emit at least one digest-bearing data frame, even for an empty file.
// The digest travels with the last bytes, so priority traffic cannot reorder it.
func (t *Transfer) sendWindow() error {
	j := t.job
	size := j.offer.Entries[j.index].Size
	if j.offset == 0 {
		j.digest = sha256.New()
		if !j.offer.Image {
			if err := j.openSource(); err != nil {
				return err
			}
		}
	}
	stop := min(size, j.offset+window)
	for {
		length := min(sliceSize, stop-j.offset)
		f := Frame{ID: j.offer.ID, Op: "data", Index: j.index, Offset: j.offset}
		if j.offer.Image {
			f.Data = j.image[j.offset : j.offset+length]
		} else {
			f.Data = make([]byte, length)
			if _, err := io.ReadFull(j.current, f.Data); err != nil {
				return errChanged
			}
		}
		j.digest.Write(f.Data)
		j.offset += length
		j.done += length
		if j.offset == size {
			if !j.offer.Image && !j.closeSource() {
				return errChanged
			}
			f.Hash = hex.EncodeToString(j.digest.Sum(nil))
		}
		if !t.send(f, true) {
			return errTransport
		}
		if j.offset == size {
			j.advance()
			break
		}
		if j.offset == stop {
			break
		}
	}
	return nil
}

func (t *Transfer) write(f Frame) (Item, error) {
	j := t.job
	size := j.offer.Entries[j.index].Size
	n := int64(len(f.Data))
	final := j.offset+n == size
	if n != min(sliceSize, size-j.offset) || !final && f.Hash != "" {
		return Item{}, errInvalid
	}
	if j.offset == 0 {
		j.digest = sha256.New()
		if !j.offer.Image {
			if err := j.createPart(); err != nil {
				return Item{}, err
			}
		}
	}
	if j.offer.Image {
		copy(j.image[j.offset:], f.Data)
	} else if _, err := j.current.Write(f.Data); err != nil {
		return Item{}, errDisk
	}
	j.digest.Write(f.Data)
	j.offset += n
	j.done += n
	if final {
		if f.Hash != hex.EncodeToString(j.digest.Sum(nil)) {
			return Item{}, errCorrupt
		}
		if !j.offer.Image {
			if err := j.sealPart(); err != nil {
				return Item{}, err
			}
		}
		j.advance()
		if j.index == len(j.offer.Entries) {
			return j.result()
		}
	}
	if j.offset%window == 0 {
		return Item{}, t.pull()
	}
	return Item{}, nil
}
