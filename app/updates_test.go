package app

import (
	"edges/updater"
	"testing"
	"time"
)

func TestUpdatePreferencesAndQuit(t *testing.T) {
	for _, mac := range []bool{true, false} {
		s := fixture(t, mac)
		s.Updates = updater.New(t.TempDir(), true)
		if s.action(Action{"update-install", ""}) == nil || s.closing {
			t.Fatal("allowed unverified restart")
		}
		if s.action(Action{"update-auto", "yes"}) == nil {
			t.Fatal("accepted invalid preference")
		}
		must(t, s, "update-auto", "off")
		v := s.snapshot()
		if !s.Store.Get().DisableUpdates || v.Update.Current != updater.Version || v.Update.Automatic {
			t.Fatal("preference failed")
		}
		must(t, s, "quit", "")
		if s.action(Action{"update-check", ""}) == nil {
			t.Fatal("accepted a command during shutdown")
		}
		select {
		case <-s.Quit:
		case <-time.After(time.Second):
			t.Fatal("quit blocked")
		}
		if err := s.Shutdown(); err != nil {
			t.Fatal(err)
		}
	}
}
