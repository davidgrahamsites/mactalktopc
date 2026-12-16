package exchange

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

const Max = 32 << 20

type Offer struct {
	Kind, Name, ID string
	Size           int
}
type Item struct {
	Offer
	Data     []byte
	Accepted bool
}

func New(kind, name string, b []byte) *Item {
	var token [16]byte
	rand.Read(token[:])
	return &Item{Offer: Offer{kind, name, hex.EncodeToString(token[:]), len(b)}, Data: b}
}
func (o Offer) Valid() bool {
	if len(o.ID) != 32 || o.Size < 0 || o.Size > Max {
		return false
	}
	if _, err := hex.DecodeString(o.ID); err != nil {
		return false
	}
	switch o.Kind {
	case "file":
		return Safe(o.Name)
	case "text":
		return o.Name == "Plain text" && o.Size <= 16384
	case "action":
		return o.Size == 0 && (o.Name == "Show panel" || o.Name == "Open inbox")
	}
	return false
}
func Safe(s string) bool {
	if len(s) > 160 || len(s) == 0 || !utf8.ValidString(s) || s != strings.Trim(s, " .") || strings.ContainsAny(s, "/\\:<>|?*\"") {
		return false
	}
	for _, r := range s {
		if r < 32 || r == 127 || r >= 0x202a && r <= 0x202e || r >= 0x2066 && r <= 0x2069 {
			return false
		}
	}
	base := strings.ToUpper(strings.SplitN(s, ".", 2)[0])
	switch base {
	case "CON", "NUL", "PRN", "AUX":
		return false
	}
	if len(base) == 4 && (strings.HasPrefix(base, "COM") || strings.HasPrefix(base, "LPT")) && base[3] >= '0' && base[3] <= '9' {
		return false
	}
	return filepath.Base(s) == s
}

// Record acceptance before any effect. Only a fixed-length random ID goes on disk.
func Reserve(dir string, o Offer) error {
	if !o.Valid() {
		return errors.New("invalid offer")
	}
	if e := os.MkdirAll(dir, 0700); e != nil {
		return e
	}
	f, e := os.OpenFile(filepath.Join(dir, o.ID), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	return f.Close()
}
func Save(dir string, o Offer, b []byte) (string, error) {
	if !o.Valid() || o.Kind != "file" || o.Size != len(b) {
		return "", errors.New("incomplete file")
	}
	if e := os.MkdirAll(dir, 0700); e != nil {
		return "", e
	}
	f, e := os.CreateTemp(dir, ".incoming-")
	if e != nil {
		return "", e
	}
	defer os.Remove(f.Name())
	_, e = f.Write(b)
	closeErr := f.Close()
	if e != nil {
		return "", e
	}
	if closeErr != nil {
		return "", closeErr
	}
	for i := 0; i < 1000; i++ {
		name := o.Name
		if i > 0 {
			name = fmt.Sprintf("(%d) %s", i, o.Name)
		}
		dst := filepath.Join(dir, name)
		if err := os.Link(f.Name(), dst); err == nil {
			return name, nil
		} else if !os.IsExist(err) {
			return "", err
		}
	}
	return "", errors.New("too many duplicates")
}
