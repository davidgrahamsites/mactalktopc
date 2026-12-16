package wininstall

import (
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"

	"golang.org/x/sys/windows"
)

var changed = errors.New("the installed Windows app changed. Reopen Glidepair and try again")

// Cleanup records this at startup. The executable's name can be anything,
// including a browser's duplicate download name.
var initial = sync.OnceValues(func() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	volume := filepath.VolumeName(exe)
	if len(volume) != 2 || !strings.EqualFold(filepath.Ext(exe), ".exe") {
		return "", errors.New("open Glidepair.exe from a local folder")
	}
	root, err := windows.UTF16PtrFromString(volume + "\\")
	if err != nil || windows.GetDriveType(root) != windows.DRIVE_FIXED {
		return "", errors.New("open Glidepair.exe from a local disk")
	}
	for dir := filepath.Dir(exe); dir != filepath.Dir(dir); dir = filepath.Dir(dir) {
		p, err := windows.UTF16PtrFromString(dir)
		if err != nil {
			return "", err
		}
		a, err := windows.GetFileAttributes(p)
		if err != nil || a&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0 {
			return "", errors.New("move Glidepair.exe to a local folder without redirects")
		}
	}
	f, err := openImage(exe, 0, nil)
	if err != nil {
		return "", err
	}
	defer f.Close()
	return f.id, nil
})

func checkedImage(path, id string, access uint32) (*image, error) {
	f, err := openImage(path, access, nil)
	if err != nil {
		return nil, err
	}
	if f.id != id {
		f.Close()
		return nil, changed
	}
	return f, nil
}

// Apply accepts an already authenticated release. No path or command line
// comes from the manifest. The original process must exit after success.
func Apply(payload, digest, version string, restart bool) error {
	if version == "" || !validHash(digest) {
		return errors.New("missing verified Windows release details")
	}
	id, err := initial()
	if err != nil {
		return err
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	src, err := openImage(payload, 0, nil)
	if err != nil {
		return err
	}
	defer src.Close()
	dir := filepath.Dir(exe)
	next, err := privateStage(dir)
	if err != nil {
		return err
	}
	published := false
	defer func() {
		if !published {
			next.discard()
			next.Close()
		}
	}()
	if err = stageImage(next.File, src, digest); err != nil {
		return err
	}
	old, err := checkedImage(exe, id, windows.DELETE)
	if err != nil {
		return err
	}
	defer old.Close()
	oldHash, err := digestTo(io.Discard, old)
	if err != nil {
		return err
	}
	if !windowsGUI(old) || oldHash == digest {
		return errors.New("expected a different Glidepair desktop build")
	}
	if err = preserveZone(next.Name(), payload, exe); err != nil {
		return err
	}
	r := replacement{
		current:     exe,
		prior:       filepath.Join(dir, previousPrefix(next.id)+priorToken(old.id, oldHash)+".exe"),
		moveCurrent: old.move,
		publish: func() error {
			if err := next.move(exe); err != nil {
				return err
			}
			published = true
			next.Close()
			return nil
		},
	}
	if restart {
		r.launch = func() error {
			f, err := checkedImage(exe, next.id, 0)
			if err != nil {
				return err
			}
			defer f.Close()
			if h, err := digestTo(io.Discard, f); err != nil || h != digest {
				return changed
			}
			cmd := exec.Command(exe)
			if err = cmd.Start(); err != nil {
				return err
			}
			_ = cmd.Process.Release()
			return nil
		}
		r.removeNew = func() error {
			f, err := checkedImage(exe, next.id, windows.DELETE)
			if err != nil {
				return err
			}
			defer f.Close()
			return f.discard()
		}
	}
	return r.run()
}
