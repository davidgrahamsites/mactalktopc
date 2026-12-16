package platform

import (
	"strings"
	"testing"
)

func TestMessagesRejectInvalidLaunch(t *testing.T) {
	const page = "http://127.0.0.1:49173/messages.html#"
	fragment := strings.Repeat("a", 64)
	for _, target := range []string{
		"", page, page + "short", page + strings.Repeat("z", 64),
		page + fragment + "?x", page + fragment + "\x00",
		"http://127.0.0.1@localhost:49173/messages.html#" + fragment,
		"http://127.0.0.1:49173/#" + fragment,
		"http://127.0.0.1:49174/messages.html#" + fragment,
		"https://example.org/messages.html#" + fragment,
		"file:///messages.html#" + fragment,
	} {
		if OpenMessages(target) == nil {
			t.Error("accepted an invalid Messages launch")
		}
	}
}

func TestUnreadBadgeBounds(t *testing.T) {
	for count, want := range map[int]int{-1: 0, 0: 0, 4: 4, 99: 99, 100: 100, 1000: 100} {
		if unreadCount(count) != want {
			t.Errorf("unread count %d did not clamp to %d", count, want)
		}
	}
}
