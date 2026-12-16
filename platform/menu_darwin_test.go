package platform

import (
	"testing"
	"time"
)

func TestMenuAddressRefresh(t *testing.T) {
	previous := readMenuAddress
	defer MenuAddress(previous)
	address := "192.0.2.10"
	MenuAddress(func() string { return address })
	for _, ip := range []string{"192.0.2.10", "192.0.2.20"} {
		address = ip
		if got := menuAddressLabel(); got != "Mac IPv4   "+ip {
			t.Fatalf("stale menu address %q", got)
		}
	}
	address = ""
	if got := menuAddressLabel(); got != "No private IPv4 address" {
		t.Fatalf("stale offline address %q", got)
	}
}

func TestMacUpdateMenuCommand(t *testing.T) {
	previous := menuHandler
	defer Menu(previous)
	received := make(chan string, 1)
	Menu(func(command string) { received <- command })
	for tag, want := range []string{"open", "messages", "stop", "update-check", "quit"} {
		runMenuCommand(tag)
		select {
		case got := <-received:
			if got != want {
				t.Fatalf("tag %d selected %q instead of %q", tag, got, want)
			}
		case <-time.After(time.Second):
			t.Fatalf("missing command for tag %d", tag)
		}
	}
}
