package wininstall

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/sys/windows"
)

func previousPrefix(id string) string { return ".glidepair-previous-" + id + "-" }

// Cleanup uses the new file's volume and file index to narrow the search.
// Only a regular executable matching both the saved file ID and digest is eligible.
func Cleanup() {
	id, err := initial()
	if err != nil {
		return
	}
	exe, err := os.Executable()
	if err != nil {
		return
	}
	prefix := previousPrefix(id)
	p, err := windows.UTF16PtrFromString(filepath.Join(filepath.Dir(exe), prefix+"*.exe"))
	if err != nil {
		return
	}
	var data windows.Win32finddata
	h, err := windows.FindFirstFile(p, &data)
	if err != nil {
		return
	}
	windows.FindClose(h)
	name := windows.UTF16ToString(data.FileName[:])
	token := strings.TrimSuffix(strings.TrimPrefix(name, prefix), ".exe")
	if !validHash(token) || name != prefix+token+".exe" {
		return
	}
	path := filepath.Join(filepath.Dir(exe), name)
	// A just-started replacement may race the previous process exiting.
	go func() {
		for i := 0; i < 12; i++ {
			if cleanPrevious(path, token) {
				return
			}
			time.Sleep(250 * time.Millisecond)
		}
	}()
}

func cleanPrevious(path, token string) bool {
	old, err := openImage(path, windows.DELETE, nil)
	if err != nil {
		return os.IsNotExist(err)
	}
	defer old.Close()
	h, err := digestTo(io.Discard, old)
	if err != nil || priorToken(old.id, h) != token || !windowsGUI(old) {
		return true
	}
	return old.discard() == nil
}
