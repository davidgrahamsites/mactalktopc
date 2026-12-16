package platform

import (
	"net/url"
	"slices"
	"strings"
	"unicode/utf16"
)

// Keep the policy independent of the native clipboard so it can be tested
// with synthetic formats on either host. Even one unknown marker is a veto.
func windowsTextFormats(formats []uint32, name func(uint32) string) (allowed, urlOnly bool) {
	for _, id := range formats {
		switch id {
		case 13: // CF_UNICODETEXT
			allowed = true
		case 1, 7, 16: // CF_TEXT, CF_OEMTEXT, CF_LOCALE
		default:
			if id < 0xc000 || id > 0xffff {
				return false, false
			}
			switch name(id) {
			case "HTML Format", "Rich Text Format", "text/html", "text/plain", "WebKit Smart Paste Format":
			case "UniformResourceLocatorW", "UniformResourceLocator", "text/x-moz-url":
				urlOnly = true
			default:
				return false, false
			}
		}
	}
	return allowed, urlOnly
}

func decodeWindowsText(units []uint16, urlOnly bool) (string, bool) {
	n := slices.Index(units, 0)
	if n <= 0 {
		return "", false
	}
	// Reject malformed surrogate pairs rather than substituting a new value.
	for i := 0; i < n; i++ {
		u := units[i]
		if 0xd800 <= u && u <= 0xdfff {
			i++
			if u > 0xdbff || i == n || units[i] < 0xdc00 || units[i] > 0xdfff {
				return "", false
			}
		}
	}
	text := strings.ReplaceAll(string(utf16.Decode(units[:n])), "\r\n", "\n")
	if !plainTextAllowed(text) {
		return "", false
	}
	if urlOnly {
		u, err := url.Parse(text)
		if err != nil || u.Hostname() == "" || u.User != nil || (u.Scheme != "https" && u.Scheme != "http") {
			return "", false
		}
	}
	return text, true
}
