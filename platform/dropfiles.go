package platform

import (
	"encoding/binary"
	"slices"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

const (
	dropHeader   = 20
	maxPathUnits = 32767
	maxDropBytes = dropHeader + 2*(1+MediaMaxFiles*(maxPathUnits+1)) + 32
)

// Require an explicit drive root and ordinary path components. The native
// adapter additionally checks drive type and rejects reparse points.
func windowsDrivePath(path string) bool {
	if len(path) < 4 || len(path) > maxPathUnits*4 || !utf8.ValidString(path) {
		return false
	}
	d := path[0] | 0x20
	if d < 'a' || d > 'z' || path[1:3] != ":\\" {
		return false
	}
	for _, p := range strings.Split(path[3:], "\\") {
		if p == "" || strings.HasSuffix(p, ".") || strings.HasSuffix(p, " ") || strings.ContainsAny(p, "/<>:\"|?*") {
			return false
		}
		for _, r := range p {
			if r < 32 {
				return false
			}
		}
	}
	return true
}

func encodeDropFiles(paths []string) []byte {
	if len(paths) == 0 || len(paths) > MediaMaxFiles {
		return nil
	}
	le := binary.LittleEndian
	dst := make([]byte, dropHeader)
	le.PutUint32(dst, dropHeader)
	le.PutUint32(dst[16:], 1) // fWide
	for _, s := range paths {
		if !windowsDrivePath(s) {
			return nil
		}
		units := utf16.Encode([]rune(s))
		if len(units) > maxPathUnits {
			return nil
		}
		for _, u := range units {
			dst = le.AppendUint16(dst, u)
		}
		dst = le.AppendUint16(dst, 0)
	}
	return le.AppendUint16(dst, 0)
}

func decodeDropFiles(p []byte) []string {
	if len(p) < dropHeader+4 || len(p) > maxDropBytes {
		return nil
	}
	le := binary.LittleEndian
	off := int(le.Uint32(p))
	if off < dropHeader || off%2 != 0 || off > len(p)-4 || le.Uint32(p[16:]) == 0 {
		return nil
	}
	var files []string
	var units []uint16
	for i := off; i <= len(p)-2; i += 2 {
		u := le.Uint16(p[i:])
		if u != 0 {
			if len(units) >= maxPathUnits {
				return nil
			}
			units = append(units, u)
			continue
		}
		if len(units) == 0 {
			return files
		}
		if len(files) >= MediaMaxFiles {
			return nil
		}
		runes := utf16.Decode(units)
		if !slices.Equal(utf16.Encode(runes), units) {
			return nil
		}
		path := string(runes)
		if !windowsDrivePath(path) {
			return nil
		}
		files = append(files, path)
		units = units[:0]
	}
	return nil // a second NUL must end the list
}
