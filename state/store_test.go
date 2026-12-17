package state

import (
	"bytes"
	"testing"
)

func TestPersistence(t *testing.T) {
	dir := t.TempDir()
	a, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !a.Get().Flip {
		t.Fatal("new desk must place Windows on the left")
	}
	a.Change(func(v *Settings) { v.Label = "Mac"; v.Pin = "peer"; v.Flip = false })
	b, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(a.Get().Seed, b.Get().Seed) || b.Get().Label != "Mac" || b.Get().Pin != "peer" || b.Get().Flip {
		t.Fatal("settings lost")
	}
}
