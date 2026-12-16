package platform

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLocalMediaFile(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, "project #1 β.txt")
	link := filepath.Join(root, "link")
	if err := os.WriteFile(file, []byte("fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(file, link); err != nil {
		t.Fatal(err)
	}
	if !localMediaFile(file) {
		t.Fatal("rejected regular local file")
	}
	for _, path := range []string{"", "relative", "//host/file", "/Network/share/file",
		root, file + "/..", file + "\x00", link, file + ".missing"} {
		if localMediaFile(path) {
			t.Errorf("accepted %q", path)
		}
	}
}
