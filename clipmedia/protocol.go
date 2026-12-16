// Package clipmedia streams a single clipboard selection over an approved
// session. The caller owns grants, timeouts, serial execution and cache sweeps.
package clipmedia

import (
	"bytes"
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"hash/crc32"
	"image/png"
	"strings"

	"edges/exchange"
)

const (
	MaxBytes  = 8 << 30
	MaxFiles  = 32
	MaxPNG    = 64 << 20
	MaxPixels = 40_000_000
	sliceSize = 16 << 10
	window    = 256 << 10
)

var (
	ErrCanceled  = errors.New("clipboard transfer canceled on the other computer")
	errInvalid   = errors.New("invalid clipboard transfer")
	errTransport = errors.New("clipboard transfer interrupted")
	errChanged   = errors.New("a source file changed or is no longer readable. Copy again")
	errDisk      = errors.New("clipboard file preparation failed. Check free space and permissions")
	errSelection = errors.New("copy one image or up to 32 regular local files, 8 GiB total")
	errName      = errors.New("use distinct file names supported on both computers")
	errPNG       = errors.New("use a valid PNG image up to 64 MiB and 40 million pixels")
	errCorrupt   = errors.New("clipboard data check failed. Copy again")
	errBusy      = errors.New("finish or cancel the current clipboard transfer first")
)

// Item never crosses the wire. Only completed local paths reach the OS.
type Item struct {
	PNG   []byte
	Files []string
}

type Entry struct {
	Name string
	Size int64
}

type Frame struct {
	ID, Op  string
	Image   bool    `json:",omitempty"`
	Entries []Entry `json:",omitempty"`
	Index   int     `json:",omitempty"`
	Offset  int64   `json:",omitempty"`
	Data    []byte  `json:",omitempty"`
	Hash    string  `json:",omitempty"`
}

func newID() string {
	var id [16]byte
	rand.Read(id[:])
	return hex.EncodeToString(id[:])
}

func validID(id string) bool {
	if len(id) != 32 || strings.ToLower(id) != id {
		return false
	}
	_, err := hex.DecodeString(id)
	return err == nil
}

var deviceDigits = strings.NewReplacer("¹", "1", "²", "2", "³", "3")

func safeName(name string) bool {
	if !exchange.Safe(name) {
		return false
	}
	base := strings.TrimSpace(strings.ToUpper(strings.SplitN(name, ".", 2)[0]))
	base = deviceDigits.Replace(base)
	return base != "CONIN$" && base != "CONOUT$" && exchange.Safe(base)
}

func (f Frame) Total() int64 {
	var total int64
	for _, e := range f.Entries {
		if e.Size < 0 || e.Size > MaxBytes-total {
			return -1
		}
		total += e.Size
	}
	return total
}

func (f Frame) ValidOffer() bool {
	if f.Op != "offer" || !validID(f.ID) || len(f.Data) != 0 || f.Hash != "" || f.Offset != 0 || f.Index != 0 ||
		len(f.Entries) == 0 || len(f.Entries) > MaxFiles || f.Total() < 0 {
		return false
	}
	if f.Image {
		e := f.Entries[0]
		return len(f.Entries) == 1 && e.Name == "image.png" && e.Size > 0 && e.Size <= MaxPNG
	}
	for i, e := range f.Entries {
		if !safeName(e.Name) {
			return false
		}
		for _, prior := range f.Entries[:i] {
			if strings.EqualFold(prior.Name, e.Name) {
				return false
			}
		}
	}
	return true
}

func validPNG(b []byte) bool {
	if len(b) == 0 || len(b) > MaxPNG {
		return false
	}
	c, err := png.DecodeConfig(bytes.NewReader(b))
	if err != nil || c.Width <= 0 || c.Height <= 0 || c.Width > MaxPixels/c.Height {
		return false
	}
	// DecodeConfig alone accepts a truncated stream. Verify the chunk CRCs
	// and the final IEND here. The OS adapter decodes the bounded pixel data.
	hasData := false
	for chunks := b[8:]; len(chunks) >= 12; {
		n := int(binary.BigEndian.Uint32(chunks))
		if n < 0 || n > len(chunks)-12 {
			return false
		}
		end := 8 + n
		if binary.BigEndian.Uint32(chunks[end:]) != crc32.ChecksumIEEE(chunks[4:end]) {
			return false
		}
		switch string(chunks[4:8]) {
		case "IDAT":
			hasData = hasData || n > 0
		case "IEND":
			return n == 0 && hasData && len(chunks) == 12
		}
		chunks = chunks[end+4:]
	}
	return false
}
