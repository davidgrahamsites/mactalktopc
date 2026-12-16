package history

import (
	"path/filepath"
	"testing"
)

func TestStoreRollbackAndRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "chat #1.sqlite")
	s, e := Open(path)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.Commit(1, []Entry{{"a", []byte("first")}}); e != nil {
		t.Fatal(e)
	}
	if e = s.Commit(3, []Entry{{"a", []byte("overwritten")}, {"b", nil}}); e == nil {
		t.Fatal("expected rollback")
	}
	s.Close()
	s, e = Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	var n int
	clock, e := s.Read(func(v Entry) error {
		n++
		if v.ID != "a" || string(v.Body) != "first" {
			t.Fatal("partial write")
		}
		return nil
	})
	if e != nil || clock != 1 || n != 1 {
		t.Fatal(e, clock, n)
	}
}
