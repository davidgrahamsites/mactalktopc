package exchange

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInbox(t *testing.T) {
	d := t.TempDir()
	r := filepath.Join(d, "receipts")
	for _, n := range []string{"..", "../x", "NUL.txt", "a:b", "foo.", "x\\y", "\x00", "\u202eexe"} {
		if Safe(n) {
			t.Fatal(n)
		}
	}
	b := []byte("original")
	it := New("file", "Glide.bundle", b)
	if Reserve(r, it.Offer) != nil || Reserve(r, it.Offer) == nil {
		t.Fatal("replay")
	}
	if _, e := Save(d, it.Offer, b[:1]); e == nil {
		t.Fatal("partial")
	}
	if _, e := Save(d, it.Offer, b); e != nil {
		t.Fatal(e)
	}
	if name, e := Save(d, it.Offer, []byte("replaced")); e != nil || name == it.Name {
		t.Fatal(e)
	}
	orig, _ := os.ReadFile(filepath.Join(d, it.Name))
	if string(orig) != "original" {
		t.Fatal("clobbered")
	}
	if New("action", "execute", nil).Valid() {
		t.Fatal("unknown action")
	}
}
