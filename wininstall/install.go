// Package wininstall installs a verified Windows release over the running app.
// The caller owns release signature verification, version policy and shutdown.
package wininstall

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

const maxImage = 64 << 20

// A copied file with identical bytes has a different file ID and must stay.
func priorToken(fileID, digest string) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(fileID+":"+digest)))
}

func validHash(s string) bool {
	if len(s) != 64 || s != strings.ToLower(s) {
		return false
	}
	_, err := hex.DecodeString(s)
	return err == nil
}

func digestTo(dst io.Writer, src io.Reader) (string, error) {
	hash := sha256.New()
	n, err := io.Copy(io.MultiWriter(dst, hash), io.LimitReader(src, maxImage+1))
	if err != nil {
		return "", err
	}
	if n == 0 || n > maxImage {
		return "", errors.New("invalid Windows package size")
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

func stageImage(dst *os.File, src io.Reader, expected string) error {
	if !validHash(expected) {
		return errors.New("invalid Windows update digest")
	}
	got, err := digestTo(dst, src)
	if err != nil {
		return err
	}
	if got != expected {
		return errors.New("Windows update digest changed")
	}
	if err = dst.Sync(); err != nil {
		return err
	}
	if !windowsGUI(dst) {
		return errors.New("expected a Windows x64 desktop executable")
	}
	return nil
}

// Read fixed-size DOS, COFF and PE32+ fields. Neither section counts nor PE
// offsets control memory allocations, including when inspecting old copies.
func windowsGUI(src io.ReaderAt) bool {
	var dos [64]byte
	if _, err := src.ReadAt(dos[:], 0); err != nil || string(dos[:2]) != "MZ" {
		return false
	}
	le := binary.LittleEndian
	offset := int64(le.Uint32(dos[60:]))
	var header [24 + 112]byte
	if _, err := src.ReadAt(header[:], offset); err != nil || offset < 64 {
		return false
	}
	sections := le.Uint16(header[6:])
	flags := le.Uint16(header[22:])
	return string(header[:4]) == "PE\x00\x00" && le.Uint16(header[4:]) == 0x8664 &&
		sections > 0 && sections <= 96 && flags&0x2002 == 2 && // executable, not a DLL
		le.Uint16(header[20:]) >= 112 && le.Uint16(header[24:]) == 0x20b &&
		le.Uint32(header[40:]) != 0 && le.Uint16(header[92:]) == 2
}

// All moves are no-replace. If a different file appears during rollback,
// preserve both files and report the recovery path.
type replacement struct {
	current, prior string
	moveCurrent    func(string) error
	publish        func() error
	launch         func() error
	removeNew      func() error
}

func (r replacement) run() error {
	if err := r.moveCurrent(r.prior); err != nil {
		return fmt.Errorf("could not move the running app: %w", err)
	}
	err := r.publish()
	if err == nil && r.launch != nil {
		if err = r.launch(); err != nil {
			err = errors.Join(fmt.Errorf("restart failed: %w", err), r.removeNew())
		}
	}
	if err != nil {
		if rollback := r.moveCurrent(r.current); rollback != nil {
			return fmt.Errorf("previous app kept at %q: %w", r.prior, errors.Join(err, rollback))
		}
	}
	return err
}
