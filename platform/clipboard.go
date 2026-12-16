package platform

import (
	"strings"
	"unicode/utf8"
)

const clipboardLimit = 8 << 10
const clipboardOrigin = "local.glidepair.clipboard-origin"

// Both ends reject oversized payloads, text with embedded Windows terminators,
// and file references spelled out in the plain text representation.
func plainTextAllowed(text string) bool {
	return text != "" && len(text) <= clipboardLimit && utf8.ValidString(text) &&
		!strings.ContainsRune(text, 0) && !strings.Contains(strings.ToLower(text), "file:/")
}
