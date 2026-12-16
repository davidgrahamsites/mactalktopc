package platform

import (
	"strings"
	"testing"
	"unicode/utf16"
)

func TestWindowsClipboardFormats(t *testing.T) {
	check := func(ids []uint32, marker string, wantText, wantURL bool) {
		t.Helper()
		got, url := windowsTextFormats(ids, func(uint32) string { return marker })
		if got != wantText || url != wantURL {
			t.Errorf("formats %v %q returned %t, %t", ids, marker, got, url)
		}
	}
	check([]uint32{13, 16, 1, 7}, "", true, false)
	check([]uint32{13, 0xc000}, "HTML Format", true, false)
	check([]uint32{13, 0xc000}, "UniformResourceLocatorW", true, true)
	check([]uint32{1, 7}, "", false, false)
	check([]uint32{13, 15}, "", false, false)
	check([]uint32{13, 2}, "", false, false)
	for _, marker := range []string{clipboardOrigin, "ExcludeClipboardContentFromMonitorProcessing",
		"CanIncludeInClipboardHistory", "CanUploadToCloudClipboard", "Clipboard Viewer Ignore",
		"CFSTR_PASSWORD", "KeePass", "FileNameW", "Shell IDList Array", "unknown", ""} {
		check([]uint32{13, 0xc001}, marker, false, false)
	}
}

func TestWindowsUnicodeAndLinks(t *testing.T) {
	encode := func(s string) []uint16 { return utf16.Encode([]rune(s + "\x00")) }
	for _, s := range []string{"A\r\n🌍", "https://example.invalid/p?q=1#topic", strings.Repeat("é", 4096)} {
		got, ok := decodeWindowsText(encode(s), strings.HasPrefix(s, "https:"))
		if !ok || got != strings.ReplaceAll(s, "\r\n", "\n") {
			t.Error("valid Windows text failed")
		}
	}
	for _, units := range [][]uint16{{}, {65}, {0}, {0xd800, 0}, {0xdc00, 0}, {0xd800, 65, 0},
		encode(strings.Repeat("é", 4097)), encode("file:///C:/example")} {
		if _, ok := decodeWindowsText(units, false); ok {
			t.Error("invalid Windows text accepted")
		}
	}
	for _, s := range []string{"plain", "file:///C:/example", "https://user:pw@example.invalid", "custom:invoke"} {
		if _, ok := decodeWindowsText(encode(s), true); ok {
			t.Error("unsafe URL accepted")
		}
	}
}

func TestClipboardTextBounds(t *testing.T) {
	for _, s := range []string{"", "A\x00B", "\xff", "FILE:///tmp/sample", "note\nfile:/test",
		strings.Repeat("é", clipboardLimit/2+1)} {
		if plainTextAllowed(s) {
			t.Error("accepted invalid plain text")
		}
	}
	for _, s := range []string{"https://example.invalid", "A\n𐐷", strings.Repeat("é", clipboardLimit/2)} {
		if !plainTextAllowed(s) {
			t.Error("rejected valid plain text")
		}
	}
}
