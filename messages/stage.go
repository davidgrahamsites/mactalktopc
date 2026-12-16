package messages

import (
	"crypto/sha256"
	"edges/parcels"
	"encoding/hex"
	"errors"
	"hash"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// A browser exposes a byte stream, never a trusted native path. The sender
// owns this snapshot until the receiver saves or declines it.
type upload struct {
	path    string
	offer   parcels.Offer
	digest  hash.Hash
	blocks  []string
	offset  int64
	touched time.Time
}

func (h *Hub) clearUploads(all bool) {
	for id, u := range h.uploads {
		if all || time.Since(u.touched) > 30*time.Minute {
			os.Remove(u.path)
			delete(h.uploads, id)
		}
	}
}
func (h *Hub) Stage(gen, id, name string, offset, size int64, data []byte) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.b == nil || gen != h.gen || !ValidID(id) {
		return errPair
	}
	offer := parcels.Offer{Name: name, Size: size, Hash: strings.Repeat("0", 64)}
	if !offer.Valid() || offset < 0 || offset > size || offset%parcels.Block != 0 || int64(len(data)) != min(parcels.Block, size-offset) || (size != 0 && len(data) == 0) {
		return errors.New("check the file name, size or upload offset")
	}
	if _, ok := h.b.byID[id]; ok {
		return errors.New("this message was already sent")
	}
	h.clearUploads(false)
	u := h.uploads[id]
	if u == nil {
		if offset != 0 || len(h.uploads) >= 8 {
			return errors.New("start the attachment again")
		}
		u = &upload{path: filepath.Join(h.dir, id+".source"), digest: sha256.New(), offer: offer}
		f, err := os.OpenFile(u.path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			return errors.New("cannot prepare file. Check disk space")
		}
		f.Close()
		h.uploads[id] = u
	}
	u.touched = time.Now()
	if offset > u.offset || u.offer.Name != name || u.offer.Size != size {
		return errors.New("attachment changed")
	}
	sum := sha256.Sum256(data)
	hash := hex.EncodeToString(sum[:])
	if offset < u.offset {
		if u.blocks[offset/parcels.Block] != hash {
			return errors.New("file changed while preparing")
		}
		return nil
	}
	f, err := os.OpenFile(u.path, os.O_WRONLY, 0600)
	if err != nil {
		return errors.New("cannot open staged file")
	}
	_, err = f.WriteAt(data, offset)
	if err == nil && offset+int64(len(data)) == size {
		err = f.Sync()
	}
	ce := f.Close()
	if err != nil || ce != nil {
		return errors.New("cannot stage file. Check disk space")
	}
	if len(data) > 0 {
		u.blocks = append(u.blocks, hash)
	}
	u.digest.Write(data)
	u.offset += int64(len(data))
	if u.offset == size {
		u.offer.Hash = hex.EncodeToString(u.digest.Sum(nil))
	}
	return nil
}
