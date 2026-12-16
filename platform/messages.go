package platform

import (
	"encoding/hex"
	"errors"
	"strings"
)

// Messages must open the exact page owned by the local control panel. Validate
// the complete value before passing it to either the OS or the browser.
func OpenMessages(target string) error {
	const page = "http://127.0.0.1:49173/messages.html#"
	token, ok := strings.CutPrefix(target, page)
	if !ok || len(token) != 64 {
		return errors.New("expected the local Messages page")
	}
	if _, err := hex.DecodeString(token); err != nil {
		return errors.New("invalid Messages session")
	}
	return openMessages(target)
}

func unreadCount(n int) int {
	return min(max(n, 0), 100)
}
